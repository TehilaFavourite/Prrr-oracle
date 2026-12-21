// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "forge-std/Test.sol";
import "@openzeppelin/contracts/utils/cryptography/MessageHashUtils.sol";
import "../../src/Prrr.sol";
import "../../src/lib/VRFVerifier.sol";
import "../helpers/HeaderBuilder.sol";

/**
 * @dev MockPrrr — extends Prrr to bypass the 3-check VRF system for unit testing.
 *      forceSubmit() directly sets epochSk and calls _processBlock, letting tests
 *      control score outcomes by choosing specific (Sk, reportHash) pairs.
 *
 *      NOTE: must NOT start with "test" — Foundry treats test-prefixed functions
 *      as fuzz targets and will call forceSubmit with random args, causing spurious fails.
 */
contract MockPrrr is Prrr {
    /// @dev Fixed Qk used by forceSubmit so test score helpers can use the same value.
    bytes32 internal constant FORCE_QK = keccak256("force_qk");

    function forceSubmit(
        uint64  epochId,
        bytes32 Sk,
        bytes32 rank1Hash,
        bytes32 rank2Hash
    ) external {
        if (epochSk[epochId] != bytes32(0)) revert EpochAlreadySubmitted();
        epochSk[epochId] = Sk;
        epochQk[epochId] = FORCE_QK;
        _settleEpoch(epochId, Sk, FORCE_QK, rank1Hash, rank2Hash);
        challengeDeadline[epochId] = block.timestamp + CHALLENGE_DURATION;
    }
}

/**
 * @title  PrrrTest
 * @notice Unit tests for Prrr.sol (v5).
 *
 *         Test groups:
 *         A. initGame
 *         B. commitSk                   (includes v5 sentinel guard)
 *         C. enter
 *         D. submitBlock                (includes v5 sentinel guards)
 *         E. Algorithm 3 — all 5 cases
 *         F. phaseOf
 *         G. withdrawReward
 *         H. reclaimDeposit             (new in v5)
 *         I. markFraudProven
 */
contract PrrrTest is Test {

    MockPrrr prrr;

    // ── Actors ────────────────────────────────────────────────────────────────

    address owner         = makeAddr("owner");
    address alice         = makeAddr("alice");
    address bob           = makeAddr("bob");
    address carol         = makeAddr("carol");
    address fraudProofAddr = makeAddr("fraudproof");

    // Anvil key #0 — deterministic validator
    uint256 constant VALIDATOR_PK = 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80;
    address immutable validatorAddr;

    // ── Game config ───────────────────────────────────────────────────────────

    uint64  constant START_BLOCK = 1000;
    uint64  constant INTERVAL    = 500;   // > TPUB(50) + RANDAO_LOOKAHEAD(128) + 256 = 434
    // futureBlock for epoch 1 = 1000 + 500 + 128 = 1628

    // Protocol constants (mirrored from Prrr for test assertions)
    uint256 constant DEPOSIT = 0.0003 ether; // == RMAX
    uint256 constant RMIN    = 0.0001 ether;
    uint256 constant RMAX    = 0.0003 ether;

    bytes32 constant SK_TEST  = keccak256("test_sk");
    /// @dev Must match MockPrrr.FORCE_QK so score helpers agree with forceSubmit outcomes.
    bytes32 constant FORCE_QK = keccak256("force_qk");

    // ── Constructor ───────────────────────────────────────────────────────────

    constructor() {
        validatorAddr = vm.addr(VALIDATOR_PK);
    }

    // ── setUp ─────────────────────────────────────────────────────────────────

    function setUp() public {
        vm.prank(owner);
        prrr = new MockPrrr();

        vm.prank(owner);
        prrr.initGame(validatorAddr, fraudProofAddr, START_BLOCK, INTERVAL);

        vm.deal(alice,        10 ether);
        vm.deal(bob,          10 ether);
        vm.deal(carol,        10 ether);
        vm.deal(validatorAddr, 1 ether);
    }

    // ── Helpers ───────────────────────────────────────────────────────────────

    /// @dev Roll into the commit window for the given epoch.
    function _inCommitWindow(uint64 epochId) internal {
        vm.roll(prrr.epochStartBlock(epochId));
    }

    /// @dev Agent enters current epoch with given hash.
    function _enterAs(address agent, bytes32 hash) internal {
        vm.prank(agent);
        prrr.enter{ value: DEPOSIT }(hash);
    }

    /// @dev Validator commits Sk for an epoch (must be before futureBlock).
    function _commitSk(uint64 epochId, bytes32 Sk) internal {
        vm.prank(validatorAddr);
        prrr.commitSk(epochId, keccak256(abi.encodePacked(Sk)));
    }

    /// @dev MockPrrr bypass: rolls to futureBlock+1 (BLOCK window) then
    ///      directly submits without VRF checks.  After return, phaseOf
    ///      returns CHALLENGE since epochSk is set.
    function _forceSubmit(
        uint64  epochId,
        bytes32 Sk,
        bytes32 rank1Hash,
        bytes32 rank2Hash
    ) internal {
        uint64 futureBlock = prrr.epochFutureBlock(epochId);
        vm.roll(futureBlock + 1);
        vm.prank(validatorAddr);
        prrr.forceSubmit(epochId, Sk, rank1Hash, rank2Hash);
    }

    /// @dev Full real submitBlock via ECDSA + HeaderBuilder + vm.setBlockhash.
    ///      Assumes commitSk has already been called for this epoch.
    ///      Rolls to futureBlock+1, sets blockhash, signs, then submits.
    function _fullSubmitBlock(
        uint64  epochId,
        bytes32 Sk,
        bytes32 rank1Hash,
        bytes32 rank2Hash
    ) internal {
        uint64  futureBlock = prrr.epochFutureBlock(epochId);
        bytes32 testRandao  = keccak256(abi.encodePacked("randao", epochId));
        bytes memory header = HeaderBuilder.build(testRandao);

        // Roll past futureBlock first — vm.setBlockhash requires blockNum <= current
        vm.roll(futureBlock + 1);
        vm.setBlockhash(futureBlock, keccak256(header));

        bytes32 digest  = keccak256(abi.encodePacked(testRandao, Sk));
        bytes32 ethHash = MessageHashUtils.toEthSignedMessageHash(digest);
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(VALIDATOR_PK, ethHash);
        bytes memory sig = abi.encodePacked(r, s, v);

        vm.prank(validatorAddr);
        prrr.submitBlock(epochId, Sk, sig, header, rank1Hash, rank2Hash);
    }

    /// @dev Warp past the challenge deadline so the epoch reaches CLOSED.
    function _inClosed(uint64 epochId) internal {
        vm.warp(prrr.challengeDeadline(epochId) + 1);
    }

    /// @dev Find a reportHash that scores RMAX with the given Sk and FORCE_QK.
    function _findRmax(bytes32 Sk) internal pure returns (bytes32) {
        for (uint256 i = 0; i < 10000; i++) {
            bytes32 h = keccak256(abi.encodePacked("rmax_search", Sk, i));
            if (VRFVerifier.score(Sk, h, FORCE_QK) == VRFVerifier.RMAX) return h;
        }
        revert("_findRmax: not found in 10000 attempts");
    }

    /// @dev Find a reportHash that scores RMIN with the given Sk and FORCE_QK.
    function _findRmin(bytes32 Sk) internal pure returns (bytes32) {
        for (uint256 i = 0; i < 200; i++) {
            bytes32 h = keccak256(abi.encodePacked("rmin_search", Sk, i));
            if (VRFVerifier.score(Sk, h, FORCE_QK) == VRFVerifier.RMIN) return h;
        }
        revert("_findRmin: not found");
    }

    /// @dev Find two distinct reportHashes both scoring RMAX with the given Sk and FORCE_QK.
    function _findTwoRmax(bytes32 Sk) internal pure returns (bytes32 h1, bytes32 h2) {
        uint256 found;
        for (uint256 i = 0; i < 10000 && found < 2; i++) {
            bytes32 h = keccak256(abi.encodePacked("rmax_search", Sk, i));
            if (VRFVerifier.score(Sk, h, FORCE_QK) == VRFVerifier.RMAX) {
                if (found == 0) h1 = h;
                else            h2 = h;
                found++;
            }
        }
        require(found == 2, "_findTwoRmax: not enough RMAX hashes found");
    }

    // ── A. initGame ───────────────────────────────────────────────────────────

    function test_initGame_state() public view {
        assertEq(prrr.validator(),   validatorAddr);
        assertEq(prrr.fraudProof(),  fraudProofAddr);
        assertEq(prrr.startBlock(),  START_BLOCK);
        assertEq(prrr.epochLength(), INTERVAL);
        assertTrue(prrr.initialised());
    }

    function test_initGame_already_initialised_reverts() public {
        vm.prank(owner);
        vm.expectRevert(Prrr.AlreadyInitialised.selector);
        prrr.initGame(validatorAddr, fraudProofAddr, START_BLOCK, INTERVAL);
    }

    function test_initGame_not_owner_reverts() public {
        MockPrrr fresh = new MockPrrr();
        // 'fresh' owner is address(this); prank as alice (not owner)
        vm.prank(alice);
        vm.expectRevert(Prrr.NotOwner.selector);
        fresh.initGame(validatorAddr, fraudProofAddr, START_BLOCK, INTERVAL);
    }

    function test_initGame_zero_validator_reverts() public {
        MockPrrr fresh = new MockPrrr();
        vm.expectRevert(Prrr.ZeroAddress.selector);
        fresh.initGame(address(0), fraudProofAddr, START_BLOCK, INTERVAL);
    }

    function test_initGame_zero_fraudProof_reverts() public {
        MockPrrr fresh = new MockPrrr();
        vm.expectRevert(Prrr.ZeroAddress.selector);
        fresh.initGame(validatorAddr, address(0), START_BLOCK, INTERVAL);
    }

    function test_initGame_invalid_interval_reverts() public {
        MockPrrr fresh = new MockPrrr();
        vm.expectRevert(Prrr.InvalidInterval.selector);
        // 434 = TPUB(50) + RANDAO_LOOKAHEAD(128) + 256 — must be strictly greater
        fresh.initGame(validatorAddr, fraudProofAddr, START_BLOCK, 434);
    }

    // ── B. commitSk ───────────────────────────────────────────────────────────

    function test_commitSk_happy_path() public {
        _inCommitWindow(1);
        bytes32 commitment = keccak256(abi.encodePacked(SK_TEST));
        vm.prank(validatorAddr);
        prrr.commitSk(1, commitment);
        assertEq(prrr.skCommitments(1), commitment);
    }

    /// @notice v5 sentinel guard: skCommitment == bytes32(0) must revert.
    ///         Without this guard, a validator could use 0 to keep the mapping
    ///         unset and call commitSk twice, overriding the first commitment.
    function test_commitSk_zero_sentinel_reverts() public {
        _inCommitWindow(1);
        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.InvalidSkCommitment.selector);
        prrr.commitSk(1, bytes32(0));
    }

    function test_commitSk_already_committed_reverts() public {
        _inCommitWindow(1);
        _commitSk(1, SK_TEST);
        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.AlreadyCommitted.selector);
        prrr.commitSk(1, keccak256(abi.encodePacked(SK_TEST)));
    }

    function test_commitSk_deadline_passed_reverts() public {
        uint64 futureBlock = prrr.epochFutureBlock(1);
        vm.roll(futureBlock); // at or past deadline
        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.CommitDeadlinePassed.selector);
        prrr.commitSk(1, keccak256(abi.encodePacked(SK_TEST)));
    }

    function test_commitSk_not_validator_reverts() public {
        _inCommitWindow(1);
        vm.prank(alice);
        vm.expectRevert(Prrr.NotValidator.selector);
        prrr.commitSk(1, keccak256(abi.encodePacked(SK_TEST)));
    }

    // ── C. enter ──────────────────────────────────────────────────────────────

    function test_enter_happy_path() public {
        _inCommitWindow(1);
        bytes32 hash = keccak256("alice_report");
        _enterAs(alice, hash);
        assertEq(prrr.getCommit(1, alice), hash);
        assertTrue(prrr.hasEntered(1, alice));
    }

    function test_enter_wrong_phase_reverts() public {
        // Before startBlock: IDLE
        vm.roll(START_BLOCK - 1);
        vm.prank(alice);
        vm.expectRevert();
        prrr.enter{ value: DEPOSIT }(keccak256("hash"));
    }

    function test_enter_wrong_deposit_reverts() public {
        _inCommitWindow(1);
        vm.prank(alice);
        vm.expectRevert();
        prrr.enter{ value: DEPOSIT - 1 }(keccak256("hash"));
    }

    function test_enter_zero_hash_reverts() public {
        _inCommitWindow(1);
        vm.prank(alice);
        vm.expectRevert(Prrr.InvalidReportHash.selector);
        prrr.enter{ value: DEPOSIT }(bytes32(0));
    }

    function test_enter_already_entered_reverts() public {
        _inCommitWindow(1);
        bytes32 hash = keccak256("alice_report");
        _enterAs(alice, hash);
        vm.prank(alice);
        vm.expectRevert(Prrr.AlreadyEntered.selector);
        prrr.enter{ value: DEPOSIT }(keccak256("alice_report_2"));
    }

    function test_enter_duplicate_hash_reverts() public {
        _inCommitWindow(1);
        bytes32 hash = keccak256("shared_report");
        _enterAs(alice, hash);
        vm.prank(bob);
        vm.expectRevert(Prrr.InvalidReportHash.selector);
        prrr.enter{ value: DEPOSIT }(hash);
    }

    // ── D. submitBlock ────────────────────────────────────────────────────────

    /// @notice v5 sentinel guard: Sk == bytes32(0) must revert before any other check.
    ///         Without this guard a second submitBlock could slide past the
    ///         epochSk != bytes32(0) re-submission guard.
    function test_submitBlock_invalid_sk_sentinel_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        // No need for a valid window — InvalidSk is checked first
        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.InvalidSk.selector);
        prrr.submitBlock(1, bytes32(0), new bytes(65), new bytes(1), rpt, bytes32(0));
    }

    /// @notice v5 sentinel guard: rank1Hash == rank2Hash (non-zero) must revert.
    ///         Prevents the same agent being assigned rewards twice then overwritten.
    function test_submitBlock_duplicate_hashes_sentinel_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        // DuplicateRankHashes is checked second — before window check
        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.DuplicateRankHashes.selector);
        prrr.submitBlock(1, SK_TEST, new bytes(65), new bytes(1), rpt, rpt);
    }

    function test_submitBlock_not_yet_committed_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        // skip commitSk — roll to block window, provide matching blockhash
        uint64  futureBlock = prrr.epochFutureBlock(1);
        bytes32 testRandao  = keccak256(abi.encodePacked("randao", uint64(1)));
        bytes memory header = HeaderBuilder.build(testRandao);
        vm.roll(futureBlock + 1);
        vm.setBlockhash(futureBlock, keccak256(header));

        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.NotYetCommitted.selector);
        prrr.submitBlock(1, SK_TEST, new bytes(65), header, rpt, bytes32(0));
    }

    function test_submitBlock_bad_header_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _commitSk(1, SK_TEST);

        uint64 futureBlock = prrr.epochFutureBlock(1);
        // Roll to window but do NOT set blockhash — keccak(header) won't match
        vm.roll(futureBlock + 1);

        bytes memory header = HeaderBuilder.build(keccak256("some_randao"));
        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.HeaderHashMismatch.selector);
        prrr.submitBlock(1, SK_TEST, new bytes(65), header, rpt, bytes32(0));
    }

    function test_submitBlock_invalid_proof_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _commitSk(1, SK_TEST);

        uint64  futureBlock = prrr.epochFutureBlock(1);
        bytes32 testRandao  = keccak256(abi.encodePacked("randao", uint64(1)));
        bytes memory header = HeaderBuilder.build(testRandao);
        vm.roll(futureBlock + 1);
        vm.setBlockhash(futureBlock, keccak256(header));

        // Sign with wrong key
        uint256 wrongPK = 0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d;
        bytes32 digest  = keccak256(abi.encodePacked(testRandao, SK_TEST));
        bytes32 ethHash = MessageHashUtils.toEthSignedMessageHash(digest);
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(wrongPK, ethHash);
        bytes memory wrongSig = abi.encodePacked(r, s, v);

        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.ECDSAVerificationFailed.selector);
        prrr.submitBlock(1, SK_TEST, wrongSig, header, rpt, bytes32(0));
    }

    /// @notice Full happy-path submitBlock with real ECDSA + HeaderBuilder.
    function test_submitBlock_full_happy_path() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _commitSk(1, SK_TEST);
        _fullSubmitBlock(1, SK_TEST, rpt, bytes32(0));

        assertEq(prrr.epochSk(1), SK_TEST);
        assertEq(uint8(prrr.phaseOf(1)), uint8(Prrr.Phase.CHALLENGE));
    }

    function test_submitBlock_already_submitted_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _commitSk(1, SK_TEST);
        _fullSubmitBlock(1, SK_TEST, rpt, bytes32(0));

        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.EpochAlreadySubmitted.selector);
        prrr.submitBlock(1, SK_TEST, new bytes(65), new bytes(1), rpt, bytes32(0));
    }

    function test_submitBlock_window_not_open_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _commitSk(1, SK_TEST);
        // Still in commit window — before futureBlock
        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.WindowNotOpen.selector);
        prrr.submitBlock(1, SK_TEST, new bytes(65), new bytes(1), rpt, bytes32(0));
    }

    // ── E. Algorithm 3 ────────────────────────────────────────────────────────

    /**
     * @notice Regression: non-zero rank2Hash that was never entered must revert
     *         with InvalidRank2.  Without this guard the epoch silently degrades
     *         to Case 2, letting a validator earn RMIN by passing garbage bytes
     *         instead of a genuine succinct submission.
     */
    function test_processBlock_unregistered_rank2Hash_reverts() public {
        _inCommitWindow(1);
        bytes32 h1       = _findRmax(SK_TEST);
        bytes32 fakeRank2 = keccak256("not_registered_by_anyone");
        _enterAs(alice, h1);

        vm.prank(validatorAddr);
        vm.expectRevert(Prrr.InvalidRank2.selector);
        prrr.forceSubmit(1, SK_TEST, h1, fakeRank2);
    }

    /**
     * @notice Case 1 — standard: s1 >= s2 > RMIN.
     *         With polarised scoring both must be RMAX.
     *         Tie (s1 == s2 == RMAX): rank1 earns 0, validator earns RMAX.
     *         Correct per paper §5.2.4 Case 1.
     */
    function test_case1_both_rmax_tie_rank1_earns_zero() public {
        _inCommitWindow(1);
        (bytes32 h1, bytes32 h2) = _findTwoRmax(SK_TEST);
        _enterAs(alice, h1);
        _enterAs(bob,   h2);

        _forceSubmit(1, SK_TEST, h1, h2);

        // rank1Reward = RMAX - RMAX = 0
        assertEq(prrr.pendingRewards(1, alice),         0);
        // validatorReward = RMAX
        assertEq(prrr.pendingRewards(1, validatorAddr), RMAX);
    }

    /**
     * @notice Case 2 — succinct: only one qualifying report (rank2Hash == 0).
     *         rank1 earns s1 - RMIN, validator earns RMIN.
     */
    function test_case2_succinct_one_report() public {
        _inCommitWindow(1);
        bytes32 h1 = _findRmax(SK_TEST);
        _enterAs(alice, h1);

        _forceSubmit(1, SK_TEST, h1, bytes32(0));

        assertEq(prrr.pendingRewards(1, alice),         RMAX - RMIN);
        assertEq(prrr.pendingRewards(1, validatorAddr), RMIN);
    }

    /**
     * @notice Case 2 with RMIN score for rank1.
     *         rank1 earns RMIN - RMIN = 0, validator earns RMIN.
     */
    function test_case2_succinct_rmin_rank1_earns_zero() public {
        _inCommitWindow(1);
        bytes32 h1 = _findRmin(SK_TEST);
        _enterAs(alice, h1);

        _forceSubmit(1, SK_TEST, h1, bytes32(0));

        assertEq(prrr.pendingRewards(1, alice),         0);
        assertEq(prrr.pendingRewards(1, validatorAddr), RMIN);
    }

    /**
     * @notice Case 4 — wrong order: s1 < s2 (rank1 has lower score than rank2).
     *         Validator is penalised: earns 0.
     *         Validator's withheld share redistributed to rank1: rank1 earns s1 = RMIN.
     */
    function test_case4_wrong_order_validator_earns_zero() public {
        _inCommitWindow(1);
        bytes32 hLow  = _findRmin(SK_TEST); // s1 = RMIN
        bytes32 hHigh = _findRmax(SK_TEST); // s2 = RMAX — wrong order

        _enterAs(alice, hLow);
        _enterAs(bob,   hHigh);

        _forceSubmit(1, SK_TEST, hLow, hHigh);

        // Case 4: s1(RMIN) < s2(RMAX) — validator earns 0, rank1 earns full s1 = RMIN
        assertEq(prrr.pendingRewards(1, alice),         RMIN);
        assertEq(prrr.pendingRewards(1, validatorAddr), 0);
    }

    /**
     * @notice Case 5 — s2 == RMIN.
     *         Validator earns 0 (punishment).
     *         Validator's withheld share redistributed to rank1: rank1 earns full s1 = RMAX.
     */
    function test_case5_rank2_rmin_validator_earns_zero() public {
        _inCommitWindow(1);
        bytes32 hHigh = _findRmax(SK_TEST); // s1 = RMAX
        bytes32 hLow  = _findRmin(SK_TEST); // s2 = RMIN

        _enterAs(alice, hHigh);
        _enterAs(bob,   hLow);

        _forceSubmit(1, SK_TEST, hHigh, hLow);

        // Case 5: s2 == RMIN — validator earns 0, rank1 earns full s1 = RMAX
        assertEq(prrr.pendingRewards(1, alice),         RMAX);
        assertEq(prrr.pendingRewards(1, validatorAddr), 0);
    }

    // ── F. phaseOf ────────────────────────────────────────────────────────────

    function test_phase_idle_before_start() public view {
        assertEq(uint8(prrr.phaseOf(1)), uint8(Prrr.Phase.IDLE));
    }

    /// @notice Regression: phaseOf(0) must return IDLE, not panic.
    ///         currentEpochId() returns 0 before startBlock; currentPhase()
    ///         forwards that to phaseOf(), which previously underflowed on
    ///         epochStartBlock(0) — (0 - 1) as uint64 is an arithmetic panic.
    function test_phase_epoch_zero_returns_idle_no_underflow() public view {
        // block.number is 1 by default in Foundry — before START_BLOCK (1000)
        assertEq(prrr.currentEpochId(), 0, "currentEpochId must be 0 before startBlock");
        assertEq(uint8(prrr.phaseOf(0)), uint8(Prrr.Phase.IDLE), "phaseOf(0) must be IDLE");
        assertEq(uint8(prrr.currentPhase()), uint8(Prrr.Phase.IDLE), "currentPhase must be IDLE");
    }

    function test_phase_commit_at_epoch_start() public {
        _inCommitWindow(1);
        assertEq(uint8(prrr.phaseOf(1)), uint8(Prrr.Phase.COMMIT));
    }

    function test_phase_idle_after_tpub_no_submit() public {
        // After TPUB, before futureBlock — IDLE (window not yet open)
        vm.roll(prrr.epochStartBlock(1) + prrr.TPUB() + 1);
        assertEq(uint8(prrr.phaseOf(1)), uint8(Prrr.Phase.IDLE));
    }

    function test_phase_block_in_submit_window() public {
        uint64 futureBlock = prrr.epochFutureBlock(1);
        vm.roll(futureBlock + 1);
        assertEq(uint8(prrr.phaseOf(1)), uint8(Prrr.Phase.BLOCK));
    }

    function test_phase_challenge_after_submit() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _forceSubmit(1, SK_TEST, rpt, bytes32(0));
        assertEq(uint8(prrr.phaseOf(1)), uint8(Prrr.Phase.CHALLENGE));
    }

    function test_phase_closed_after_challenge_deadline() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _forceSubmit(1, SK_TEST, rpt, bytes32(0));
        _inClosed(1);
        assertEq(uint8(prrr.phaseOf(1)), uint8(Prrr.Phase.CLOSED));
    }

    // ── G. withdrawReward ─────────────────────────────────────────────────────

    function test_withdrawReward_after_challenge_window() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _forceSubmit(1, SK_TEST, rpt, bytes32(0));
        _inClosed(1);

        uint256 balBefore = alice.balance;
        vm.prank(alice);
        prrr.withdrawReward(1);

        assertEq(alice.balance - balBefore, RMAX - RMIN); // Case 2 reward
        assertEq(prrr.pendingRewards(1, alice), 0);
    }

    function test_withdrawReward_not_closed_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _forceSubmit(1, SK_TEST, rpt, bytes32(0));
        // Still in CHALLENGE phase

        vm.prank(alice);
        vm.expectRevert(Prrr.ChallengeWindowNotClosed.selector);
        prrr.withdrawReward(1);
    }

    function test_withdrawReward_no_pending_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _forceSubmit(1, SK_TEST, rpt, bytes32(0));
        _inClosed(1);

        vm.prank(bob); // bob has no reward
        vm.expectRevert(Prrr.NoPendingReward.selector);
        prrr.withdrawReward(1);
    }

    // ── H. reclaimDeposit (new in v5) ─────────────────────────────────────────

    /**
     * @notice reclaimDeposit must revert while the submit window has not yet expired.
     */
    function test_reclaimDeposit_before_window_expired_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);

        // futureBlock + 255 is still within the window
        uint64 futureBlock = prrr.epochFutureBlock(1);
        vm.roll(futureBlock + 255);

        vm.prank(alice);
        vm.expectRevert(Prrr.SubmitWindowNotExpired.selector);
        prrr.reclaimDeposit(1);
    }

    /**
     * @notice reclaimDeposit succeeds once futureBlock + 256 has passed
     *         and no block was submitted.
     */
    function test_reclaimDeposit_after_window_expired_succeeds() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);

        uint64 futureBlock = prrr.epochFutureBlock(1);
        vm.roll(futureBlock + 257); // window fully expired, no submit

        uint256 balBefore = alice.balance;
        vm.prank(alice);
        prrr.reclaimDeposit(1);

        assertEq(alice.balance - balBefore, DEPOSIT);
        assertEq(prrr.getCommit(1, alice), bytes32(0)); // slot cleared
    }

    /**
     * @notice reclaimDeposit must revert when the validator did submit.
     */
    function test_reclaimDeposit_epoch_was_submitted_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _forceSubmit(1, SK_TEST, rpt, bytes32(0)); // rolls to futureBlock+1

        // Roll well past window
        vm.roll(prrr.epochFutureBlock(1) + 257);

        vm.prank(alice);
        vm.expectRevert(Prrr.EpochAlreadySettled.selector);
        prrr.reclaimDeposit(1);
    }

    function test_reclaimDeposit_no_deposit_reverts() public {
        uint64 futureBlock = prrr.epochFutureBlock(1);
        vm.roll(futureBlock + 257);

        vm.prank(bob); // bob never entered
        vm.expectRevert(Prrr.NoDepositToReclaim.selector);
        prrr.reclaimDeposit(1);
    }

    // ── I. markFraudProven ────────────────────────────────────────────────────

    function test_markFraudProven_zeroes_rewards() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _forceSubmit(1, SK_TEST, rpt, bytes32(0)); // succinct — CHALLENGE phase after this

        uint256 validatorReward = prrr.pendingRewards(1, validatorAddr);
        assertTrue(validatorReward > 0, "validator must have a pending reward");

        // rpt scores RMAX > RMIN — valid excluded hash for the succinct fraud check
        vm.prank(fraudProofAddr);
        prrr.markFraudProven(1, rpt);

        assertEq(prrr.pendingRewards(1, validatorAddr), 0);
        assertEq(prrr.pendingRewards(1, alice),         0);
        assertTrue(prrr.fraudProven(1));
    }

    function test_markFraudProven_not_fraud_proof_reverts() public {
        _inCommitWindow(1);
        bytes32 rpt = _findRmax(SK_TEST);
        _enterAs(alice, rpt);
        _forceSubmit(1, SK_TEST, rpt, bytes32(0));

        vm.prank(alice);
        vm.expectRevert(Prrr.NotFraudProof.selector);
        prrr.markFraudProven(1, rpt);
    }
}
