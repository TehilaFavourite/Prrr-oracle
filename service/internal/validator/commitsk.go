package validator

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/store"
)

// CommitSk generates a random Sk and commits its hash on-chain.
type CommitSk struct {
	chain *chain.Client
	store *store.Store
}

// CommitSk generates a random Sk, persists it to the local store, then
// submits keccak256(Sk) on-chain.
//
// C2 fix: SaveSk is called BEFORE the on-chain transaction.
//
// Ordering rationale:
//   - If the process crashes AFTER SaveSk but BEFORE the tx mines:
//     On restart, hasCommitted() queries the chain and finds no commitment —
//     the validator will re-generate Sk and recommit cleanly.
//   - If the process crashes AFTER the tx mines but BEFORE any further DB write:
//     On restart, hasCommitted() queries the chain, finds the commitment,
//     and returns true — no double-commit attempt.
//   - If SaveSk is called AFTER the tx (original bug): a crash between tx mine
//     and SaveSk leaves Sk committed on-chain but absent from the DB. The epoch
//     cannot be submitted and is permanently lost.
func (c *CommitSk) CommitSk(ctx context.Context, epochId uint64) error {
	Sk := make([]byte, 32)
	if _, err := rand.Read(Sk); err != nil {
		return fmt.Errorf("generate Sk: %w", err)
	}
	var SkArr [32]byte
	copy(SkArr[:], Sk)

	// C2: persist BEFORE the network call
	if err := c.store.SaveSk(epochId, SkArr); err != nil {
		return fmt.Errorf("persist Sk before committing: %w", err)
	}

	commitment := crypto.Keccak256Hash(Sk)
	zap.L().Info("committing Sk",
		zap.Uint64("epochId", epochId),
		zap.String("commitment", commitment.Hex()))

	return c.chain.CommitSk(ctx, epochId, commitment)
}
