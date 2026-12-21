package chain

import (
	"context"
	"fmt"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// NonceManager provides a thread-safe monotonic nonce counter.
//
// U1 + N1 fix: Next() is the SOLE incrementer of nm.current.
// SendWithRetry must NOT call any Advance() method — that caused a
// double-increment (Next increments, then Advance increments again),
// skipping every odd nonce and producing "nonce too low" errors that
// silently dropped transactions.
//
// API:
//
//	Next(ctx)  — returns the current nonce and increments the counter
//	Reset()    — forces a chain re-sync on the next Next() call
//	             (call after any "nonce too low" error)
type NonceManager struct {
	mu      sync.Mutex
	current uint64
	synced  bool
	client  *ethclient.Client
	address common.Address
}

func NewNonceManager(client *ethclient.Client, address common.Address) *NonceManager {
	return &NonceManager{client: client, address: address}
}

// Next returns the next nonce to use and increments the internal counter.
// On the first call (or after Reset), it syncs from the chain.
func (nm *NonceManager) Next(ctx context.Context) (uint64, error) {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	if !nm.synced {
		n, err := nm.client.PendingNonceAt(ctx, nm.address)
		if err != nil {
			return 0, fmt.Errorf("sync nonce from chain: %w", err)
		}
		nm.current = n
		nm.synced = true
	}
	n := nm.current
	nm.current++ // sole increment — no Advance() method exists
	return n, nil
}

// Reset forces the next Next() call to re-sync from the chain.
// Call after any "nonce too low" or "replacement transaction underpriced" error.
func (nm *NonceManager) Reset() {
	nm.mu.Lock()
	nm.synced = false
	nm.mu.Unlock()
}
