package chain

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"go.uber.org/zap"
)

const (
	SubmitBlockGasFloor      = uint64(200_000)
	SubmitBlockGasMultiplier = 1.3
)

// Client wraps go-ethereum's ethclient with Prrr-specific helpers.
type Client struct {
	eth          *ethclient.Client
	rpcURL       string
	contractAddr common.Address
	address      common.Address
	signer       bind.SignerFn
	nonce        *NonceManager
	prrr         *PrrrCaller     // read-only contract interface
	prrrTx       *PrrrTransactor // write contract interface
	prrrF        *PrrrFilterer   // event filterer
}

// ContractAddress returns the Prrr contract address this client is bound to.
func (c *Client) ContractAddress() common.Address { return c.contractAddr }

// Filterer returns the PrrrFilterer, which exposes Parse* methods that correctly
// handle both indexed and non-indexed event parameters.
func (c *Client) Filterer() *PrrrFilterer { return c.prrrF }

// NewClient dials the given WebSocket/HTTP RPC endpoint and returns a Client.
func NewClient(ctx context.Context, rpcURL string, contractAddr, signerAddr common.Address, signer bind.SignerFn) (*Client, error) {
	eth, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return nil, fmt.Errorf("dial rpc: %w", err)
	}
	caller, err := NewPrrrCaller(contractAddr, eth)
	if err != nil {
		return nil, fmt.Errorf("prrr caller: %w", err)
	}
	transactor, err := NewPrrrTransactor(contractAddr, eth)
	if err != nil {
		return nil, fmt.Errorf("prrr transactor: %w", err)
	}
	filterer, err := NewPrrrFilterer(contractAddr, eth)
	if err != nil {
		return nil, fmt.Errorf("prrr filterer: %w", err)
	}
	c := &Client{
		eth:          eth,
		rpcURL:       rpcURL,
		contractAddr: contractAddr,
		address:      signerAddr,
		signer:       signer,
		nonce:        NewNonceManager(eth, signerAddr),
		prrr:         caller,
		prrrTx:       transactor,
		prrrF:        filterer,
	}
	return c, nil
}

// BlockNumber returns the current chain head block number.
func (c *Client) BlockNumber(ctx context.Context) (uint64, error) {
	return c.eth.BlockNumber(ctx)
}

// CurrentEpochId calls Prrr.currentEpochId() on-chain.
func (c *Client) CurrentEpochId(ctx context.Context) (uint64, error) {
	return c.prrr.CurrentEpochId(&bind.CallOpts{Context: ctx})
}

// EpochLength calls Prrr.epochLength() on-chain.
func (c *Client) EpochLength(ctx context.Context) (uint64, error) {
	return c.prrr.EpochLength(&bind.CallOpts{Context: ctx})
}

// MinCommitLead calls Prrr.MIN_COMMIT_LEAD() on-chain.
func (c *Client) MinCommitLead(ctx context.Context) (uint64, error) {
	return c.prrr.MINCOMMITLEAD(&bind.CallOpts{Context: ctx})
}

// SubmitWindow calls Prrr.SUBMIT_WINDOW() on-chain.
// This is the width of the block-submission window in blocks (futureBlock+1 … futureBlock+SUBMIT_WINDOW).
func (c *Client) SubmitWindow(ctx context.Context) (uint64, error) {
	return c.prrr.SUBMITWINDOW(&bind.CallOpts{Context: ctx})
}

// StartBlock calls Prrr.startBlock() on-chain.
func (c *Client) StartBlock(ctx context.Context) (uint64, error) {
	return c.prrr.StartBlock(&bind.CallOpts{Context: ctx})
}

// ValidatorAddress calls Prrr.validator() on-chain — the registered validator address.
func (c *Client) ValidatorAddress(ctx context.Context) (common.Address, error) {
	return c.prrr.Validator(&bind.CallOpts{Context: ctx})
}

// CurrentPhase calls Prrr.phaseOf(epochId) on-chain.
func (c *Client) CurrentPhase(ctx context.Context, epochId uint64) (uint8, error) {
	return c.prrr.PhaseOf(&bind.CallOpts{Context: ctx}, epochId)
}

// EpochFutureBlock computes epochStartBlock + epochLength + RANDAO_LOOKAHEAD.
// This matches Prrr.sol:epochFutureBlock(epochId).
func (c *Client) EpochFutureBlock(ctx context.Context, epochId uint64) (uint64, error) {
	return c.prrr.EpochFutureBlock(&bind.CallOpts{Context: ctx}, epochId)
}

// GetSkCommitment returns skCommitments[epochId] from chain.
func (c *Client) GetSkCommitment(ctx context.Context, epochId uint64) ([32]byte, error) {
	return c.prrr.SkCommitments(&bind.CallOpts{Context: ctx}, epochId)
}

// GetEpochSk returns epochSk[epochId] from chain (non-zero means submitted).
func (c *Client) GetEpochSk(ctx context.Context, epochId uint64) ([32]byte, error) {
	return c.prrr.EpochSk(&bind.CallOpts{Context: ctx}, epochId)
}

// GetCommits returns commits[epochId][agent] — the agent's committed report hash.
// A non-zero return means the agent has entered this epoch.
func (c *Client) GetCommits(ctx context.Context, epochId uint64, agent common.Address) ([32]byte, error) {
	return c.prrr.Commits(&bind.CallOpts{Context: ctx}, epochId, agent)
}

// CommitSk submits keccak256(Sk) on-chain for the given epoch.
func (c *Client) CommitSk(ctx context.Context, epochId uint64, commitment [32]byte) error {
	tx, err := c.SendWithRetry(ctx, func(opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.prrrTx.CommitSk(opts, epochId, commitment)
	})
	if err != nil {
		return err
	}
	zap.L().Info("commitSk tx sent — check on explorer",
		zap.Uint64("epochId", epochId),
		zap.String("txHash", tx.Hash().Hex()))
	return nil
}

// Enter submits enter(reportHash) with DEPOSIT value attached.
func (c *Client) Enter(ctx context.Context, reportHash [32]byte, deposit *big.Int) (common.Hash, error) {
	tx, err := c.SendWithRetry(ctx, func(opts *bind.TransactOpts) (*types.Transaction, error) {
		opts.Value = deposit
		return c.prrrTx.Enter(opts, reportHash)
	})
	if err != nil {
		return common.Hash{}, err
	}
	return tx.Hash(), nil
}

// SubmitBlock submits the full VRF proof and top-2 report hashes.
func (c *Client) SubmitBlock(
	ctx context.Context,
	epochId uint64,
	Sk [32]byte,
	sig []byte,
	rlpHeader []byte,
	rank1Hash, rank2Hash [32]byte,
) error {
	_, err := c.SendWithRetry(ctx, func(opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.prrrTx.SubmitBlock(opts, epochId, Sk, sig, rlpHeader, rank1Hash, rank2Hash)
	})
	return err
}

// GetPendingReward returns the pending reward amount for an agent in a given epoch.
func (c *Client) GetPendingReward(ctx context.Context, epochId uint64, agent common.Address) (*big.Int, error) {
	return c.prrr.PendingRewards(&bind.CallOpts{Context: ctx}, epochId, agent)
}

// WithdrawReward calls withdrawReward(epochId).
func (c *Client) WithdrawReward(ctx context.Context, epochId uint64) error {
	_, err := c.SendWithRetry(ctx, func(opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.prrrTx.WithdrawReward(opts, epochId)
	})
	return err
}

// ReclaimDeposit calls reclaimDeposit(epochId).
func (c *Client) ReclaimDeposit(ctx context.Context, epochId uint64) error {
	_, err := c.SendWithRetry(ctx, func(opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.prrrTx.ReclaimDeposit(opts, epochId)
	})
	return err
}

// MarkFraudProven calls markFraudProven(epochId) on FraudProof contract.
func (c *Client) Challenge(ctx context.Context, fpTx *FraudProofTransactor, epochId uint64, excludedHash [32]byte) error {
	_, err := c.SendWithRetry(ctx, func(opts *bind.TransactOpts) (*types.Transaction, error) {
		return fpTx.Challenge(opts, epochId, excludedHash)
	})
	return err
}

// SendWithRetry sends a transaction with up to 5 attempts and 20% gas bump per retry.
//
// N1 fix: Advance() is NOT called here. Next() already increments the counter.
// Calling both caused a double-increment: commitSk used nonce N, the phantom
// Advance() made current=N+2, submitBlock used nonce N+2 — nonce N+1 was
// skipped and one transaction dropped permanently.
//
// On "nonce too low": call nm.Reset() to force a chain resync, then retry.
func (c *Client) SendWithRetry(
	ctx context.Context,
	txFn func(opts *bind.TransactOpts) (*types.Transaction, error),
) (*types.Transaction, error) {
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		nonce, err := c.nonce.Next(ctx)
		if err != nil {
			return nil, err
		}
		gasPrice, err := c.eth.SuggestGasPrice(ctx)
		if err != nil {
			return nil, err
		}
		if attempt > 0 {
			// 20% gas bump per retry — handles Sepolia congestion spikes (A3)
			gasPrice = new(big.Int).Mul(gasPrice, big.NewInt(int64(100+20*attempt)))
			gasPrice.Div(gasPrice, big.NewInt(100))
			zap.L().Warn("retrying tx with gas bump",
				zap.Int("attempt", attempt),
				zap.String("gasPrice", gasPrice.String()))
		}
		opts := &bind.TransactOpts{
			From:     c.address,
			Nonce:    big.NewInt(int64(nonce)),
			GasPrice: gasPrice,
			Signer:   c.signer,
		}
		tx, err := txFn(opts)
		if err == nil {
			// Success — do NOT call c.nonce.Advance() here (N1 fix)
			return tx, nil
		}
		lastErr = err
		if strings.Contains(err.Error(), "nonce too low") ||
			strings.Contains(err.Error(), "replacement transaction underpriced") {
			c.nonce.Reset() // force chain resync
			time.Sleep(time.Duration(attempt+1) * 3 * time.Second)
			continue
		}
		return nil, err // non-retryable error
	}
	return nil, fmt.Errorf("tx failed after 5 attempts: %w", lastErr)
}

// EstimateSubmitBlock estimates gas for submitBlock with a safety floor and multiplier.
//
// U3 fix: a full Cancun header (~600 bytes) + 3 independent chain checks cause
// eth_estimateGas to underestimate. If estimateGas fails, the call would revert
// on-chain — surface the error immediately rather than wasting a tx.
func (c *Client) EstimateSubmitBlock(ctx context.Context, callMsg ethereum.CallMsg) (uint64, error) {
	estimated, err := c.eth.EstimateGas(ctx, callMsg)
	if err != nil {
		return 0, fmt.Errorf("gas estimate failed (submitBlock would revert): %w", err)
	}
	withBuffer := uint64(float64(estimated) * SubmitBlockGasMultiplier)
	if withBuffer < SubmitBlockGasFloor {
		return SubmitBlockGasFloor, nil
	}
	return withBuffer, nil
}

func (c *Client) reconnect(ctx context.Context) error {
	client, err := ethclient.DialContext(ctx, c.rpcURL)
	if err != nil {
		return fmt.Errorf("redial: %w", err)
	}
	c.eth = client
	c.nonce.Reset()
	return nil
}
