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

	"github.com/prrr/internal/agent"
	"github.com/prrr/internal/chain"
)

func main() {
	log, _ := zap.NewProduction()
	zap.ReplaceGlobals(log)

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./services/agent")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			zap.L().Fatal("config", zap.Error(err))
		}
	}

	privKeyHex := viper.GetString("private_key")
	if privKeyHex == "" {
		privKeyHex = os.Getenv("PRIVATE_KEY")
	}
	privKeyHex = strings.TrimPrefix(privKeyHex, "0x")

	privKey, err := crypto.HexToECDSA(privKeyHex)
	if err != nil {
		zap.L().Fatal("parse private_key", zap.Error(err))
	}
	address := crypto.PubkeyToAddress(privKey.PublicKey)
	chainID := big.NewInt(viper.GetInt64("chain_id"))
	transactor, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		zap.L().Fatal("transactor", zap.Error(err))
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

	cfg := agent.Config{
		ReportStrategy: viper.GetString("report_strategy"),
		ReportData:     viper.GetString("report_data"),
		AutoChallenge:  true, // hardcoded for now — can be made configurable if desired
	}

	a := agent.New(client, address, cfg)
	if err := a.Run(ctx); err != nil && ctx.Err() == nil {
		zap.L().Fatal("agent", zap.Error(err))
	}
}
