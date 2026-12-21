package vrf

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Protocol constants — must stay in sync with VRFVerifier.sol.
// Never mutate these values — always copy with new(big.Int).Set(RMAX).
var (
	// RMIN = 0.0001 ether = 10^14 wei
	RMIN = new(big.Int).Mul(big.NewInt(1), new(big.Int).Exp(big.NewInt(10), big.NewInt(14), nil))
	// RMAX = 0.0003 ether = 3×10^14 wei
	RMAX = new(big.Int).Mul(big.NewInt(3), new(big.Int).Exp(big.NewInt(10), big.NewInt(14), nil))
	// RMAX_THRESHOLD = (2^256 − 1) / 100  — matches VRFVerifier.sol:RMAX_THRESHOLD
	// post-naming-audit name (was P_THRESHOLD in the original prompt)
	RMAX_THRESHOLD = new(big.Int).Div(
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)),
		big.NewInt(100),
	)
)

// SignVRF signs keccak256(Qk ‖ Sk) with Ethereum personal_sign prefix.
//
// C1 fix: crypto.Sign returns V in {0,1}. OpenZeppelin ECDSA.recover expects
// V in {27,28}. Without sig[64]+=27, ecrecover returns the wrong address and
// every submitBlock call reverts with ECDSAVerificationFailed — silently from
// the Go side, because the transaction is broadcast successfully but the
// contract rejects it with a revert reason that only appears in the receipt.
//
// The prefix (accounts.TextHash) matches MessageHashUtils.toEthSignedMessageHash
// used in VRFVerifier.verify() on-chain.
func SignVRF(Qk [32]byte, Sk [32]byte, privateKey *ecdsa.PrivateKey) ([]byte, error) {
	raw := crypto.Keccak256(append(Qk[:], Sk[:]...))
	prefixed := accounts.TextHash(raw)
	sig, err := crypto.Sign(prefixed, privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign VRF: %w", err)
	}
	sig[64] += 27 // C1: adjust V from {0,1} to {27,28} for OpenZeppelin ecrecover
	return sig, nil
}

// VerifyVRF verifies an ECDSA-VRF signature off-chain.
// Used by the explorer's /api/verify/vrf endpoint.
//
// C1: adjusts V back from {27,28} to {0,1} before go-ethereum SigToPub,
// which requires V in {0,1}.
func VerifyVRF(Qk [32]byte, Sk [32]byte, sig []byte, validatorAddr common.Address) bool {
	raw := crypto.Keccak256(append(Qk[:], Sk[:]...))
	prefixed := accounts.TextHash(raw)
	sigCopy := make([]byte, len(sig))
	copy(sigCopy, sig)
	if len(sigCopy) == 65 && sigCopy[64] >= 27 {
		sigCopy[64] -= 27
	}
	pubKey, err := crypto.SigToPub(prefixed, sigCopy)
	if err != nil {
		return false
	}
	return crypto.PubkeyToAddress(*pubKey) == validatorAddr
}

// Score implements the polarized RV function from paper §5.5.
// Returns RMAX with probability p=1/100, RMIN otherwise.
//
// Uses big.Int — precision is required to match Solidity uint256 comparison
// exactly. DO NOT use float64 — binary representation diverges from the EVM
// at boundary values near RMAX_THRESHOLD.
//
// Argument order note: the paper writes RV(Rpt, S) with reportHash first.
// This implementation uses (Sk, reportHash) to match the call-site ordering
// in _settleEpoch — identical computed value, different convention.
//
// Returns a fresh *big.Int — callers may mutate the result safely.
func Score(Sk [32]byte, reportHash [32]byte) *big.Int {
	h := crypto.Keccak256Hash(append(Sk[:], reportHash[:]...))
	hInt := new(big.Int).SetBytes(h.Bytes())
	if hInt.Cmp(RMAX_THRESHOLD) <= 0 {
		return new(big.Int).Set(RMAX)
	}
	return new(big.Int).Set(RMIN)
}
