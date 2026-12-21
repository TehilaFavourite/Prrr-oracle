package validator

import (
	"context"
	"crypto/ecdsa"
	"fmt"

	"github.com/prrr/internal/chain"
	"github.com/prrr/internal/vrf"
)

// Builder assembles the submitBlock arguments for a given epoch:
// fetches the futureBlock header, encodes it as RLP, extracts Qk,
// and produces the VRF signature.
type Builder struct {
	chain *chain.Client
}

// BuildArgs returns the (rlpHeader, Qk, sig) needed for submitBlock.
func (b *Builder) BuildArgs(
	ctx context.Context,
	futureBlock uint64,
	Sk [32]byte,
	privKey *ecdsa.PrivateKey,
) (rlpHeader []byte, Qk [32]byte, sig []byte, err error) {
	header, err := b.chain.HeaderByNumber(ctx, futureBlock)
	if err != nil {
		return nil, [32]byte{}, nil, fmt.Errorf("fetch futureBlock header: %w", err)
	}

	rlpHeader, err = chain.EncodeHeaderRLP(header)
	if err != nil {
		return nil, [32]byte{}, nil, fmt.Errorf("encode header RLP: %w", err)
	}

	// ExtractRandao reads header.MixDigest — the canonical post-Merge prevRandao field
	Qk = vrf.ExtractRandao(header)

	// SignVRF applies the V +27 adjustment (C1 fix) for OpenZeppelin ecrecover
	sig, err = vrf.SignVRF(Qk, Sk, privKey)
	if err != nil {
		return nil, [32]byte{}, nil, fmt.Errorf("sign VRF: %w", err)
	}
	return rlpHeader, Qk, sig, nil
}
