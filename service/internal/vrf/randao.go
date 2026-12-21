package vrf

import (
	"fmt"

	gotypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

// ExtractRandao returns prevRandao from a post-Merge go-ethereum block header.
//
// In go-ethereum, the post-Merge prevRandao field is mapped to
// types.Header.MixDigest. Do NOT parse field index 13 manually from RLP bytes —
// use MixDigest directly to avoid any field-ordering assumptions.
//
// The RLP encoding produced by EncodeHeaderRLP correctly places MixDigest at
// index 13, matching what VRFVerifier.extractRandao reads in the Solidity
// contract.
func ExtractRandao(header *gotypes.Header) [32]byte {
	return header.MixDigest
}

// EncodeHeaderRLP RLP-encodes a block header for use in Prrr.submitBlock.
//
// The contract verifies: keccak256(rlpHeader) == blockhash(futureBlock).
// go-ethereum's rlp.EncodeToBytes uses the same canonical field ordering as
// the EVM's block hash computation, so this round-trips correctly on all
// post-Cancun blocks (20 fields including blobGasUsed, excessBlobGas,
// parentBeaconBlockRoot).
func EncodeHeaderRLP(header *gotypes.Header) ([]byte, error) {
	encoded, err := rlp.EncodeToBytes(header)
	if err != nil {
		return nil, fmt.Errorf("rlp encode header: %w", err)
	}
	return encoded, nil
}
