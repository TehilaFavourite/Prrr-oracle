package chain

import (
	"context"
	"fmt"
	"math/big"

	gotypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

// HeaderByNumber fetches the full block header for a given block number.
func (c *Client) HeaderByNumber(ctx context.Context, blockNum uint64) (*gotypes.Header, error) {
	header, err := c.eth.HeaderByNumber(ctx, new(big.Int).SetUint64(blockNum))
	if err != nil {
		return nil, fmt.Errorf("header by number %d: %w", blockNum, err)
	}
	return header, nil
}

// EncodeHeaderRLP RLP-encodes a block header for use in Prrr.submitBlock().
//
// The contract verifies: keccak256(rlpHeader) == blockhash(futureBlock).
// go-ethereum's rlp.EncodeToBytes produces the canonical encoding that matches
// blockhash() on-chain. Requires go-ethereum >= v1.17 to include the
// RequestsHash field (EIP-7685) added in the OP Stack Isthmus upgrade —
// older versions omit it, causing a hash mismatch.
func EncodeHeaderRLP(header *gotypes.Header) ([]byte, error) {
	encoded, err := rlp.EncodeToBytes(header)
	if err != nil {
		return nil, fmt.Errorf("rlp encode header: %w", err)
	}
	return encoded, nil
}
