package store

import (
	"database/sql"
	"fmt"
	"math/big"
	"time"

	"github.com/prrr/pkg/types"
)

func (s *Store) UpsertEpoch(e *types.Epoch) error {
	_, err := s.db.Exec(`
		INSERT INTO epochs(id, start_block, future_block, phase, report_count)
		VALUES($1,$2,$3,$4,$5)
		ON CONFLICT(id) DO UPDATE SET
			phase        = EXCLUDED.phase,
			report_count = EXCLUDED.report_count`,
		e.ID, e.StartBlock, e.FutureBlock, e.Phase.String(), e.ReportCount)
	return err
}

// IncrementEpochReportCount bumps report_count and ensures the epoch row exists.
// Phase is set to 'COMMIT' only if the row is being created fresh — an agent
// can only enter during COMMIT phase, so this is always correct on first insert.
func (s *Store) IncrementEpochReportCount(epochId uint64) error {
	_, err := s.db.Exec(`
		INSERT INTO epochs(id, start_block, future_block, phase, report_count)
		VALUES($1, 0, 0, 'COMMIT', 1)
		ON CONFLICT(id) DO UPDATE SET
			report_count = epochs.report_count + 1,
			phase = CASE WHEN epochs.phase = 'IDLE' THEN 'COMMIT' ELSE epochs.phase END`,
		epochId)
	return err
}

func (s *Store) SetEpochSkCommitment(epochId uint64, commitment []byte) error {
	_, err := s.db.Exec(`UPDATE epochs SET sk_commitment=$1 WHERE id=$2`,
		fmt.Sprintf("%x", commitment), epochId)
	return err
}

func (s *Store) SetEpochSettled(
	epochId uint64,
	rank1, rank2 string,
	rank1Score, rank2Score *big.Int,
	rank1Reward, validatorReward *big.Int,
	algoCase int,
	submittedBlock uint64,
	sk, qk []byte,
) error {
	_, err := s.db.Exec(`
		UPDATE epochs SET
			rank1_agent        = $1,
			rank2_agent        = $2,
			rank1_score        = $3,
			rank2_score        = $4,
			rank1_reward       = $5,
			validator_reward   = $6,
			algo_case          = $7,
			submitted_at_block = $8,
			sk                 = COALESCE($9, sk),
			qk                 = COALESCE($10, qk),
			phase              = 'CHALLENGE'
		WHERE id = $11`,
		rank1, rank2,
		bigIntStr(rank1Score), bigIntStr(rank2Score),
		bigIntStr(rank1Reward), bigIntStr(validatorReward),
		algoCase, submittedBlock,
		nullableHex(sk), nullableHex(qk),
		epochId)
	return err
}

func (s *Store) SetEpochChallengeDeadline(epochId uint64, deadline time.Time) error {
	_, err := s.db.Exec(`UPDATE epochs SET challenge_deadline=$1 WHERE id=$2`,
		deadline.Unix(), epochId)
	return err
}

func (s *Store) SetEpochFraudProven(epochId uint64) error {
	_, err := s.db.Exec(`UPDATE epochs SET fraud_proven=TRUE WHERE id=$1`, epochId)
	return err
}

func (s *Store) SetEpochPhase(epochId uint64, phase string) error {
	_, err := s.db.Exec(`UPDATE epochs SET phase=$1 WHERE id=$2`, phase, epochId)
	return err
}

// SetEpochBlocks updates start_block and future_block for an epoch.
// Called when the epoch row is first created to fix the default zeros.
func (s *Store) SetEpochBlocks(epochId, startBlock, futureBlock uint64) error {
	_, err := s.db.Exec(
		`UPDATE epochs SET start_block=$1, future_block=$2 WHERE id=$3 AND start_block=0`,
		startBlock, futureBlock, epochId)
	return err
}

// ListEpochIDsByPhase returns all epoch IDs currently in the given phase.
// Used by the phase-sync goroutine to find epochs needing a phase update.
func (s *Store) ListEpochIDsByPhase(phase string) ([]uint64, error) {
	rows, err := s.db.Query(`SELECT id FROM epochs WHERE phase=$1 ORDER BY id`, phase)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uint64
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) GetEpoch(epochId uint64) (*types.Epoch, error) {
	row := s.db.QueryRow(`
		SELECT id, start_block, future_block, phase, report_count,
		       sk_commitment, sk, qk,
		       rank1_agent, rank2_agent,
		       rank1_score, rank2_score, rank1_reward, validator_reward,
		       algo_case, challenge_deadline, fraud_proven, submitted_at_block
		FROM epochs WHERE id=$1`, epochId)
	return scanEpoch(row)
}

func (s *Store) ListEpochs(limit, offset int) ([]*types.Epoch, error) {
	rows, err := s.db.Query(`
		SELECT id, start_block, future_block, phase, report_count,
		       sk_commitment, sk, qk,
		       rank1_agent, rank2_agent,
		       rank1_score, rank2_score, rank1_reward, validator_reward,
		       algo_case, challenge_deadline, fraud_proven, submitted_at_block
		FROM epochs ORDER BY id DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*types.Epoch
	for rows.Next() {
		e, err := scanEpoch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) CountEpochs() int {
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM epochs`).Scan(&n)
	return n
}

func (s *Store) CountActiveChallenges() int {
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM epochs WHERE phase='CHALLENGE' AND fraud_proven=FALSE`).Scan(&n)
	return n
}

// scanner is an interface both *sql.Row and *sql.Rows implement.
type scanner interface {
	Scan(dest ...any) error
}

func scanEpoch(row scanner) (*types.Epoch, error) {
	var (
		e                                             types.Epoch
		phaseStr                                      string
		skCommitment, sk, qk                          sql.NullString
		rank1Agent, rank2Agent                        sql.NullString
		rank1Score, rank2Score                        sql.NullString
		rank1Reward, validatorReward                  sql.NullString
		algoCase, challengeDeadline, submittedAtBlock sql.NullInt64
		fraudProven                                   bool
	)
	err := row.Scan(
		&e.ID, &e.StartBlock, &e.FutureBlock, &phaseStr, &e.ReportCount,
		&skCommitment, &sk, &qk,
		&rank1Agent, &rank2Agent,
		&rank1Score, &rank2Score, &rank1Reward, &validatorReward,
		&algoCase, &challengeDeadline, &fraudProven, &submittedAtBlock,
	)
	if err != nil {
		return nil, err
	}
	e.Phase = parsePhase(phaseStr)
	e.FraudProven = fraudProven
	if rank1Agent.Valid {
		e.Rank1Agent = rank1Agent.String
	}
	if rank2Agent.Valid {
		e.Rank2Agent = rank2Agent.String
	}
	e.Rank1Score = parseBigInt(rank1Score)
	e.Rank2Score = parseBigInt(rank2Score)
	e.Rank1Reward = parseBigInt(rank1Reward)
	e.ValidatorReward = parseBigInt(validatorReward)
	if algoCase.Valid {
		e.AlgoCase = int(algoCase.Int64)
	}
	if challengeDeadline.Valid {
		t := time.Unix(challengeDeadline.Int64, 0)
		e.ChallengeDeadline = t
	}
	if skCommitment.Valid {
		e.SkCommitment = []byte(skCommitment.String)
	}
	if sk.Valid {
		e.Sk = []byte(sk.String)
	}
	if qk.Valid {
		e.Qk = []byte(qk.String)
	}
	if submittedAtBlock.Valid && submittedAtBlock.Int64 > 0 {
		t := time.Unix(submittedAtBlock.Int64, 0)
		e.SubmittedAt = &t
	}
	return &e, nil
}

func parsePhase(s string) types.Phase {
	switch s {
	case "COMMIT":
		return types.PhaseCommit
	case "BLOCK":
		return types.PhaseBlock
	case "CHALLENGE":
		return types.PhaseChallenge
	case "CLOSED":
		return types.PhaseClosed
	default:
		return types.PhaseIdle
	}
}

func parseBigInt(ns sql.NullString) *big.Int {
	if !ns.Valid || ns.String == "" {
		return new(big.Int)
	}
	n := new(big.Int)
	n.SetString(ns.String, 10)
	return n
}

// nullableHex returns a hex string for use in SQL, or nil if b is empty/nil.
// nil causes COALESCE($n, col) to keep the existing column value unchanged.
func nullableHex(b []byte) interface{} {
	if len(b) == 0 {
		return nil
	}
	return fmt.Sprintf("%x", b)
}

func bigIntStr(n *big.Int) string {
	if n == nil {
		return "0"
	}
	return n.String()
}
