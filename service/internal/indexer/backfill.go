package indexer

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/core/types"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/store"
)

// backfillBatchSize must stay ≤ 500 — PublicNode's free RPC rejects
// eth_getLogs requests spanning more than 500 blocks.
const backfillBatchSize = uint64(500)

// Backfiller replays historical logs from a given start block.
type Backfiller struct {
	client  *chain.Client
	store   *store.Store
	handler func(*types.Log)
}

// Run fetches all contract logs from startBlock to current head in batches.
func (b *Backfiller) Run(ctx context.Context, startBlock uint64) error {
	head, err := b.client.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("get head: %w", err)
	}
	if startBlock > head {
		return nil
	}

	zap.L().Info("backfill starting",
		zap.Uint64("from", startBlock),
		zap.Uint64("to", head))

	for from := startBlock; from <= head; from += backfillBatchSize {
		to := from + backfillBatchSize - 1
		if to > head {
			to = head
		}
		logs, err := b.client.FilterLogs(ctx, from, to)
		if err != nil {
			return fmt.Errorf("filter logs [%d,%d]: %w", from, to, err)
		}
		for i := range logs {
			b.handler(&logs[i])
		}
		zap.L().Debug("backfill batch done",
			zap.Uint64("from", from), zap.Uint64("to", to),
			zap.Int("events", len(logs)))
	}

	zap.L().Info("backfill complete", zap.Uint64("head", head))
	return nil
}
