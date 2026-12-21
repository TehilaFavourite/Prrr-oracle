package store

import (
	"fmt"

	"github.com/prrr/pkg/types"
)

// RegisterValidator ensures a validator exists in the DB without incrementing counters.
func (s *Store) RegisterValidator(address string) error {
	_, err := s.db.Exec(`
		INSERT INTO validators(address) VALUES($1)
		ON CONFLICT(address) DO NOTHING`,
		address)
	return err
}

func (s *Store) UpsertValidator(address string) error {
	_, err := s.db.Exec(`
		INSERT INTO validators(address) VALUES($1)
		ON CONFLICT(address) DO UPDATE SET
			epochs_served = validators.epochs_served + 1,
			updated_at    = (EXTRACT(EPOCH FROM NOW()))::BIGINT`,
		address)
	return err
}

func (s *Store) IncrementValidatorPunishments(address string) error {
	_, err := s.db.Exec(`
		UPDATE validators SET punishments=punishments+1, updated_at=(EXTRACT(EPOCH FROM NOW()))::BIGINT
		WHERE address=$1`, address)
	return err
}

func (s *Store) ListValidators() ([]*types.ValidatorRecord, error) {
	rows, err := s.db.Query(`
		SELECT address, epochs_served, punishments, status
		FROM validators ORDER BY epochs_served DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*types.ValidatorRecord
	for rows.Next() {
		var v types.ValidatorRecord
		if err := rows.Scan(&v.Address, &v.EpochsServed, &v.Punishments, &v.Status); err != nil {
			return nil, err
		}
		out = append(out, &v)
	}
	return out, rows.Err()
}

// HasSk returns true if a locally-generated Sk exists for this epoch.
func (s *Store) HasSk(epochId uint64) bool {
	var sk string
	s.db.QueryRow(`SELECT sk FROM epochs WHERE id=$1`, epochId).Scan(&sk)
	return sk != ""
}

// SaveSk persists the revealed Sk to the epoch row before the on-chain call (C2 fix).
func (s *Store) SaveSk(epochId uint64, Sk [32]byte) error {
	_, err := s.db.Exec(`
		INSERT INTO epochs(id, start_block, future_block, phase, sk)
		VALUES($1,0,0,'IDLE',$2)
		ON CONFLICT(id) DO UPDATE SET sk=EXCLUDED.sk`,
		epochId, fmt.Sprintf("%x", Sk[:]))
	return err
}

// HasSubmitted returns true if a local record indicates this epoch was settled.
func (s *Store) HasSubmitted(epochId uint64) bool {
	var submittedAt int64
	s.db.QueryRow(`SELECT COALESCE(submitted_at_block,0) FROM epochs WHERE id=$1`, epochId).Scan(&submittedAt)
	return submittedAt > 0
}
