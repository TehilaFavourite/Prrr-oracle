package agent

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/pkg/types"
)

// Entrant handles the enter() call for a single epoch.
type Entrant struct {
	chain          *chain.Client
	address        common.Address
	cfg            Config
	pendingEpochId uint64
	pendingSince   time.Time
}

// IsPending returns true if we've sent an enter tx for epochId that hasn't
// confirmed yet. Resets automatically after 2 minutes so the agent can retry
// if the tx was dropped or reverted without landing on-chain.
func (e *Entrant) IsPending(epochId uint64) bool {
	if e.pendingEpochId != epochId {
		return false
	}
	if time.Since(e.pendingSince) > 2*time.Minute {
		zap.L().Warn("enter tx pending timeout — resetting, will retry",
			zap.Uint64("epochId", epochId))
		e.pendingEpochId = 0
		return false
	}
	return true
}

// Enter generates a report hash based on the configured strategy and calls
// Prrr.enter(reportHash) with DEPOSIT attached.
func (e *Entrant) Enter(ctx context.Context, epochId uint64) error {
	reportHash, _, err := e.generateReport()
	if err != nil {
		return fmt.Errorf("generate report: %w", err)
	}

	zap.L().Info("entering epoch",
		zap.Uint64("epochId", epochId),
		zap.String("hash", fmt.Sprintf("0x%x", reportHash)))

	txHash, err := e.chain.Enter(ctx, reportHash, new(big.Int).Set(types.DEPOSIT))
	if err != nil {
		return fmt.Errorf("enter tx: %w", err)
	}

	// Mark this epoch as pending so the next tick doesn't re-enter while the
	// tx is still in the mempool. Cleared implicitly when the epoch changes
	// (GetCommits returns the hash once mined, hasEntered returns true).
	e.pendingEpochId = epochId
	e.pendingSince = time.Now()

	zap.L().Info("enter tx sent — check on explorer",
		zap.Uint64("epochId", epochId),
		zap.String("txHash", txHash.Hex()),
		zap.String("reportHash", fmt.Sprintf("0x%x", reportHash)))
	return nil
}

func (e *Entrant) generateReport() ([32]byte, []byte, error) {
	var data []byte
	switch e.cfg.ReportStrategy {
	case "fixed":
		data = []byte(e.cfg.ReportData)
	default: // "random"
		data = make([]byte, 32)
		if _, err := rand.Read(data); err != nil {
			return [32]byte{}, nil, err
		}
	}
	hash := crypto.Keccak256Hash(data)
	return hash, data, nil
}
