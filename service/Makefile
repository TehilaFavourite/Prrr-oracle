.PHONY: build explorer agent validator generate test integration docker-all lint abigen

build: explorer agent validator

explorer:
	go build -o bin/explorer ./services/explorer

agent:
	go build -o bin/agent ./services/agent

validator:
	go build -o bin/validator ./services/validator

# Regenerate contract bindings from ABI files.
# Requires: go install github.com/ethereum/go-ethereum/cmd/abigen@latest
# ABI files are extracted from: contracts/out/Prrr.sol/Prrr.json (Foundry)
abigen:
	abigen --abi internal/chain/abi/Prrr.abi      --pkg chain --type Prrr       --out internal/chain/bindings_prrr.go
	abigen --abi internal/chain/abi/FraudProof.abi --pkg chain --type FraudProof --out internal/chain/bindings_fp.go

generate:
	go generate ./internal/chain/...

test:
	go test ./...

integration:
	go test -v -tags integration ./integration/...

docker-all:
	docker compose up --build

lint:
	golangci-lint run ./...

tidy:
	go mod tidy
