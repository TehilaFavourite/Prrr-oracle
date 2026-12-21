package validator

import (
	"context"
	"crypto/ecdsa"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/store"
	"github.com/prrr/pkg/types"
)

// Validator is the main validator service loop.
type Validator struct {
	chain     *chain.Client
	store     *store.Store
	address   common.Address
	commitsk  *CommitSk
	scorer    *Scorer
	submitter *Submitter
}

func New(client *chain.Client, st *store.Store, address common.Address, privKey *ecdsa.PrivateKey) *Validator {
	v := &Validator{
		chain:   client,
		store:   st,
		address: address,
	}
	v.commitsk = &CommitSk{chain: client, store: st}
	v.scorer = &Scorer{}
	v.submitter = &Submitter{chain: client, store: st, scorer: v.scorer, privKey: privKey}
	return v
}

// readTimeout caps read-only RPC calls — prevents hanging on a slow endpoint.
// txTimeout is longer to accommodate SendWithRetry's internal backoff (~30s).
const (
	readTimeout = 20 * time.Second
	txTimeout   = 120 * time.Second
)

// Run is the main validator event loop. Polls chain state every 12 seconds.
func (v *Validator) Run(ctx context.Context) error {
	zap.L().Info("validator service started", zap.String("address", v.address.Hex()))
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		v.tick(ctx)

		time.Sleep(12 * time.Second)
	}
}

func (v *Validator) tick(ctx context.Context) {
	// Short deadline for all read-only RPC calls — unblocks fast if endpoint hangs.
	rCtx, rCancel := context.WithTimeout(ctx, readTimeout)
	defer rCancel()

	epochId, err := v.chain.CurrentEpochId(rCtx)
	if err != nil {
		zap.L().Error("get epochId", zap.Error(err))
		return
	}

	// U4 fix: currentEpochId() returns 0 before startBlock.
	// EpochFutureBlock(0) computes startBlock + (0-1)*epochLength — uint64
	// underflow produces an astronomically large block number, causing the
	// submitBlock window check to never trigger.
	if epochId == 0 {
		zap.L().Debug("game not started yet — waiting")
		return
	}

	currentBlock, err := v.chain.BlockNumber(rCtx)
	if err != nil {
		return
	}

	futureBlock, err := v.chain.EpochFutureBlock(rCtx, epochId)
	if err != nil {
		return
	}

	minCommitLead, err := v.chain.MinCommitLead(rCtx)
	if err != nil {
		minCommitLead = 32 // fallback matches MIN_COMMIT_LEAD constant
	}

	submitWindow, err := v.chain.SubmitWindow(rCtx)
	if err != nil {
		submitWindow = 256 // fallback matches SUBMIT_WINDOW constant
	}

	committed := v.hasCommitted(rCtx, epochId)
	submitted := v.hasSubmitted(rCtx, epochId)
	phase, _ := v.chain.CurrentPhase(rCtx, epochId)
	inSubmitWindow := currentBlock > futureBlock && currentBlock <= futureBlock+submitWindow

	zap.L().Info("epoch state",
		zap.Uint64("epochId", epochId),
		zap.Uint64("currentBlock", currentBlock),
		zap.Uint64("futureBlock", futureBlock),
		zap.String("phase", types.Phase(phase).String()),
		zap.Bool("committed", committed),
		zap.Bool("submitted", submitted),
		zap.Bool("inSubmitWindow", inSubmitWindow))

	// CommitSk: must happen before futureBlock - MIN_COMMIT_LEAD.
	// The contract rejects commits within MIN_COMMIT_LEAD blocks of futureBlock.
	commitDeadline := futureBlock - minCommitLead
	if !committed && currentBlock < commitDeadline {
		// Tx gets its own longer deadline — SendWithRetry can sleep ~30s between attempts.
		txCtx, txCancel := context.WithTimeout(ctx, txTimeout)
		err := v.commitsk.CommitSk(txCtx, epochId)
		txCancel()
		if err != nil {
			zap.L().Error("commitSk failed",
				zap.Uint64("epochId", epochId),
				zap.Uint64("commitDeadline", commitDeadline),
				zap.Error(err))
		}
	}

	// SubmitBlock for current epoch.
	if !submitted && inSubmitWindow {
		txCtx, txCancel := context.WithTimeout(ctx, txTimeout)
		err := v.submitter.Submit(txCtx, epochId, futureBlock)
		txCancel()
		if err != nil {
			zap.L().Error("submitBlock failed",
				zap.Uint64("epochId", epochId), zap.Error(err))
		}
	}

	// SubmitBlock for previous epoch.
	//
	// futureBlock(N) = epochStart(N) + epochLength + RANDAO_LOOKAHEAD
	// This extends past the epoch boundary, so the submit window for epoch N
	// falls inside epoch N+1's block range. When currentEpochId() returns N+1,
	// the validator must still check and submit for epoch N if its window is open.
	if epochId > 1 {
		prevId := epochId - 1
		prevFutureBlock, err := v.chain.EpochFutureBlock(rCtx, prevId)
		if err == nil {
			prevInWindow := currentBlock > prevFutureBlock && currentBlock <= prevFutureBlock+submitWindow
			if prevInWindow && v.hasCommitted(rCtx, prevId) && !v.hasSubmitted(rCtx, prevId) {
				zap.L().Info("submitting for previous epoch (window spans epoch boundary)",
					zap.Uint64("epochId", prevId))
				txCtx, txCancel := context.WithTimeout(ctx, txTimeout)
				err := v.submitter.Submit(txCtx, prevId, prevFutureBlock)
				txCancel()
				if err != nil {
					zap.L().Error("submitBlock (prev epoch) failed",
						zap.Uint64("epochId", prevId), zap.Error(err))
				}
			}
		}
	}
}

// hasCommitted checks whether skCommitments[epochId] is non-zero on-chain.
//
// The chain is the source of truth. Checking the local DB first was wrong:
// SaveSk is called BEFORE the on-chain tx (C2 fix), so if the tx fails or
// is dropped, HasSk returns true even though no commitment exists on-chain —
// the loop would then never retry, silently skipping the epoch.
//
// The unrecoverable case — Sk committed on-chain but Sk missing from local
// store — is still logged loudly. submitBlock cannot proceed without Sk.
func (v *Validator) hasCommitted(ctx context.Context, epochId uint64) bool {
	commitment, err := v.chain.GetSkCommitment(ctx, epochId)
	if err != nil {
		// RPC error: assume not committed so we attempt and let the tx handle it.
		return false
	}
	if commitment == ([32]byte{}) {
		return false
	}
	// Commitment exists on-chain. Warn if local Sk is missing — submit will fail.
	if !v.store.HasSk(epochId) {
		zap.L().Error("CRITICAL: Sk committed on-chain but missing from local store — epoch cannot be submitted",
			zap.Uint64("epochId", epochId),
			zap.String("commitment", common.Bytes2Hex(commitment[:])))
	}
	return true
}

// hasSubmitted checks chain state for revealed Sk.
// A non-zero epochSk[epochId] means submitBlock was already called successfully.
// Falls back to local DB on RPC error.
func (v *Validator) hasSubmitted(ctx context.Context, epochId uint64) bool {
	sk, err := v.chain.GetEpochSk(ctx, epochId)
	if err != nil {
		return v.store.HasSubmitted(epochId) // fallback
	}
	return sk != ([32]byte{})
}
