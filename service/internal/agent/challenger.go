package agent

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/vrf"
	"github.com/prrr/pkg/types"
)

// Challenger checks whether the agent was fraudulently excluded from an epoch
// and submits a challenge if so. It is entirely chain-driven — no DB reads.
type Challenger struct {
	chain   *chain.Client
	address common.Address
	fpTx    *chain.FraudProofTransactor
}

// MaybeChallenge checks on-chain whether this agent qualifies to challenge,
// and calls FraudProof.challenge(epochId, excludedHash) if so.
//
// All data is read from view calls:
//   - GetCommits(epochId, address) → our report hash
//   - GetEpochSk(epochId)          → revealed Sk (only non-zero post-submission)
//
// The contract enforces all challenge conditions on-chain. If we don't qualify
// (e.g. already rank1/rank2, score too low, fraud already proven), the tx
// reverts — no gas wasted on Sepolia.
func (c *Challenger) MaybeChallenge(ctx context.Context, epochId uint64) error {
	// Get our report hash — zero means we didn't enter this epoch.
	myHash, err := c.chain.GetCommits(ctx, epochId, c.address)
	if err != nil || myHash == ([32]byte{}) {
		return nil
	}

	// Sk is only revealed after submitBlock — zero means epoch not settled yet.
	sk, err := c.chain.GetEpochSk(ctx, epochId)
	if err != nil || sk == ([32]byte{}) {
		return nil
	}

	myScore := vrf.Score(sk, myHash)

	// Only challenge if we scored RMAX — RMIN can never beat rank2 in standard case.
	if myScore.Cmp(new(big.Int).Set(types.RMAX)) != 0 {
		return nil
	}

	zap.L().Info("RMAX score detected — submitting fraud challenge",
		zap.Uint64("epochId", epochId),
		zap.String("hash", common.Bytes2Hex(myHash[:])),
		zap.String("score", myScore.String()))

	return c.chain.Challenge(ctx, c.fpTx, epochId, myHash)
}
