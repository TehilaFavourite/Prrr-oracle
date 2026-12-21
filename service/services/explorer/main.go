package main

import (
	"context"
	"math/big"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/explorer"
	"github.com/prrr/internal/indexer"
	"github.com/prrr/internal/store"
)

func main() {
	log, _ := zap.NewProduction()
	zap.ReplaceGlobals(log)

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./services/explorer")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			zap.L().Fatal("config", zap.Error(err))
		}
		// No config.yaml — env vars only (AutomaticEnv above)
	}

	dbURL := viper.GetString("database_url")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	if dbURL == "" {
		zap.L().Fatal("database_url not set — use DATABASE_URL env var")
	}
	st, err := store.Open(dbURL)
	if err != nil {
		zap.L().Fatal("store", zap.Error(err))
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Explorer is read-only: use an ephemeral key only for the signer arg.
	privKey, err := crypto.GenerateKey()
	if err != nil {
		zap.L().Fatal("ephemeral key", zap.Error(err))
	}
	address := crypto.PubkeyToAddress(privKey.PublicKey)
	chainID := big.NewInt(viper.GetInt64("chain_id"))
	transactor, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		zap.L().Fatal("transactor", zap.Error(err))
	}

	rpcURL := viper.GetString("rpc_url")
	if e := os.Getenv("RPC_URL"); e != "" {
		rpcURL = e
	}
	contractAddr := viper.GetString("contract_address")
	if e := os.Getenv("CONTRACT_ADDRESS"); e != "" {
		contractAddr = e
	}

	client, err := chain.NewClient(
		ctx,
		rpcURL,
		common.HexToAddress(contractAddr),
		address,
		transactor.Signer,
	)
	if err != nil {
		zap.L().Fatal("chain client", zap.Error(err))
	}

	// Parse ABI for the indexer event decoder.
	contractABI, err := abi.JSON(strings.NewReader(chain.PrrrMetaData.ABI))
	if err != nil {
		zap.L().Fatal("parse ABI", zap.Error(err))
	}

	// Run indexer in background to keep store current
	idx := indexer.New(client, st, &contractABI)
	go func() {
		if err := idx.Start(ctx); err != nil && ctx.Err() == nil {
			zap.L().Error("indexer stopped", zap.Error(err))
		}
	}()

	srv := explorer.New(st, client, viper.GetInt("port"))
	if err := srv.Start(ctx); err != nil && ctx.Err() == nil {
		zap.L().Fatal("explorer", zap.Error(err))
	}
}
