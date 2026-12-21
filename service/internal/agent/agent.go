package agent

import (
	"context"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/pkg/types"
)

// Config holds agent-specific runtime configuration.
type Config struct {
	ReportStrategy string // "random" | "fixed"
	ReportData     string // fixed report content (if strategy == "fixed")
	AutoChallenge  bool
}

// Agent is the main agent service loop. It is entirely stateless — no DB.
// All state is read from the chain via view calls. The indexer (explorer service)
// is the sole writer to the shared DB.
type Agent struct {
	chain        *chain.Client
	address      common.Address
	cfg          Config
	entrant      *Entrant
	challenger   *Challenger
	sweepOnce    sync.Once // runs the past-deposit sweep exactly once at startup
}

func New(client *chain.Client, address common.Address, cfg Config) *Agent {
	a := &Agent{chain: client, address: address, cfg: cfg}
	a.entrant = &Entrant{chain: client, address: address, cfg: cfg}
	a.challenger = &Challenger{chain: client, address: address}
	return a
}

// tickTimeout is the per-tick deadline for all RPC calls in one iteration.
// A slow/hanging RPC endpoint would otherwise block the loop indefinitely.
const tickTimeout = 30 * time.Second

// Run is the main event loop. Polls chain state every 12 seconds.
func (a *Agent) Run(ctx context.Context) error {
	zap.L().Info("agent service started", zap.String("address", a.address.Hex()))
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		tickCtx, cancel := context.WithTimeout(ctx, tickTimeout)
		a.tick(tickCtx)
		cancel()

		time.Sleep(12 * time.Second)
	}
}

func (a *Agent) tick(ctx context.Context) {
	epochId, err := a.chain.CurrentEpochId(ctx)
	if err != nil {
		zap.L().Error("get epochId", zap.Error(err))
		return
	}
	// log epoch to monitor progress — the agent may be restarted mid-epoch, so this is not strictly increasing.
	zap.L().Info("current epoch", zap.Uint64("epochId", epochId))

	// U4 fix: currentEpochId() returns 0 before startBlock — uint64 underflow guard.
	if epochId == 0 {
		zap.L().Debug("game not started yet — waiting")
		return
	}

	phase, err := a.chain.CurrentPhase(ctx, epochId)
	if err != nil {
		return
	}
	zap.L().Info("current phase", zap.Uint64("epochId", epochId), zap.String("phase", types.Phase(phase).String()))

	switch types.Phase(phase) {
	case types.PhaseCommit:
		entered, err := a.hasEntered(ctx, epochId)
		if err == nil && !entered && !a.entrant.IsPending(epochId) {
			if err := a.entrant.Enter(ctx, epochId); err != nil {
				zap.L().Error("enter failed",
					zap.Uint64("epochId", epochId), zap.Error(err))
			}
		}
		zap.L().Info("enter check",
			zap.Uint64("epochId", epochId), zap.Bool("entered", entered), zap.Bool("pending", a.entrant.IsPending(epochId)))

	case types.PhaseChallenge:
		if a.cfg.AutoChallenge {
			if err := a.challenger.MaybeChallenge(ctx, epochId); err != nil {
				zap.L().Error("challenge failed",
					zap.Uint64("epochId", epochId), zap.Error(err))
			}
			zap.L().Info("challenge check", zap.Uint64("epochId", epochId))
		}

	case types.PhaseClosed:
		if err := a.withdrawIfEligible(ctx, epochId); err != nil {
			zap.L().Info("withdraw attempt",
				zap.Uint64("epochId", epochId), zap.Error(err))
		}
	}

	currentBlock, _ := a.chain.BlockNumber(ctx)

	// On first tick: sweep all past epochs to reclaim any unclaimed deposits.
	a.sweepOnce.Do(func() {
		a.sweepPastDeposits(ctx, epochId, currentBlock)
	})

	// Every tick: check current and previous epoch for ongoing reclaim eligibility.
	candidates := []uint64{epochId}
	if epochId > 1 {
		candidates = append(candidates, epochId-1)
	}
	for _, checkId := range candidates {
		if err := a.reclaimIfEligible(ctx, checkId, currentBlock); err != nil {
			zap.L().Error("reclaim failed",
				zap.Uint64("epochId", checkId), zap.Error(err))
		}
	}
}

// sweepPastDeposits iterates epochs 1 … currentEpochId-1 and reclaims deposits
// and pending rewards for all past epochs. Runs once at startup.
func (a *Agent) sweepPastDeposits(ctx context.Context, currentEpochId uint64, currentBlock uint64) {
	if currentEpochId <= 1 {
		return
	}
	zap.L().Info("sweeping past epochs for unclaimed deposits and rewards",
		zap.Uint64("from", 1), zap.Uint64("to", currentEpochId-1))
	depositsReclaimed := uint64(0)
	rewardsWithdrawn := uint64(0)
	for id := uint64(1); id < currentEpochId; id++ {
		// Try reclaim deposit (epochs where validator never submitted).
		if err := a.reclaimIfEligible(ctx, id, currentBlock); err != nil {
			zap.L().Error("sweep reclaim failed", zap.Uint64("epochId", id), zap.Error(err))
		} else {
			depositsReclaimed++
		}

		// Try withdraw pending reward (epochs where validator submitted and agent ranked).
		if err := a.withdrawRewardIfPending(ctx, id); err != nil {
			zap.L().Error("sweep withdraw failed", zap.Uint64("epochId", id), zap.Error(err))
		} else {
			rewardsWithdrawn++
		}
	}
	zap.L().Info("sweep complete",
		zap.Uint64("epochsChecked", currentEpochId-1),
		zap.Uint64("depositsReclaimed", depositsReclaimed),
		zap.Uint64("rewardsWithdrawn", rewardsWithdrawn))
}

// withdrawRewardIfPending checks on-chain whether the agent has a non-zero
// pending reward for this epoch and the challenge window is closed, then withdraws.
func (a *Agent) withdrawRewardIfPending(ctx context.Context, epochId uint64) error {
	reward, err := a.chain.GetPendingReward(ctx, epochId, a.address)
	if err != nil || reward.Sign() == 0 {
		return nil // no reward or RPC error — skip silently
	}
	zap.L().Info("withdrawing pending reward",
		zap.Uint64("epochId", epochId), zap.String("amount", reward.String()))
	return a.chain.WithdrawReward(ctx, epochId)
}

// hasEntered checks the chain whether the agent has committed a report hash.
// Returns (false, err) on RPC error — caller should skip the action rather
// than risk a double-enter revert.
func (a *Agent) hasEntered(ctx context.Context, epochId uint64) (bool, error) {
	reportHash, err := a.chain.GetCommits(ctx, epochId, a.address)
	if err != nil {
		return false, err
	}
	return reportHash != ([32]byte{}), nil
}

// withdrawIfEligible attempts to withdraw the reward for the given epoch.
// The contract reverts if the caller is not rank1 — logged at debug level
// since this is an expected no-op for most epochs.
func (a *Agent) withdrawIfEligible(ctx context.Context, epochId uint64) error {
	entered, err := a.hasEntered(ctx, epochId)
	if err != nil || !entered {
		return nil
	}
	return a.chain.WithdrawReward(ctx, epochId)
}

// reclaimIfEligible checks on-chain whether the submit window for epochId has
// expired and the validator never submitted, then calls reclaimDeposit.
// currentBlock is passed in to avoid a redundant RPC call per candidate.
func (a *Agent) reclaimIfEligible(ctx context.Context, epochId uint64, currentBlock uint64) error {
	futureBlock, err := a.chain.EpochFutureBlock(ctx, epochId)
	if err != nil {
		return nil
	}
	submitWindow, err := a.chain.SubmitWindow(ctx)
	if err != nil {
		submitWindow = 256 // fallback matches SUBMIT_WINDOW constant
	}
	if currentBlock <= futureBlock+submitWindow {
		return nil // window not expired yet
	}
	sk, err := a.chain.GetEpochSk(ctx, epochId)
	if err != nil || sk != ([32]byte{}) {
		return nil // already settled by validator
	}
	entered, err := a.hasEntered(ctx, epochId)
	if err != nil || !entered {
		return nil
	}
	zap.L().Info("reclaiming deposit — validator missed submit window",
		zap.Uint64("epochId", epochId))
	return a.chain.ReclaimDeposit(ctx, epochId)
}
