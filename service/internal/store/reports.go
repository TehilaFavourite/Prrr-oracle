package store

import (
	"database/sql"
	"math/big"

	"github.com/prrr/pkg/types"
)

func (s *Store) InsertReport(r *types.Report) error {
	_, err := s.db.Exec(`
		INSERT INTO reports(epoch_id, agent, report_hash, block_num, status)
		VALUES($1,$2,$3,$4,$5)
		ON CONFLICT(epoch_id, report_hash) DO NOTHING`,
		r.EpochID, r.Agent, r.ReportHash, r.Block, r.Status)
	return err
}

func (s *Store) SetReportScore(epochId uint64, reportHash string, score *big.Int, rank int) error {
	_, err := s.db.Exec(`
		UPDATE reports SET score=$1, rank=$2, status=$3
		WHERE epoch_id=$4 AND report_hash=$5`,
		score.String(), rank, rankStatus(rank), epochId, reportHash)
	return err
}

func (s *Store) SetReportReward(epochId uint64, reportHash string, reward *big.Int) error {
	_, err := s.db.Exec(`
		UPDATE reports SET reward=$1 WHERE epoch_id=$2 AND report_hash=$3`,
		reward.String(), epochId, reportHash)
	return err
}

func (s *Store) SetReportStatus(epochId uint64, reportHash, status string) error {
	_, err := s.db.Exec(`
		UPDATE reports SET status=$1 WHERE epoch_id=$2 AND report_hash=$3`,
		status, epochId, reportHash)
	return err
}

func (s *Store) GetReportsByEpoch(epochId uint64) ([]*types.Report, error) {
	rows, err := s.db.Query(`
		SELECT epoch_id, agent, report_hash, score, rank, block_num, reward, status
		FROM reports WHERE epoch_id=$1 ORDER BY rank ASC, block_num ASC`,
		epochId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReports(rows)
}

func (s *Store) GetReportsByAgent(agent string, limit, offset int) ([]*types.Report, error) {
	rows, err := s.db.Query(`
		SELECT epoch_id, agent, report_hash, score, rank, block_num, reward, status
		FROM reports WHERE agent=$1 ORDER BY epoch_id DESC LIMIT $2 OFFSET $3`,
		agent, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReports(rows)
}

func (s *Store) ListReports(limit, offset int) ([]*types.Report, error) {
	rows, err := s.db.Query(`
		SELECT epoch_id, agent, report_hash, score, rank, block_num, reward, status
		FROM reports ORDER BY epoch_id DESC, rank ASC LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReports(rows)
}

func scanReports(rows *sql.Rows) ([]*types.Report, error) {
	var out []*types.Report
	for rows.Next() {
		var r types.Report
		var score, reward sql.NullString
		var rank sql.NullInt64
		if err := rows.Scan(
			&r.EpochID, &r.Agent, &r.ReportHash,
			&score, &rank,
			&r.Block, &reward, &r.Status,
		); err != nil {
			return nil, err
		}
		r.Score = parseBigInt(score)
		r.Reward = parseBigInt(reward)
		if rank.Valid {
			r.Rank = int(rank.Int64)
		}
		out = append(out, &r)
	}
	return out, rows.Err()
}

func rankStatus(rank int) string {
	switch rank {
	case 1:
		return "rank1"
	case 2:
		return "rank2"
	default:
		return "excluded"
	}
}
