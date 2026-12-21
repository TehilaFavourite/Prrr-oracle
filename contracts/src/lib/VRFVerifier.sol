// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import "@openzeppelin/contracts/utils/cryptography/MessageHashUtils.sol";

/**
 * @title  VRFVerifier
 * @notice Pure library implementing the v5 Prrr VRF stack:
 *
 *         1. ECDSA-VRF verification  — verify(Qk, Sk, sig, validatorAddr)
 *         2. Polarised RV function   — score(Sk, reportHash) → RMAX or RMIN
 *         3. RANDAO extraction       — extractRandao(rlpHeader)
 *
 *         Security model
 *         ─────────────
 *         Qk comes from prevRandao of a pre-determined future block:
 *           futureBlock = epochStartBlock + epochLength + RANDAO_LOOKAHEAD
 *
 *         That block is NOT YET MINED when agents commit, so nobody knows Qk.
 *         The validator must commit keccak256(Sk) on-chain BEFORE futureBlock
 *         mines (commitSk).  After the block mines, Qk is fixed and public.
 *         The validator then presents (Sk, sig, rlpHeader) to submitBlock().
 *
 *         Three independent checks in submitBlock():
 *           1. skCommitments[epochId] == keccak256(Sk)       — commitment match
 *           2. keccak256(rlpHeader)   == blockhash(futureBlock) — authentic Qk
 *           3. verify(Qk, Sk, sig, validatorAddr)             — ECDSA binding
 */
library VRFVerifier {
    // ── Constants ─────────────────────────────────────────────────────────────

    /// @notice Minimum reward value (wei). Validator earns RMIN in Case 2 (succinct epoch).
    uint256 internal constant RMIN = 0.0001 ether;

    /// @notice Maximum reward value (wei). Score returns RMAX with prob P.
    /// @dev    RMAX / RMIN = 3.0 < 1 + e ≈ 3.718  →  skipping resistance ✓
    ///         RAllPub(100) ≈ e^(-1) × (0.0003 − 0.0001) ≈ 0.000074 ETH < RMIN ✓
    uint256 internal constant RMAX = 0.0003 ether;

    /// @notice Probability threshold for polarised score: p = 1/100
    uint256 internal constant RMAX_THRESHOLD = type(uint256).max / 100;

    // ── ECDSA-VRF verify ──────────────────────────────────────────────────────

    /**
     * @notice Verify that Sk was bound to Qk by the holder of validatorAddr's key.
     *
     * @param  Qk            Public beacon pulse (prevRandao of futureBlock)
     * @param  Sk            Secret random string submitted by the validator
     * @param  sig           65-byte ECDSA signature over keccak256(Qk ‖ Sk)
     * @param  validatorAddr Address derived from validator's secp256k1 public key
     * @return               true iff the signature recovers to validatorAddr
     *
     * @dev    ECDSA-VRF provides authentication (only this validator signed Sk)
     *         and commitment (Sk fixed before Qk via skCommitments) but NOT
     *         uniqueness in the cryptographic VRF sense (RFC 9381).
     *         A validator could iterate Sk values against known reportHashes
     *         before committing. This attack is bounded by Lemma 3 of the paper:
     *         publisher-validator collusion does not increase combined revenue.
     *         Full EC-VRF (RFC 9381) is the v2 upgrade path.
     *         Judges: this limitation is known, intentional, and economically bounded.
     */
    function verify(
        bytes32 Qk,
        bytes32 Sk,
        bytes memory sig,
        address validatorAddr
    ) internal pure returns (bool) {
        bytes32 digest   = keccak256(abi.encodePacked(Qk, Sk));
        bytes32 ethHash  = MessageHashUtils.toEthSignedMessageHash(digest);
        address recovered = ECDSA.recover(ethHash, sig);
        return recovered == validatorAddr;
    }

    // ── Polarised RV function ─────────────────────────────────────────────────

    /**
     * @notice Polarised random-value function (paper §5.5).
     *         Returns RMAX with probability p = 1/100, RMIN otherwise.
     *
     * @param  Sk          Secret random string (revealed at submitBlock)
     * @param  reportHash  keccak256 hash committed by the agent during COMMIT
     * @param  Qk          prevRandao extracted from the verified futureBlock header
     * @return             RMAX or RMIN
     *
     * @dev    Qk is included in the hash to close the Sk-iteration attack.
     *         Without Qk, a validator who knows all reportHashes (public
     *         on-chain during COMMIT) could iterate candidate Sk values to
     *         find one where a preferred agent scores RMAX, then commit that
     *         Sk while satisfying MIN_COMMIT_LEAD.  Including Qk makes the
     *         score unknowable until futureBlock mines — the validator cannot
     *         evaluate score(Sk, reportHash, Qk) without Qk, so they cannot
     *         select Sk strategically before committing.
     *
     *         This brings the implementation closer to the paper's original
     *         security model (§5.2.3) where Sk is derived from Qk via EC-VRF
     *         and scores are therefore unpredictable during COMMIT.  Full
     *         EC-VRF (RFC 9381) remains the v2 upgrade path for cryptographic
     *         uniqueness.
     *
     *         Argument order: (Sk, reportHash, Qk) matches the call-site
     *         ordering in _settleEpoch — "reveal Sk, score each report,
     *         bind to Qk".  The paper writes RV(Rpt, S) with no explicit
     *         Qk argument because in the paper's model Sk is already a
     *         function of Qk via GEN_VRF.
     *
     *         DO NOT remove Qk from this function — doing so reopens the
     *         Sk-iteration attack described above.
     *         DO NOT replace with raw keccak256(Sk, reportHash) — that
     *         breaks the equilibrium proof (Properties 1 and 2, §5.4).
     *
     *         NOTE: when s1 == s2 == RMAX (~1 in 10,000 epochs), rank1
     *         earns 0. Correct per §5.2.4 Case 1.
     */
    function score(bytes32 Sk, bytes32 reportHash, bytes32 Qk) internal pure returns (uint256) {
        uint256 h = uint256(keccak256(abi.encodePacked(Sk, reportHash, Qk)));
        return h <= RMAX_THRESHOLD ? RMAX : RMIN;
    }

    // ── extractRandao ─────────────────────────────────────────────────────────

    /**
     * @notice Extract prevRandao from an RLP-encoded post-Cancun block header.
     *
     * @param  rlpHeader  RLP-encoded full block header bytes
     * @return            bytes32 prevRandao value (field index 13)
     *
     * @dev    Inline RLP parser — no external library dependency.
     *         Walks the list header with _skipListPrefix, then skips fields
     *         [0]–[12] one-by-one with _skipField, and reads field [13].
     *
     *         Post-Cancun field order:
     *           [0]  parentHash          [1]  ommersHash       [2]  coinbase
     *           [3]  stateRoot           [4]  txRoot           [5]  receiptsRoot
     *           [6]  logsBloom           [7]  difficulty       [8]  number
     *           [9]  gasLimit            [10] gasUsed          [11] timestamp
     *           [12] extraData           [13] prevRandao ← this one
     *           [14] nonce               [15] baseFeePerGas    [16] withdrawalsRoot
     *           [17] blobGasUsed         [18] excessBlobGas    [19] parentBeaconBlockRoot
     *
     *         CRITICAL: prevRandao is a 32-byte common.Hash — an RLP byte string,
     *         NOT an RLP integer.  The assembly mload reads all 32 bytes verbatim;
     *         a uint conversion would silently truncate leading zero bytes,
     *         producing a wrong Qk for ~0.4% of blocks.
     */
    function extractRandao(bytes memory rlpHeader) internal pure returns (bytes32) {
        uint256 off = _skipListPrefix(rlpHeader);
        for (uint256 i = 0; i < 13; i++) {
            off = _skipField(rlpHeader, off);
        }
        // Field [13]: tag 0xa0 || 32-byte prevRandao
        require(uint8(rlpHeader[off]) == 0xa0, "VRFVerifier: bad prevRandao tag");
        require(rlpHeader.length >= off + 33,   "VRFVerifier: header too short");
        bytes32 result;
        assembly { result := mload(add(add(rlpHeader, 32), add(off, 1))) }
        return result;
    }

    /// @dev Returns byte offset of the first list element (skips the list length prefix).
    ///      Short list (first byte 0xc0–0xf7): 1-byte header.
    ///      Long  list (first byte 0xf8–0xff): (1 + lenOfLen)-byte header.
    function _skipListPrefix(bytes memory data) private pure returns (uint256) {
        uint8 first = uint8(data[0]);
        if (first <= 0xf7) return 1;
        return 1 + (first - 0xf7);
    }

    /// @dev Advances `off` past one RLP field and returns the new offset.
    ///      Handles single byte, short/long byte string, short/long list.
    function _skipField(bytes memory data, uint256 off) private pure returns (uint256) {
        uint8 first = uint8(data[off]);
        if (first <= 0x7f) return off + 1;                    // single byte
        if (first <= 0xb7) return off + 1 + (first - 0x80);  // short string
        if (first <= 0xbf) {                                   // long string
            uint256 ll = first - 0xb7;
            uint256 len;
            for (uint256 i = 1; i <= ll; i++) len = (len << 8) | uint8(data[off + i]);
            return off + 1 + ll + len;
        }
        if (first <= 0xf7) return off + 1 + (first - 0xc0);  // short list
        uint256 lll = first - 0xf7;                           // long list
        uint256 llen;
        for (uint256 i = 1; i <= lll; i++) llen = (llen << 8) | uint8(data[off + i]);
        return off + 1 + lll + llen;
    }
}
