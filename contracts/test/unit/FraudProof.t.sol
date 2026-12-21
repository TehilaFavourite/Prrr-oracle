// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "forge-std/Test.sol";
import "../../src/Prrr.sol";
import "../../src/FraudProof.sol";
import "../../src/lib/VRFVerifier.sol";

// Inline MockPrrr for FraudProof tests — mirrors the one in Prrr.t.sol.
// Named MockPrrrFP to avoid collision if both test files run in the same suite.
// NOTE: must NOT start with "test" — Foundry treats test-prefixed functions
// as fuzz targets and will call with random args, causing spurious fails.
contract MockPrrrFP is Prrr {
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
 * @title  FraudProofTest
 * @notice Unit tests for FraudProof.sol (v5).
 *
 *         Test groups:
 *         A. Deployment & setPrrr
 *         B. challenge() — succinct fraud (validator omitted a qualifying agent)
 *         C. challenge() — revert paths
 *         D. withdrawBounty
 *         E. withdrawRemainder
 */
contract FraudProofTest is Test {

    MockPrrrFP prrr;
    FraudProof fp;

    // ── Actors ────────────────────────────────────────────────────────────────

    address alice         = makeAddr("alice");   // rank1
    address carol         = makeAddr("carol");   // challenger (excluded)
    address validatorAddr = makeAddr("validator");

    // ── Config ────────────────────────────────────────────────────────────────

    uint64  constant START_BLOCK = 1000;
    uint64  constant INTERVAL    = 500;

    uint256 constant DEPOSIT = 0.0003 ether; // == RMAX
    uint256 constant RMIN    = 0.0001 ether;
    uint256 constant RMAX    = 0.0003 ether;

    bytes32 constant SK_TEST  = keccak256("test_sk_fp");
    /// @dev Must match MockPrrrFP.FORCE_QK so score helpers agree with forceSubmit outcomes.
    bytes32 constant FORCE_QK = keccak256("force_qk");

    // ── Helpers ───────────────────────────────────────────────────────────────

    function _findRmax(bytes32 Sk) internal pure returns (bytes32) {
        for (uint256 i = 0; i < 10000; i++) {
            bytes32 h = keccak256(abi.encodePacked("rmax_fp", Sk, i));
            if (VRFVerifier.score(Sk, h, FORCE_QK) == VRFVerifier.RMAX) return h;
        }
        revert("_findRmax: not found");
    }

    /// @dev Find a second distinct RMAX hash starting search after the first.
    function _findRmax2(bytes32 Sk, bytes32 exclude) internal pure returns (bytes32) {
        for (uint256 i = 0; i < 10000; i++) {
            bytes32 h = keccak256(abi.encodePacked("rmax_fp2", Sk, i));
            if (VRFVerifier.score(Sk, h, FORCE_QK) == VRFVerifier.RMAX && h != exclude) return h;
        }
        revert("_findRmax2: not found");
    }

    function _findRmin(bytes32 Sk) internal pure returns (bytes32) {
        for (uint256 i = 0; i < 200; i++) {
            bytes32 h = keccak256(abi.encodePacked("rmin_fp", Sk, i));
            if (VRFVerifier.score(Sk, h, FORCE_QK) == VRFVerifier.RMIN) return h;
        }
        revert("_findRmin: not found");
    }

    function _inCommitWindow(uint64 epochId) internal {
        vm.roll(prrr.epochStartBlock(epochId));
    }

    function _enterAs(address agent, bytes32 hash) internal {
        vm.prank(agent);
        prrr.enter{ value: DEPOSIT }(hash);
    }

    /// @dev forceSubmit + roll to futureBlock+1 so phaseOf returns CHALLENGE.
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

    // ── setUp ─────────────────────────────────────────────────────────────────

    /**
     * @dev Deployment order:
     *      1. Deploy FraudProof (deployer = address(this))
     *      2. Deploy MockPrrrFP with fraudProof = address(fp)
     *      3. fp.setPrrr(address(prrr))
     */
    function setUp() public {
        fp   = new FraudProof();
        prrr = new MockPrrrFP();

        prrr.initGame(validatorAddr, address(fp), START_BLOCK, INTERVAL);
        fp.setPrrr(payable(address(prrr)));

        vm.deal(alice,         10 ether);
        vm.deal(carol,         10 ether);
        vm.deal(validatorAddr,  1 ether);
    }

    // ── A. Deployment & setPrrr ───────────────────────────────────────────────

    function test_setPrrr_state() public view {
        assertEq(address(fp.prrr()), address(prrr));
        assertEq(fp.deployer(),      address(this));
    }

    function test_setPrrr_already_set_reverts() public {
        vm.expectRevert(FraudProof.AlreadySet.selector);
        fp.setPrrr(payable(address(prrr)));
    }

    function test_setPrrr_not_deployer_reverts() public {
        FraudProof fresh = new FraudProof();
        vm.prank(alice);
        vm.expectRevert(FraudProof.NotDeployer.selector);
        fresh.setPrrr(payable(address(prrr)));
    }

    function test_setPrrr_zero_address_reverts() public {
        FraudProof fresh = new FraudProof();
        vm.expectRevert(FraudProof.ZeroAddress.selector);
        fresh.setPrrr(payable(address(0)));
    }

    // ── B. challenge() — succinct fraud ───────────────────────────────────────

    /**
     * @notice Succinct fraud scenario:
     *         - alice enters with an RMAX hash (rank1)
     *         - carol enters with a different RMAX hash (should be rank2, but excluded)
     *         - validator submits succinctly (rank2Hash = 0) — earns only RMIN
     *         - carol challenges: carol's RMAX score > RMIN (qualifying threshold)
     *         - markFraudProven transfers RMIN from Prrr to FraudProof
     *         - carol's pending bounty = RMIN / 2
     */
    function test_challenge_succinct_fraud_happy_path() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmax2(SK_TEST, aliceHash);

        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        _forceSubmit(1, SK_TEST, aliceHash, bytes32(0)); // succinct — omits carol

        vm.prank(carol);
        fp.challenge(1, carolHash);

        assertEq(fp.pendingBounty(carol), RMIN / 2, "carol bounty must be RMIN/2");
        assertTrue(prrr.fraudProven(1));
    }

    function test_challenge_allocates_50pct_bounty() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmax2(SK_TEST, aliceHash);

        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        _forceSubmit(1, SK_TEST, aliceHash, bytes32(0));

        uint256 fpBalBefore = address(fp).balance;
        vm.prank(carol);
        fp.challenge(1, carolHash);

        uint256 received = address(fp).balance - fpBalBefore;
        // 50% to carol, 50% stays in fp for deployer
        assertEq(fp.pendingBounty(carol), received / 2);
    }

    // ── C. challenge() — revert paths ─────────────────────────────────────────

    function test_challenge_prrr_not_set_reverts() public {
        FraudProof fresh = new FraudProof();
        vm.expectRevert(FraudProof.PrrrNotSet.selector);
        fresh.challenge(1, keccak256("hash"));
    }

    function test_challenge_not_challenge_phase_reverts() public {
        // Epoch 1 never submitted — still COMMIT phase
        _inCommitWindow(1);
        bytes32 carolHash = _findRmax(SK_TEST);
        _enterAs(carol, carolHash);

        vm.prank(carol);
        vm.expectRevert(FraudProof.NotChallengePhase.selector);
        fp.challenge(1, carolHash);
    }

    function test_challenge_already_fraud_proven_reverts() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmax2(SK_TEST, aliceHash);
        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        _forceSubmit(1, SK_TEST, aliceHash, bytes32(0));

        vm.prank(carol);
        fp.challenge(1, carolHash); // first challenge

        vm.prank(carol);
        vm.expectRevert(FraudProof.AlreadyFraudProven.selector);
        fp.challenge(1, carolHash); // second challenge fails
    }

    function test_challenge_hash_not_yours_reverts() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmax2(SK_TEST, aliceHash);
        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        _forceSubmit(1, SK_TEST, aliceHash, bytes32(0));

        // alice tries to claim carol's hash
        vm.prank(alice);
        vm.expectRevert(FraudProof.HashNotYours.selector);
        fp.challenge(1, carolHash);
    }

    function test_challenge_not_excluded_reverts() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmax2(SK_TEST, aliceHash);
        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        // Submit with carol as rank2 — carol is NOT excluded
        _forceSubmit(1, SK_TEST, aliceHash, carolHash);

        vm.prank(carol);
        vm.expectRevert(FraudProof.NotExcluded.selector);
        fp.challenge(1, carolHash);
    }

    function test_challenge_score_too_low_reverts() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmin(SK_TEST); // RMIN score — not > RMIN
        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        _forceSubmit(1, SK_TEST, aliceHash, bytes32(0)); // succinct

        vm.prank(carol);
        vm.expectRevert(FraudProof.ScoreTooLow.selector);
        fp.challenge(1, carolHash);
    }

    // ── D. withdrawBounty ─────────────────────────────────────────────────────

    function test_withdrawBounty_happy_path() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmax2(SK_TEST, aliceHash);
        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        _forceSubmit(1, SK_TEST, aliceHash, bytes32(0));

        vm.prank(carol);
        fp.challenge(1, carolHash);

        uint256 bounty = fp.pendingBounty(carol);
        assertTrue(bounty > 0, "bounty must be non-zero");

        uint256 balBefore = carol.balance;
        vm.prank(carol);
        fp.withdrawBounty();

        assertEq(carol.balance - balBefore, bounty);
        assertEq(fp.pendingBounty(carol),   0);
    }

    function test_withdrawBounty_no_bounty_reverts() public {
        vm.prank(carol);
        vm.expectRevert(FraudProof.NoBounty.selector);
        fp.withdrawBounty();
    }

    // ── E. withdrawRemainder ──────────────────────────────────────────────────

    function test_withdrawRemainder_deployer_receives_50pct() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmax2(SK_TEST, aliceHash);
        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        _forceSubmit(1, SK_TEST, aliceHash, bytes32(0));

        vm.prank(carol);
        fp.challenge(1, carolHash);

        // Carol withdraws her half, deployer's half stays in fp
        vm.prank(carol);
        fp.withdrawBounty();

        uint256 remainder = address(fp).balance;
        assertTrue(remainder > 0, "deployer share must remain");

        uint256 deployerBefore = address(this).balance;
        fp.withdrawRemainder(); // deployer = address(this)
        assertEq(address(this).balance - deployerBefore, remainder);
    }

    /**
     * @notice Regression: deployer calling withdrawRemainder() BEFORE the challenger
     *         calls withdrawBounty() must not steal the challenger's bounty.
     *         The fix tracks totalPendingBounty and only withdraws the surplus.
     */
    function test_withdrawRemainder_before_withdrawBounty_does_not_steal_bounty() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmax2(SK_TEST, aliceHash);
        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        _forceSubmit(1, SK_TEST, aliceHash, bytes32(0));

        vm.prank(carol);
        fp.challenge(1, carolHash);

        uint256 carolBounty = fp.pendingBounty(carol);
        assertTrue(carolBounty > 0);

        // Deployer withdraws FIRST — must not touch carol's pending bounty
        fp.withdrawRemainder();

        // Carol can still withdraw her bounty
        uint256 carolBefore = carol.balance;
        vm.prank(carol);
        fp.withdrawBounty();
        assertEq(carol.balance - carolBefore, carolBounty,
            "carol must receive full bounty even after deployer withdraws first");
    }

    function test_totalPendingBounty_tracks_correctly() public {
        _inCommitWindow(1);
        bytes32 aliceHash = _findRmax(SK_TEST);
        bytes32 carolHash = _findRmax2(SK_TEST, aliceHash);
        _enterAs(alice, aliceHash);
        _enterAs(carol, carolHash);
        _forceSubmit(1, SK_TEST, aliceHash, bytes32(0));

        assertEq(fp.totalPendingBounty(), 0);

        vm.prank(carol);
        fp.challenge(1, carolHash);
        uint256 bounty = fp.pendingBounty(carol);
        assertEq(fp.totalPendingBounty(), bounty, "totalPendingBounty must equal carol's bounty");

        vm.prank(carol);
        fp.withdrawBounty();
        assertEq(fp.totalPendingBounty(), 0, "totalPendingBounty must be zero after withdrawal");
    }

    function test_withdrawRemainder_not_deployer_reverts() public {
        vm.prank(alice);
        vm.expectRevert(FraudProof.NotDeployer.selector);
        fp.withdrawRemainder();
    }

    function test_withdrawRemainder_empty_balance_reverts() public {
        vm.expectRevert(FraudProof.NoBounty.selector);
        fp.withdrawRemainder();
    }

    // Allow test contract to receive ETH (for withdrawRemainder test)
    receive() external payable {}
}
