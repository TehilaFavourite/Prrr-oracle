package chain

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"go.uber.org/zap"
)

// SubscribeWithReconnect maintains a live event feed with automatic reconnect.
//
// It first attempts a WebSocket eth_subscribe (zero-latency push). If the
// endpoint does not support subscriptions (HTTP-only RPC, "notifications not
// supported"), it falls back to polling eth_getLogs every 12 seconds —
// matching the validator/agent polling cadence and staying within the 500-block
// batch limit imposed by public RPC tiers.
//
// U2 fix: go-ethereum's WebSocket client silently returns io.EOF on connection
// drop. Without this loop the subscription channel drains, the indexer freezes,
// and no error is ever logged.
func (c *Client) SubscribeWithReconnect(ctx context.Context, handler func(*types.Log)) {
	query := ethereum.FilterQuery{Addresses: []common.Address{c.contractAddr}}
	logs := make(chan types.Log, 100)

	sub, err := c.eth.SubscribeFilterLogs(ctx, query, logs)
	if err != nil {
		zap.L().Warn("WebSocket subscribe not supported — falling back to polling",
			zap.Error(err))
		c.pollLogs(ctx, handler)
		return
	}

	zap.L().Info("event subscription active (WebSocket)")
	for {
		select {
		case err := <-sub.Err():
			zap.L().Warn("subscription dropped, reconnecting", zap.Error(err))
			sub.Unsubscribe()
			time.Sleep(2 * time.Second)
			if err := c.reconnect(ctx); err != nil {
				zap.L().Error("reconnect failed", zap.Error(err))
			}
			// Retry subscribe; fall back to polling if reconnect gave an HTTP client.
			sub, err = c.eth.SubscribeFilterLogs(ctx, query, logs)
			if err != nil {
				zap.L().Warn("re-subscribe failed — switching to polling", zap.Error(err))
				c.pollLogs(ctx, handler)
				return
			}
			zap.L().Info("event subscription restored (WebSocket)")
		case l := <-logs:
			handler(&l)
		case <-ctx.Done():
			sub.Unsubscribe()
			return
		}
	}
}

// pollLogs is the HTTP-RPC fallback for SubscribeWithReconnect.
// It fetches new logs every 12 seconds by tracking the last seen block.
func (c *Client) pollLogs(ctx context.Context, handler func(*types.Log)) {
	zap.L().Info("live event polling active (HTTP fallback, 12s interval)")
	var lastBlock uint64

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		head, err := c.eth.BlockNumber(ctx)
		if err != nil {
			zap.L().Warn("poll: get head block", zap.Error(err))
			time.Sleep(12 * time.Second)
			continue
		}

		if lastBlock == 0 {
			// Start from current head — backfill already covered history.
			lastBlock = head
		}

		if head > lastBlock {
			from := lastBlock + 1
			to := head
			if to-from >= 500 {
				to = from + 499
			}
			query := ethereum.FilterQuery{
				FromBlock: new(big.Int).SetUint64(from),
				ToBlock:   new(big.Int).SetUint64(to),
				Addresses: []common.Address{c.contractAddr},
			}
			logs, err := c.eth.FilterLogs(ctx, query)
			if err != nil {
				zap.L().Warn("poll: filter logs", zap.Error(err),
					zap.Uint64("from", from), zap.Uint64("to", to))
			} else {
				for i := range logs {
					handler(&logs[i])
				}
				lastBlock = to
			}
		}

		time.Sleep(12 * time.Second)
	}
}

// FilterLogs returns historical logs matching the given filter (for backfill).
func (c *Client) FilterLogs(ctx context.Context, fromBlock, toBlock uint64) ([]types.Log, error) {
	query := ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(fromBlock),
		ToBlock:   new(big.Int).SetUint64(toBlock),
		Addresses: []common.Address{c.contractAddr},
	}
	logs, err := c.eth.FilterLogs(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("filter logs [%d,%d]: %w", fromBlock, toBlock, err)
	}
	return logs, nil
}
