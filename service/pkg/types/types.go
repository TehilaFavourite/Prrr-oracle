package types

import (
	"math/big"
	"time"
)

// Phase mirrors the Prrr.sol Phase enum exactly.
type Phase uint8

const (
	PhaseIdle      Phase = 0
	PhaseCommit    Phase = 1
	PhaseBlock     Phase = 2
	PhaseChallenge Phase = 3
	PhaseClosed    Phase = 4
)

func (p Phase) String() string {
	switch p {
	case PhaseIdle:
		return "IDLE"
	case PhaseCommit:
		return "COMMIT"
	case PhaseBlock:
		return "BLOCK"
	case PhaseChallenge:
		return "CHALLENGE"
	case PhaseClosed:
		return "CLOSED"
	default:
		return "UNKNOWN"
	}
}

// Epoch holds all known state for a single protocol epoch.
type Epoch struct {
	ID                uint64
	StartBlock        uint64
	FutureBlock       uint64
	Phase             Phase
	ReportCount       int
	SkCommitment      []byte
	Sk                []byte
	Qk                []byte
	Rank1Agent        string
	Rank2Agent        string
	Rank1Score        *big.Int
	Rank2Score        *big.Int
	Rank1Reward       *big.Int
	ValidatorReward   *big.Int
	AlgoCase          int
	ChallengeDeadline time.Time
	FraudProven       bool
	SubmittedAt       *time.Time
}

// Agent aggregates statistics for a single agent address.
type Agent struct {
	Address     string
	RmaxWins    int
	Reports     int
	TotalEarned *big.Int
	HitRate     float64
	Status      string
}

// Report is a single agent commitment within an epoch.
type Report struct {
	EpochID    uint64
	Agent      string
	ReportHash string
	Score      *big.Int
	Rank       int
	Block      uint64
	Reward     *big.Int
	Status     string
}

// ValidatorRecord holds on-chain statistics for a validator address.
type ValidatorRecord struct {
	Address      string
	EpochsServed int
	Punishments  int
	Status       string
}

// FraudChallenge records a challenge attempt against an epoch.
type FraudChallenge struct {
	ID            int64
	EpochID       uint64
	Challenger    string
	ExcludedHash  string
	ExcludedScore *big.Int
	Rank2Score    *big.Int
	Resolved      bool
	BountyPaid    *big.Int
	CreatedAt     time.Time
}

// ── Protocol constants ────────────────────────────────────────────────────────
//
// These MUST stay in sync with Prrr.sol and VRFVerifier.sol.
//
// N4 fix: DEPOSIT is an independent *big.Int copy of RMAX, NOT a pointer alias.
// Mutating DEPOSIT (e.g. via big.Int.Add) must not corrupt RMAX.
// Always use new(big.Int).Set(RMAX) / new(big.Int).Set(RMIN) in call sites
// that need a mutable copy of these values.
var (
	// RMIN = 0.0001 ether = 10^14 wei
	RMIN = new(big.Int).Mul(big.NewInt(1), new(big.Int).Exp(big.NewInt(10), big.NewInt(14), nil))
	// RMAX = 0.0003 ether = 3×10^14 wei
	RMAX = new(big.Int).Mul(big.NewInt(3), new(big.Int).Exp(big.NewInt(10), big.NewInt(14), nil))
	// DEPOSIT = RMAX — independent copy, NOT DEPOSIT = RMAX (pointer alias)
	DEPOSIT = new(big.Int).Set(RMAX)
)
