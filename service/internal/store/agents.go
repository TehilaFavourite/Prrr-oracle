package store

import (
	"math/big"

	"github.com/prrr/pkg/types"
)

// RegisterAgent ensures an agent row exists without touching any counters.
// Call on startup so the agent is visible in the explorer immediately.
func (s *Store) RegisterAgent(address string) error {
	_, err := s.db.Exec(`
		INSERT INTO agents(address) VALUES($1)
		ON CONFLICT(address) DO NOTHING`,
		address)
	return err
}

func (s *Store) UpsertAgent(address string) error {
	_, err := s.db.Exec(`
		INSERT INTO agents(address) VALUES($1)
		ON CONFLICT(address) DO UPDATE SET
			reports    = agents.reports + 1,
			updated_at = (EXTRACT(EPOCH FROM NOW()))::BIGINT`,
		address)
	return err
}

func (s *Store) IncrementAgentRmaxWins(address string) error {
	_, err := s.db.Exec(`
		UPDATE agents SET rmax_wins=rmax_wins+1, updated_at=(EXTRACT(EPOCH FROM NOW()))::BIGINT
		WHERE address=$1`, address)
	return err
}

func (s *Store) AddAgentEarned(address string, amount *big.Int) error {
	_, err := s.db.Exec(`
		UPDATE agents
		SET total_earned = (COALESCE(NULLIF(total_earned,''),'0')::NUMERIC + $1::NUMERIC)::TEXT,
		    updated_at   = (EXTRACT(EPOCH FROM NOW()))::BIGINT
		WHERE address = $2`,
		amount.String(), address)
	return err
}

func (s *Store) GetAgent(address string) (*types.Agent, error) {
	var a types.Agent
	var totalEarned string
	err := s.db.QueryRow(`
		SELECT address, rmax_wins, reports, total_earned, status
		FROM agents WHERE address=$1`, address).
		Scan(&a.Address, &a.RmaxWins, &a.Reports, &totalEarned, &a.Status)
	if err != nil {
		return nil, err
	}
	a.TotalEarned = new(big.Int)
	a.TotalEarned.SetString(totalEarned, 10)
	if a.Reports > 0 {
		a.HitRate = float64(a.RmaxWins) / float64(a.Reports) * 100
	}
	return &a, nil
}

func (s *Store) ListAgents(limit, offset int) ([]*types.Agent, error) {
	rows, err := s.db.Query(`
		SELECT address, rmax_wins, reports, total_earned, status
		FROM agents ORDER BY rmax_wins DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*types.Agent
	for rows.Next() {
		var a types.Agent
		var totalEarned string
		if err := rows.Scan(&a.Address, &a.RmaxWins, &a.Reports, &totalEarned, &a.Status); err != nil {
			return nil, err
		}
		a.TotalEarned = new(big.Int)
		a.TotalEarned.SetString(totalEarned, 10)
		if a.Reports > 0 {
			a.HitRate = float64(a.RmaxWins) / float64(a.Reports) * 100
		}
		out = append(out, &a)
	}
	return out, rows.Err()
}

func (s *Store) HasEntered(epochId uint64, address string) bool {
	var count int
	s.db.QueryRow(`SELECT COUNT(*) FROM reports WHERE epoch_id=$1 AND agent=$2`,
		epochId, address).Scan(&count)
	return count > 0
}

func (s *Store) CountTotalReports() int {
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM reports`).Scan(&n)
	return n
}

func (s *Store) CountTotalRmaxOutcomes() int {
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM reports WHERE rank=1 AND score IS NOT NULL`).Scan(&n)
	return n
}
