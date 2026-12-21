//go:build integration

// Package integration contains end-to-end tests for the Prrr protocol game loop.
// Run with: go test -tags=integration -v ./integration/...
//
// Requirements:
//   - PRRR_RPC_URL env var pointing at a local Anvil node with contracts deployed
//   - PRRR_CONTRACT env var with the Prrr contract address
//   - PRRR_CHAIN_ID env var (default: 31337 for Anvil)
package integration

import (
	"context"
	"crypto/ecdsa"
	"math/big"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/prrr/internal/agent"
	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/indexer"
	"github.com/prrr/internal/store"
	"github.com/prrr/internal/validator"
)

func envOrSkip(t *testing.T, key string) string {
	t.Helper()
	v := os.Getenv(key)
	if v == "" {
		t.Skipf("env %s not set — skipping integration test", key)
	}
	return v
}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return k
}

func makeClient(t *testing.T, rpcURL string, contractAddr common.Address, privKey *ecdsa.PrivateKey, chainID *big.Int) *chain.Client {
	t.Helper()
	address := crypto.PubkeyToAddress(privKey.PublicKey)
	transactor, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		t.Fatalf("transactor: %v", err)
	}
	c, err := chain.NewClient(context.Background(), rpcURL, contractAddr, address, transactor.Signer)
	if err != nil {
		t.Fatalf("chain client: %v", err)
	}
	return c
}

// TestGameLoop runs one full epoch: agent enters, validator commits+submits,
// indexer picks up EpochSettled, store reflects the settled state.
func TestGameLoop(t *testing.T) {
	rpcURL := envOrSkip(t, "PRRR_RPC_URL")
	contractAddr := common.HexToAddress(envOrSkip(t, "PRRR_CONTRACT"))

	chainIDStr := os.Getenv("PRRR_CHAIN_ID")
	if chainIDStr == "" {
		chainIDStr = "31337"
	}
	chainIDInt, err := strconv.ParseInt(chainIDStr, 10, 64)
	if err != nil {
		t.Fatalf("PRRR_CHAIN_ID: %v", err)
	}
	chainID := big.NewInt(chainIDInt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Shared ephemeral SQLite DB
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}

	agentKey := newKey(t)
	validatorKey := newKey(t)

	agentAddr := crypto.PubkeyToAddress(agentKey.PublicKey)
	validatorAddr := crypto.PubkeyToAddress(validatorKey.PublicKey)

	agentClient := makeClient(t, rpcURL, contractAddr, agentKey, chainID)
	valClient := makeClient(t, rpcURL, contractAddr, validatorKey, chainID)

	// Start indexer
	idx := indexer.New(valClient, st, nil)
	idxCtx, idxCancel := context.WithCancel(ctx)
	defer idxCancel()
	go idx.Start(idxCtx) //nolint:errcheck

	time.Sleep(2 * time.Second)

	epochId, err := valClient.CurrentEpochId(ctx)
	if err != nil {
		t.Fatalf("current epoch: %v", err)
	}
	if epochId == 0 {
		t.Skip("no epoch started — deploy contracts and start an epoch first")
	}
	t.Logf("testing epoch %d", epochId)

	// Agent: enter
	agentCfg := agent.Config{ReportStrategy: "random"}
	a := agent.New(agentClient, st, agentAddr, agentCfg)
	agentCtx, agentCancel := context.WithCancel(ctx)
	defer agentCancel()
	go a.Run(agentCtx) //nolint:errcheck

	// Validator: commit + submit
	v := validator.New(valClient, st, validatorAddr)
	valCtx, valCancel := context.WithCancel(ctx)
	defer valCancel()
	go v.Run(valCtx) //nolint:errcheck

	// Poll store until epoch settles
	deadline := time.Now().Add(4 * time.Minute)
	for time.Now().Before(deadline) {
		epoch, err := st.GetEpoch(epochId)
		if err == nil && epoch != nil {
			phase := epoch.Phase.String()
			if phase == "CLOSED" || phase == "CHALLENGE" {
				t.Logf("epoch %d settled: phase=%s algoCase=%v", epochId, phase, epoch.AlgoCase)
				return
			}
		}
		time.Sleep(6 * time.Second)
	}

	t.Fatalf("epoch %d did not settle within timeout", epochId)
}

// TestVRFScoreReproducible is a sentinel — full determinism tests live in internal/vrf/.
func TestVRFScoreReproducible(t *testing.T) {
	t.Log("vrf.Score determinism: covered by internal/vrf unit tests (go test ./internal/vrf/...)")
}
