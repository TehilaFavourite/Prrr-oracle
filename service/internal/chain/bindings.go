// Package chain provides the Ethereum client and contract bindings for Prrr.
//
// GENERATING BINDINGS
// ───────────────────
// Run `make abigen` to regenerate from the Foundry build artifacts:
//
//	abigen --abi internal/chain/abi/Prrr.abi      --pkg chain --type Prrr       --out internal/chain/bindings_prrr.go
//	abigen --abi internal/chain/abi/FraudProof.abi --pkg chain --type FraudProof --out internal/chain/bindings_fp.go
//
// Extract ABI from Foundry output:
//
//	jq '.abi' contracts/out/Prrr.sol/Prrr.json          > internal/chain/abi/Prrr.abi
//	jq '.abi' contracts/out/FraudProof.sol/FraudProof.json > internal/chain/abi/FraudProof.abi
//
// The generated files bindings_prrr.go and bindings_fp.go are the authoritative
// types. Do not add stub types here.

package chain
