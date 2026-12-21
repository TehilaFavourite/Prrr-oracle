package agent

import (
	"context"

	"go.uber.org/zap"

	"github.com/prrr/pkg/types"
)

// Watcher monitors phase transitions and logs status for the agent's epochs.
// The main agent loop handles all phase-based actions; Watcher provides
// observability only.
type Watcher struct {
	agent *Agent
}

// WatchEpoch logs the current state of a given epoch for the agent.
func (w *Watcher) WatchEpoch(ctx context.Context, epochId uint64) {
	phase, err := w.agent.chain.CurrentPhase(ctx, epochId)
	if err != nil {
		return
	}
	entered, _ := w.agent.hasEntered(ctx, epochId)
	zap.L().Info("epoch status",
		zap.Uint64("epochId", epochId),
		zap.String("phase", types.Phase(phase).String()),
		zap.Bool("entered", entered))
}
