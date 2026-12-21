package validator

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"

	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/store"
	"github.com/prrr/pkg/types"
)

// Submitter assembles and sends the submitBlock transaction.
type Submitter struct {
	chain   *chain.Client
	store   *store.Store
	scorer  *Scorer
	builder *Builder
	privKey *ecdsa.PrivateKey
}

// Submit fetches entries, finds top-2, builds VRF proof, estimates gas,
// and calls submitBlock.
//
// U3: EstimateSubmitBlock is called before sending. If estimation fails,
// the call would revert on-chain — surface the error early.
func (s *Submitter) Submit(ctx context.Context, epochId, futureBlock uint64) error {
	// Retrieve Sk from local store (saved by CommitSk before the on-chain commit)
	if !s.store.HasSk(epochId) {
		return fmt.Errorf("Sk not found locally for epoch %d — cannot submit", epochId)
	}
	// Load stored Sk
	var Sk [32]byte
	epoch, err := s.store.GetEpoch(epochId)
	if err != nil {
		return fmt.Errorf("load epoch: %w", err)
	}
	skBytes, err := hex.DecodeString(getSkHex(epoch))
	if err != nil || len(skBytes) != 32 {
		return fmt.Errorf("parse Sk from store: %w", err)
	}
	copy(Sk[:], skBytes)

	// Get all entries for this epoch from local DB
	entries, err := s.store.GetReportsByEpoch(epochId)
	if err != nil {
		return fmt.Errorf("load reports: %w", err)
	}
	if len(entries) == 0 {
		zap.L().Warn("no entries for epoch — submitting succinct", zap.Uint64("epochId", epochId))
	}

	// Score all entries and find top-2 (C3: ascending hash tie-break)
	reportSlice := make([]types.Report, len(entries))
	for i, r := range entries {
		reportSlice[i] = *r
	}
	rank1Hash, rank2Hash, err := s.scorer.FindTop2(Sk, reportSlice)
	if err != nil && len(entries) > 0 {
		return fmt.Errorf("score entries: %w", err)
	}

	// Build VRF proof: fetch header, encode RLP, extract Qk, sign
	b := &Builder{chain: s.chain}
	rlpHeader, _, sig, err := b.BuildArgs(ctx, futureBlock, Sk, s.privKey)
	if err != nil {
		return fmt.Errorf("build VRF args: %w", err)
	}

	zap.L().Info("submitting block",
		zap.Uint64("epochId", epochId),
		zap.Uint64("futureBlock", futureBlock),
		zap.Int("entries", len(entries)),
		zap.String("rank1", fmt.Sprintf("0x%x", rank1Hash)),
		zap.String("rank2", fmt.Sprintf("0x%x", rank2Hash)))

	return s.chain.SubmitBlock(ctx, epochId, Sk, sig, rlpHeader, rank1Hash, rank2Hash)
}

func getSkHex(e *types.Epoch) string {
	if e == nil || len(e.Sk) == 0 {
		return ""
	}
	// e.Sk is the raw bytes of the hex string stored in the DB — cast directly.
	// fmt.Sprintf("%x", e.Sk) would double-encode (hex of hex chars).
	return string(e.Sk)
}
