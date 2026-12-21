// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/**
 * @title  HeaderBuilder
 * @notice Builds a minimal RLP-encoded post-Cancun Ethereum block header
 *         for use in Foundry tests with vm.setBlockhash.
 *
 *         This is NOT a mock.  It produces a validly RLP-encoded header that
 *         VRFVerifier.extractRandao() can parse.  Combined with vm.setBlockhash,
 *         it makes keccak256(output) == blockhash(futureBlock) in tests.
 *
 *         Usage:
 *             bytes32 testRandao = keccak256("test_randao");
 *             bytes memory header = HeaderBuilder.build(testRandao);
 *             vm.setBlockhash(futureBlock, keccak256(header));
 *             vm.roll(futureBlock + 1);
 *             // Now: keccak256(header) == blockhash(futureBlock) ✓
 *             // And: extractRandao(header) == testRandao ✓
 *
 *         Field layout (post-Cancun, 20 fields):
 *           [0]  parentHash           bytes32
 *           [1]  ommersHash           bytes32
 *           [2]  coinbase             address (20 bytes)
 *           [3]  stateRoot            bytes32
 *           [4]  txRoot               bytes32
 *           [5]  receiptsRoot         bytes32
 *           [6]  logsBloom            bytes256
 *           [7]  difficulty           uint (0 post-merge)
 *           [8]  number               uint
 *           [9]  gasLimit             uint
 *           [10] gasUsed              uint
 *           [11] timestamp            uint
 *           [12] extraData            bytes
 *           [13] prevRandao  ←        bytes32
 *           [14] nonce                bytes8 (always 8 bytes)
 *           [15] baseFeePerGas        uint
 *           [16] withdrawalsRoot      bytes32
 *           [17] blobGasUsed          uint
 *           [18] excessBlobGas        uint
 *           [19] parentBeaconRoot     bytes32
 */
library HeaderBuilder {

    /// @notice Build a Cancun block header with controlled prevRandao.
    ///         All other fields are zero / empty.
    function build(bytes32 prevRandao) internal pure returns (bytes memory) {
        bytes memory items = abi.encodePacked(
            _b32(bytes32(0)),    // [0]  parentHash
            _b32(bytes32(0)),    // [1]  ommersHash
            _addr(address(0)),   // [2]  coinbase
            _b32(bytes32(0)),    // [3]  stateRoot
            _b32(bytes32(0)),    // [4]  txRoot
            _b32(bytes32(0)),    // [5]  receiptsRoot
            _bloom(),            // [6]  logsBloom (256 zero bytes)
            _uint(0),            // [7]  difficulty
            _uint(0),            // [8]  number
            _uint(0),            // [9]  gasLimit
            _uint(0),            // [10] gasUsed
            _uint(0),            // [11] timestamp
            _empty(),            // [12] extraData
            _b32(prevRandao),    // [13] prevRandao ← the value we want
            _nonce(),            // [14] nonce (8 zero bytes)
            _uint(0),            // [15] baseFeePerGas
            _b32(bytes32(0)),    // [16] withdrawalsRoot
            _uint(0),            // [17] blobGasUsed
            _uint(0),            // [18] excessBlobGas
            _b32(bytes32(0))     // [19] parentBeaconRoot
        );
        return _list(items);
    }

    // ── RLP primitives ────────────────────────────────────────────────────────

    /// @dev RLP-encode a 32-byte hash as a fixed-length byte string.
    ///      Encoding: [0xa0, b1..b32]  (0xa0 = 0x80 + 32)
    function _b32(bytes32 v) private pure returns (bytes memory) {
        return abi.encodePacked(uint8(0xa0), v);
    }

    /// @dev RLP-encode a 20-byte address.
    ///      Encoding: [0x94, b1..b20]  (0x94 = 0x80 + 20)
    function _addr(address v) private pure returns (bytes memory) {
        return abi.encodePacked(uint8(0x94), v);
    }

    /// @dev RLP-encode a 256-byte logsBloom (all zeros).
    ///      Long byte string: length 256 > 55.
    ///      Encoding: [0xb9, 0x01, 0x00, 256×0x00]
    ///      0xb9 = 0xb7 + 2  (length 256 needs 2 bytes big-endian: 0x01, 0x00)
    function _bloom() private pure returns (bytes memory) {
        return abi.encodePacked(uint8(0xb9), uint8(0x01), uint8(0x00), new bytes(256));
    }

    /// @dev RLP-encode a uint.  0 → 0x80 (empty string).  Non-zero → minimal big-endian.
    function _uint(uint256 v) private pure returns (bytes memory) {
        if (v == 0) return abi.encodePacked(uint8(0x80));
        bytes memory be = _bigEndian(v);
        return abi.encodePacked(uint8(0x80 + be.length), be);
    }

    /// @dev RLP-encode an empty byte string.
    function _empty() private pure returns (bytes memory) {
        return abi.encodePacked(uint8(0x80));
    }

    /// @dev RLP-encode an 8-byte zero nonce (fixed size per Ethereum header spec).
    ///      Encoding: [0x88, 0x00×8]  (0x88 = 0x80 + 8)
    function _nonce() private pure returns (bytes memory) {
        return abi.encodePacked(uint8(0x88), uint64(0));
    }

    /// @dev RLP-encode a list of already-encoded items.
    function _list(bytes memory items) private pure returns (bytes memory) {
        uint256 len = items.length;
        if (len <= 55) {
            return abi.encodePacked(uint8(0xc0 + len), items);
        }
        bytes memory lenBytes = _bigEndian(len);
        return abi.encodePacked(uint8(0xf7 + lenBytes.length), lenBytes, items);
    }

    /// @dev Minimal big-endian encoding of a non-zero uint256.
    function _bigEndian(uint256 v) private pure returns (bytes memory) {
        uint256 byteLen;
        uint256 temp = v;
        while (temp > 0) { byteLen++; temp >>= 8; }
        bytes memory b = new bytes(byteLen);
        for (uint256 i = byteLen; i > 0; i--) {
            b[i - 1] = bytes1(uint8(v & 0xff));
            v >>= 8;
        }
        return b;
    }
}
