package store

import (
	"database/sql"
	_ "embed"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var schemaSQL string

// Store wraps a PostgreSQL database with all protocol persistence operations.
type Store struct {
	db *sql.DB
}

// Open connects to the PostgreSQL database at connStr and applies the schema.
// All services share the same database — validator, agent, and explorer all
// see consistent state without cross-process coordination.
func Open(connStr string) (*Store, error) {
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return &Store{db: db}, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// ── indexer_state helpers ─────────────────────────────────────────────────────

func (s *Store) GetLastIndexedBlock() uint64 {
	var val string
	err := s.db.QueryRow(`SELECT value FROM indexer_state WHERE key='last_indexed_block'`).Scan(&val)
	if err != nil {
		return 0
	}
	var n uint64
	fmt.Sscanf(val, "%d", &n)
	return n
}

func (s *Store) GetLastIndexedHash() string {
	var val string
	s.db.QueryRow(`SELECT value FROM indexer_state WHERE key='last_indexed_hash'`).Scan(&val)
	return val
}

// GetIndexerState returns the value for a generic indexer state key.
func (s *Store) GetIndexerState(key string) string {
	var val string
	s.db.QueryRow(`SELECT value FROM indexer_state WHERE key=$1`, key).Scan(&val)
	return val
}

// SetIndexerState upserts a generic key-value pair in indexer_state.
func (s *Store) SetIndexerState(key, value string) {
	s.db.Exec(`INSERT INTO indexer_state(key,value) VALUES($1,$2)
		ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value`, key, value)
}

// WipeForNewContract removes all epoch-derived data and resets the indexed
// block cursor. Called automatically when the contract address changes so the
// indexer re-syncs from the new contract's startBlock.
func (s *Store) WipeForNewContract() error {
	_, err := s.db.Exec(`
		DELETE FROM reports;
		DELETE FROM epochs;
		DELETE FROM agents;
		DELETE FROM validators;
		DELETE FROM indexer_state WHERE key IN ('last_indexed_block','last_indexed_hash');
	`)
	return err
}

// SetIndexedBlock records both the block number and its hash for reorg detection (A1).
func (s *Store) SetIndexedBlock(blockNum uint64, blockHash string) {
	s.db.Exec(`INSERT INTO indexer_state(key,value) VALUES('last_indexed_block',$1)
		ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value`, fmt.Sprint(blockNum))
	s.db.Exec(`INSERT INTO indexer_state(key,value) VALUES('last_indexed_hash',$1)
		ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value`, blockHash)
}
