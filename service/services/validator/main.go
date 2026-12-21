package main

import (
	"context"
	"math/big"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/store"
	"github.com/prrr/internal/validator"
)

func main() {
	log, _ := zap.NewProduction()
	zap.ReplaceGlobals(log)

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./services/validator")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			zap.L().Fatal("config", zap.Error(err))
		}
		// No config.yaml — env vars only (AutomaticEnv above)
	}

	privateKeyHex := viper.GetString("private_key")
	if privateKeyHex == "" {
		privateKeyHex = os.Getenv("PRIVATE_KEY")
	}
	if privateKeyHex == "" {
		zap.L().Fatal("private_key not found in config or PRIVATE_KEY env var")
	}
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")

	privKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		zap.L().Fatal("parse private_key", zap.Error(err))
	}
	address := crypto.PubkeyToAddress(privKey.PublicKey)
	chainID := big.NewInt(viper.GetInt64("chain_id"))
	transactor, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		zap.L().Fatal("transactor", zap.Error(err))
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

	client, err := chain.NewClient(
		ctx,
		viper.GetString("rpc_url"),
		common.HexToAddress(viper.GetString("contract_address")),
		address,
		transactor.Signer,
	)
	if err != nil {
		zap.L().Fatal("chain client", zap.Error(err))
	}

	// Ensure this validator appears in the explorer DB from the moment it starts.
	if err := st.RegisterValidator(address.Hex()); err != nil {
		zap.L().Warn("register validator in store", zap.Error(err))
	}

	// Verify our address matches the registered validator on-chain.
	// A mismatch means every commitSk/submitBlock will revert with NotValidator.
	if registered, err := client.ValidatorAddress(ctx); err == nil {
		if registered != address {
			zap.L().Fatal("address mismatch: not the registered validator",
				zap.String("registered", registered.Hex()),
				zap.String("ours", address.Hex()),
			)
		}
		zap.L().Info("validator address confirmed", zap.String("address", address.Hex()))
	}

	v := validator.New(client, st, address, privKey)
	if err := v.Run(ctx); err != nil && ctx.Err() == nil {
		zap.L().Fatal("validator", zap.Error(err))
	}
}
