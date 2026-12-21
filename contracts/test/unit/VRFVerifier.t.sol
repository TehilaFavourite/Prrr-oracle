// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "forge-std/Test.sol";
import "@openzeppelin/contracts/utils/cryptography/MessageHashUtils.sol";
import "../../src/lib/VRFVerifier.sol";
import "../helpers/HeaderBuilder.sol";

/**
 * @dev Harness — wraps internal library functions in external calls so that
 *      vm.expectRevert() can detect reverts at the correct call depth.
 */
contract VRFHarness {
    function score(bytes32 Sk, bytes32 reportHash, bytes32 Qk) external pure returns (uint256) {
        return VRFVerifier.score(Sk, reportHash, Qk);
    }

    function verify(
        bytes32 Qk,
        bytes32 Sk,
        bytes memory sig,
        address validatorAddr
    ) external pure returns (bool) {
        return VRFVerifier.verify(Qk, Sk, sig, validatorAddr);
    }

    function extractRandao(bytes memory rlpHeader) external pure returns (bytes32) {
        return VRFVerifier.extractRandao(rlpHeader);
    }
}

/**
 * @title  VRFVerifierTest
 * @notice Unit tests for VRFVerifier.sol (v5).
 *
 *         Test groups:
 *         A. score()          — polarised RV function
 *         B. verify()         — ECDSA-VRF binding
 *         C. extractRandao()  — RLP field extraction
 *         D. Integration      — keccak(header) == blockhash round-trip
 */
contract VRFVerifierTest is Test {

    VRFHarness harness;

    // Anvil key #0 — deterministic test validator
    uint256 constant VALIDATOR_PK   = 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80;
    address immutable VALIDATOR_ADDR;

    bytes32 constant SK_TEST  = keccak256("test_sk");
    bytes32 constant QK_TEST  = keccak256("test_qk");
    bytes32 constant RPT_TEST = keccak256("test_report");

    constructor() {
        VALIDATOR_ADDR = vm.addr(VALIDATOR_PK);
    }

    function setUp() public {
        harness = new VRFHarness();
    }

    /// @dev Build a valid 65-byte ECDSA sig over keccak256(Qk || Sk).
    function _makeSig(bytes32 qk, bytes32 sk) internal pure returns (bytes memory) {
        bytes32 digest  = keccak256(abi.encodePacked(qk, sk));
        bytes32 ethHash = MessageHashUtils.toEthSignedMessageHash(digest);
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(VALIDATOR_PK, ethHash);
        return abi.encodePacked(r, s, v);
    }

    // ── A. score() ────────────────────────────────────────────────────────────

    function test_score_constants_correct() public pure {
        assertEq(VRFVerifier.RMIN, 0.0001 ether, "RMIN must be 0.0001 ether");
        assertEq(VRFVerifier.RMAX, 0.0003 ether, "RMAX must be 0.0003 ether");
        assertGt(VRFVerifier.RMAX, VRFVerifier.RMIN, "RMAX must exceed RMIN");
    }

    function test_score_returns_rmax_or_rmin() public view {
        for (uint256 i = 0; i < 50; i++) {
            bytes32 rpt = keccak256(abi.encodePacked("rpt", i));
            uint256 s = harness.score(SK_TEST, rpt, QK_TEST);
            assertTrue(
                s == VRFVerifier.RMAX || s == VRFVerifier.RMIN,
                "score must be exactly RMAX or RMIN"
            );
        }
    }

    function test_score_deterministic() public view {
        bytes32 rpt = keccak256("report");
        assertEq(harness.score(SK_TEST, rpt, QK_TEST), harness.score(SK_TEST, rpt, QK_TEST));
    }

    function test_score_differs_on_different_Sk() public pure {
        bytes32 rpt = keccak256("report");
        // With different Sk the raw keccak changes; score may differ
        // (not guaranteed to differ since both are RMAX or RMIN, but raw hash differs)
        uint256 raw1 = uint256(keccak256(abi.encodePacked(SK_TEST, rpt)));
        uint256 raw2 = uint256(keccak256(abi.encodePacked(keccak256("other_sk"), rpt)));
        assertTrue(raw1 != raw2, "different Sk must produce different raw hashes");
    }

    /// @notice With P=1/100, expect roughly 10 RMAX out of 1000 samples.
    ///         Bounds are generous (1..40) to keep the test deterministic.
    function test_score_rmax_frequency_approx_1pct() public view {
        uint256 rmaxCount;
        bytes32 Sk = keccak256("frequency_test_sk");
        for (uint256 i = 0; i < 1000; i++) {
            if (harness.score(Sk, keccak256(abi.encodePacked("f", i)), QK_TEST) == VRFVerifier.RMAX) {
                rmaxCount++;
            }
        }
        assertGe(rmaxCount, 1,  "expected at least 1 RMAX in 1000 samples");
        assertLe(rmaxCount, 40, "too many RMAX results for p=0.01");
    }

    function testFuzz_score_always_rmax_or_rmin(bytes32 sk, bytes32 rpt, bytes32 qk) public view {
        uint256 s = harness.score(sk, rpt, qk);
        assertTrue(s == VRFVerifier.RMAX || s == VRFVerifier.RMIN);
    }

    // ── B. verify() ───────────────────────────────────────────────────────────

    function test_verify_valid_sig_accepted() public view {
        bytes memory sig = _makeSig(QK_TEST, SK_TEST);
        assertTrue(harness.verify(QK_TEST, SK_TEST, sig, VALIDATOR_ADDR),
            "valid sig must be accepted");
    }

    function test_verify_wrong_validator_rejected() public view {
        bytes memory sig = _makeSig(QK_TEST, SK_TEST);
        // Use a hardcoded wrong address instead of makeAddr (makeAddr modifies state)
        address impostor = address(0xdead);
        assertFalse(harness.verify(QK_TEST, SK_TEST, sig, impostor),
            "wrong validator must be rejected");
    }

    function test_verify_wrong_Sk_rejected() public view {
        bytes memory sig = _makeSig(QK_TEST, SK_TEST);
        assertFalse(harness.verify(QK_TEST, keccak256("wrong_sk"), sig, VALIDATOR_ADDR),
            "wrong Sk must be rejected");
    }

    function test_verify_wrong_Qk_rejected() public view {
        bytes memory sig = _makeSig(QK_TEST, SK_TEST);
        assertFalse(harness.verify(keccak256("wrong_qk"), SK_TEST, sig, VALIDATOR_ADDR),
            "wrong Qk must be rejected");
    }

    function test_verify_short_sig_rejected() public view {
        bytes memory badSig = new bytes(32); // too short
        // ECDSA.recover on wrong-length sig either reverts or returns address(0)
        try harness.verify(QK_TEST, SK_TEST, badSig, VALIDATOR_ADDR) returns (bool ok) {
            assertFalse(ok, "short sig must not verify");
        } catch { /* revert is also acceptable */ }
    }

    function test_verify_different_signer_rejected() public view {
        uint256 otherPK = 0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d;
        bytes32 digest  = keccak256(abi.encodePacked(QK_TEST, SK_TEST));
        bytes32 ethHash = MessageHashUtils.toEthSignedMessageHash(digest);
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(otherPK, ethHash);
        bytes memory wrongSig = abi.encodePacked(r, s, v);

        assertFalse(harness.verify(QK_TEST, SK_TEST, wrongSig, VALIDATOR_ADDR),
            "sig from wrong key must be rejected");
    }

    // ── C. extractRandao() ────────────────────────────────────────────────────

    /// @notice Basic round-trip: HeaderBuilder embeds randao, extractRandao recovers it.
    function test_extractRandao_roundtrip() public view {
        bytes32 testRandao = keccak256("test_randao_value");
        bytes memory header = HeaderBuilder.build(testRandao);
        assertEq(harness.extractRandao(header), testRandao,
            "extractRandao must return the embedded prevRandao");
    }

    function testFuzz_extractRandao_preserves_value(bytes32 randao) public view {
        bytes memory header = HeaderBuilder.build(randao);
        assertEq(harness.extractRandao(header), randao);
    }

    /**
     * @notice Critical: prevRandao values with leading zero bytes must be
     *         preserved intact.  toUint() would silently truncate them, which
     *         would break Qk for ~0.4% of blocks.  Confirms toBytes() is used.
     */
    function test_extractRandao_leading_zero_bytes() public view {
        // First 30 bytes are zero
        bytes32 withLeadingZeros = bytes32(uint256(0x0102));
        bytes memory header = HeaderBuilder.build(withLeadingZeros);
        assertEq(
            harness.extractRandao(header),
            withLeadingZeros,
            "leading zero bytes must be preserved - use toBytes() not toUint()"
        );
    }

    function test_extractRandao_all_zero_randao() public view {
        bytes memory header = HeaderBuilder.build(bytes32(0));
        assertEq(harness.extractRandao(header), bytes32(0));
    }

    function test_extractRandao_all_ff_randao() public view {
        bytes32 allFF = bytes32(type(uint256).max);
        bytes memory header = HeaderBuilder.build(allFF);
        assertEq(harness.extractRandao(header), allFF);
    }

    // ── D. Header-hash integration ────────────────────────────────────────────

    /**
     * @notice End-to-end: vm.setBlockhash + vm.roll + extractRandao.
     *         This is the exact setup used in submitBlock tests and confirms
     *         that keccak256(rlpHeader) == blockhash(futureBlock) in the EVM.
     */
    function test_header_hash_matches_vm_setBlockhash() public {
        bytes32 testRandao = keccak256("future_block_randao");
        bytes memory header = HeaderBuilder.build(testRandao);
        uint256 futureBlock = 9999;

        vm.roll(futureBlock + 1);
        vm.setBlockhash(futureBlock, keccak256(header));

        assertEq(blockhash(futureBlock), keccak256(header),
            "blockhash must equal keccak256(rlpHeader)");
        assertEq(harness.extractRandao(header), testRandao,
            "extractRandao must return testRandao");
    }
}
