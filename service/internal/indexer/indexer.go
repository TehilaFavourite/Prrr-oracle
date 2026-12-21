package indexer

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/store"
	ptypes "github.com/prrr/pkg/types"
)

// randaoLookahead matches the contract constant RANDAO_LOOKAHEAD = 128.
const randaoLookahead = uint64(128)

// REORG_SAFETY_DEPTH: always resume indexing from (last_indexed_block - 5).
//
// A1 fix: Sepolia has regular 1-2 block reorgs. An orphaned AgentEntered event
// in SQLite that is not on the canonical chain causes the validator to include
// a ghost agent hash — submitBlock reverts with InvalidRank1.
const REORG_SAFETY_DEPTH = 5

// Indexer listens for Prrr contract events and writes them to the store.
type Indexer struct {
	client    *chain.Client
	store     *store.Store
	backfill  *Backfiller
	abi       *abi.ABI
	filterer  *chain.PrrrFilterer // Parse* methods handle both indexed and non-indexed params
	gameStart uint64              // cached from chain — used to compute epoch blocks locally
	epochLen  uint64              // cached from chain
}

func New(client *chain.Client, st *store.Store, contractABI *abi.ABI) *Indexer {
	idx := &Indexer{
		client:   client,
		store:    st,
		abi:      contractABI,
		filterer: client.Filterer(),
	}
	idx.backfill = &Backfiller{client: client, store: st, handler: idx.handleLog}
	return idx
}

// computeEpochBlocks derives start_block and future_block from cached game
// parameters — avoids an RPC call per AgentEntered event.
// Returns (0, 0) if game parameters are not yet cached.
func (idx *Indexer) computeEpochBlocks(epochId uint64) (startBlock, futureBlock uint64) {
	if idx.gameStart == 0 || idx.epochLen == 0 {
		return 0, 0
	}
	start := idx.gameStart + (epochId-1)*idx.epochLen
	future := start + idx.epochLen + randaoLookahead
	return start, future
}

// safeResumeBlock returns the block to start backfill from.
// On first run (no indexed blocks), starts from the contract's startBlock so
// we don't scan millions of irrelevant blocks from genesis.
// On restart, rewinds by REORG_SAFETY_DEPTH to catch any reorgs.
func (idx *Indexer) safeResumeBlock(ctx context.Context) uint64 {
	last := idx.store.GetLastIndexedBlock()
	if last == 0 {
		// First run: start from the contract's game startBlock.
		if sb, err := idx.client.StartBlock(ctx); err == nil && sb > 0 {
			zap.L().Info("first run — starting backfill from contract startBlock",
				zap.Uint64("startBlock", sb))
			return sb
		}
		return 0
	}
	if last < REORG_SAFETY_DEPTH {
		return 0
	}
	return last - REORG_SAFETY_DEPTH
}

// Start backfills from the safe resume point, then subscribes to live events.
//
// On startup it compares the configured contract address against the address
// stored from the last run. If they differ (new deployment), all epoch-derived
// data is wiped and the cursor is reset so the backfill starts from the new
// contract's startBlock — no manual DB truncation required.
func (idx *Indexer) Start(ctx context.Context) error {
	currentAddr := idx.client.ContractAddress().Hex()
	storedAddr := idx.store.GetIndexerState("contract_address")
	if storedAddr != "" && storedAddr != currentAddr {
		zap.L().Warn("contract address changed — wiping stale epoch data",
			zap.String("old", storedAddr), zap.String("new", currentAddr))
		if err := idx.store.WipeForNewContract(); err != nil {
			return fmt.Errorf("wipe for new contract: %w", err)
		}
	}
	idx.store.SetIndexerState("contract_address", currentAddr)

	// Cache game parameters once so event handlers can compute epoch blocks
	// without an RPC call per event.
	if sb, err := idx.client.StartBlock(ctx); err == nil {
		idx.gameStart = sb
	}
	if el, err := idx.client.EpochLength(ctx); err == nil {
		idx.epochLen = el
	}
	zap.L().Info("game parameters cached",
		zap.Uint64("gameStart", idx.gameStart),
		zap.Uint64("epochLen", idx.epochLen))

	if err := idx.backfill.Run(ctx, idx.safeResumeBlock(ctx)); err != nil {
		return fmt.Errorf("backfill: %w", err)
	}
	go idx.client.SubscribeWithReconnect(ctx, idx.handleLog)
	go idx.runPhaseSync(ctx)
	zap.L().Info("indexer live")
	return nil
}

// runPhaseSync polls every 60 seconds for epochs whose on-chain phase has
// advanced beyond what the DB shows (COMMIT→IDLE or CHALLENGE→CLOSED).
// These transitions are time-based — no contract event is emitted for them.
func (idx *Indexer) runPhaseSync(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			idx.syncPhases(ctx)
		}
	}
}

func (idx *Indexer) syncPhases(ctx context.Context) {
	// Check CHALLENGE epochs (waiting for 7-day window to expire → CLOSED).
	// Check COMMIT epochs (may have advanced to IDLE if submit window was missed).
	phases := []string{"CHALLENGE", "COMMIT"}
	for _, p := range phases {
		ids, err := idx.store.ListEpochIDsByPhase(p)
		if err != nil || len(ids) == 0 {
			continue
		}
		tCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		for _, epochId := range ids {
			onChainPhase, err := idx.client.CurrentPhase(tCtx, epochId)
			if err != nil {
				continue
			}
			newPhase := ptypes.Phase(onChainPhase).String()
			if newPhase != p {
				if err := idx.store.SetEpochPhase(epochId, newPhase); err != nil {
					zap.L().Error("syncPhases: SetEpochPhase",
						zap.Uint64("epochId", epochId),
						zap.String("phase", newPhase),
						zap.Error(err))
				} else {
					zap.L().Info("epoch phase synced",
						zap.Uint64("epochId", epochId),
						zap.String("from", p),
						zap.String("to", newPhase))
				}
			}
		}
		cancel()
	}
}

// handleLog dispatches a contract event log to the appropriate handler.
//
// IMPORTANT — event name correctness (post-naming-audit):
//
//	"EpochSettled"    was "BlockSubmitted" in the original prompt's N2 note
//	"FraudConfirmed"  was "FraudProvenMarked" in the original prompt's N2 fix
//
// Using the wrong event name produces a topic hash mismatch: the ABI event ID
// will not equal any emitted log topic, so the event is silently ignored.
// Always use the exact event name from the current Prrr.sol.
func (idx *Indexer) handleLog(l *types.Log) {
	if len(l.Topics) == 0 {
		return
	}
	eventID := l.Topics[0]

	for name, event := range idx.abi.Events {
		if event.ID == eventID {
			switch name {
			case "AgentEntered":
				idx.handleAgentEntered(l)
			case "SkCommitted":
				idx.handleSkCommitted(l)
			case "EpochSettled": // post-naming-audit (was BlockSubmitted)
				idx.handleEpochSettled(l)
			case "RewardsLocked":
				idx.handleRewardsLocked(l)
			case "RewardWithdrawn":
				idx.handleRewardWithdrawn(l)
			case "DepositReclaimed":
				idx.handleDepositReclaimed(l)
			case "FraudConfirmed": // post-naming-audit (was FraudProvenMarked)
				idx.handleFraudConfirmed(l)
			case "ValidatorSet":
				idx.handleValidatorSet(l)
			}
			// Store block marker for reorg detection (A1 fix)
			idx.store.SetIndexedBlock(l.BlockNumber, l.BlockHash.Hex())
			return
		}
	}
	// Unknown event topic — ignore silently
}

// ── Event handlers ────────────────────────────────────────────────────────────

func (idx *Indexer) handleAgentEntered(l *types.Log) {
	ev, err := idx.filterer.ParseAgentEntered(*l)
	if err != nil {
		zap.L().Error("parse AgentEntered", zap.Error(err))
		return
	}
	r := &ptypes.Report{
		EpochID:    ev.EpochId,
		Agent:      ev.Agent.Hex(),
		ReportHash: fmt.Sprintf("0x%x", ev.ReportHash),
		Block:      l.BlockNumber,
		Status:     "entered",
	}
	if err := idx.store.InsertReport(r); err != nil {
		zap.L().Error("InsertReport", zap.Error(err))
	}
	if err := idx.store.IncrementEpochReportCount(ev.EpochId); err != nil {
		zap.L().Error("IncrementEpochReportCount", zap.Error(err))
	}
	// Populate start_block / future_block from cached game parameters.
	if startBlock, futureBlock := idx.computeEpochBlocks(ev.EpochId); futureBlock > 0 {
		if err := idx.store.SetEpochBlocks(ev.EpochId, startBlock, futureBlock); err != nil {
			zap.L().Error("SetEpochBlocks", zap.Error(err))
		}
	}
	if err := idx.store.UpsertAgent(ev.Agent.Hex()); err != nil {
		zap.L().Error("UpsertAgent", zap.Error(err))
	}
	zap.L().Debug("AgentEntered indexed",
		zap.Uint64("epochId", ev.EpochId),
		zap.String("agent", ev.Agent.Hex()))
}

func (idx *Indexer) handleSkCommitted(l *types.Log) {
	ev, err := idx.filterer.ParseSkCommitted(*l)
	if err != nil {
		zap.L().Error("parse SkCommitted", zap.Error(err))
		return
	}
	if err := idx.store.SetEpochSkCommitment(ev.EpochId, ev.SkCommitment[:]); err != nil {
		zap.L().Error("SetEpochSkCommitment", zap.Error(err))
	}
}

func (idx *Indexer) handleEpochSettled(l *types.Log) {
	ev, err := idx.filterer.ParseEpochSettled(*l)
	if err != nil {
		zap.L().Error("parse EpochSettled", zap.Error(err))
		return
	}
	algoCase := determineAlgoCase(ev.Rank1Score, ev.Rank2Score, ev.Rank2.Hex())
	if err := idx.store.SetEpochSettled(
		ev.EpochId,
		ev.Rank1.Hex(), ev.Rank2.Hex(),
		ev.Rank1Score, ev.Rank2Score,
		new(big.Int), new(big.Int), // rewards come from RewardsLocked
		algoCase,
		l.BlockNumber,
		nil, nil, // Sk and Qk come from validator store
	); err != nil {
		zap.L().Error("SetEpochSettled", zap.Error(err))
	}
	// Score rank1 and rank2 reports
	idx.store.SetReportScore(ev.EpochId, fmt.Sprintf("0x%x", [32]byte{}), ev.Rank1Score, 1)
	idx.store.SetReportScore(ev.EpochId, fmt.Sprintf("0x%x", [32]byte{}), ev.Rank2Score, 2)
	// Mark RMAX winner
	if ev.Rank1Score.Cmp(rmaxBig()) == 0 {
		idx.store.IncrementAgentRmaxWins(ev.Rank1.Hex())
	}
	zap.L().Info("EpochSettled indexed",
		zap.Uint64("epochId", ev.EpochId),
		zap.Int("case", algoCase))
}

func (idx *Indexer) handleRewardsLocked(l *types.Log) {
	_, err := idx.filterer.ParseRewardsLocked(*l)
	if err != nil {
		zap.L().Error("parse RewardsLocked", zap.Error(err))
		return
	}
	// Update epoch with reward amounts and set challenge deadline from timestamp
	// (not yet persisted — placeholder for future reward tracking)
}

func (idx *Indexer) handleRewardWithdrawn(l *types.Log) {
	ev, err := idx.filterer.ParseRewardWithdrawn(*l)
	if err != nil {
		zap.L().Error("parse RewardWithdrawn", zap.Error(err))
		return
	}
	if err := idx.store.AddAgentEarned(ev.Agent.Hex(), ev.Amount); err != nil {
		zap.L().Error("AddAgentEarned", zap.Error(err))
	}
}

func (idx *Indexer) handleDepositReclaimed(l *types.Log) {
	ev, err := idx.filterer.ParseDepositReclaimed(*l)
	if err != nil {
		zap.L().Error("parse DepositReclaimed", zap.Error(err))
		return
	}
	_ = idx.store.SetReportStatus(ev.EpochId, "", "reclaimed")
}

// handleFraudConfirmed processes the FraudConfirmed event.
//
// N2 equivalent fix: the contract emits FraudConfirmed (post-naming-audit name).
// The original prompt's N2 fix corrected "FraudProven" → "FraudProvenMarked";
// after the naming audit that event was further renamed to "FraudConfirmed".
// Using the wrong name produces a topic mismatch — fraud epochs never mark
// fraud_proven=1 in the DB and the explorer shows stale data.
func (idx *Indexer) handleFraudConfirmed(l *types.Log) {
	ev, err := idx.filterer.ParseFraudConfirmed(*l)
	if err != nil {
		zap.L().Error("parse FraudConfirmed", zap.Error(err))
		return
	}
	if err := idx.store.SetEpochFraudProven(ev.EpochId); err != nil {
		zap.L().Error("SetEpochFraudProven", zap.Error(err))
	}
	zap.L().Info("FraudConfirmed indexed", zap.Uint64("epochId", ev.EpochId))
}

func (idx *Indexer) handleValidatorSet(l *types.Log) {
	ev, err := idx.filterer.ParseValidatorSet(*l)
	if err != nil {
		zap.L().Error("parse ValidatorSet", zap.Error(err))
		return
	}
	if err := idx.store.RegisterValidator(ev.Validator.Hex()); err != nil {
		zap.L().Error("RegisterValidator", zap.Error(err))
	}
	zap.L().Info("ValidatorSet indexed", zap.String("validator", ev.Validator.Hex()))
}

// determineAlgoCase classifies the Algorithm 3 case from event data.
func determineAlgoCase(s1, s2 *big.Int, rank2Addr string) int {
	zero := common.HexToAddress(rank2Addr) == (common.Address{})
	if zero {
		return 2 // Case 2: succinct
	}
	if s2.Cmp(new(big.Int).Set(ptypes.RMIN)) == 0 {
		return 5 // Case 5: s2 == RMIN
	}
	if s1.Cmp(s2) < 0 {
		return 4 // Case 4: wrong order
	}
	return 1 // Case 1: standard
}

func rmaxBig() *big.Int {
	return new(big.Int).Set(ptypes.RMAX)
}
