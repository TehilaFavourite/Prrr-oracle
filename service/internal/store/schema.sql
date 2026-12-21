CREATE TABLE IF NOT EXISTS epochs (
    id                 BIGINT PRIMARY KEY,
    start_block        BIGINT NOT NULL,
    future_block       BIGINT NOT NULL,
    phase              TEXT NOT NULL DEFAULT 'IDLE',
    report_count       BIGINT NOT NULL DEFAULT 0,
    sk_commitment      TEXT,
    sk                 TEXT,
    qk                 TEXT,
    rank1_agent        TEXT,
    rank2_agent        TEXT,
    rank1_score        TEXT,
    rank2_score        TEXT,
    rank1_reward       TEXT,
    validator_reward   TEXT,
    algo_case          BIGINT,
    challenge_deadline BIGINT,
    fraud_proven       BOOLEAN NOT NULL DEFAULT FALSE,
    submitted_at_block BIGINT,
    created_at         BIGINT NOT NULL DEFAULT (EXTRACT(EPOCH FROM NOW()))::BIGINT
);

CREATE TABLE IF NOT EXISTS reports (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    epoch_id    BIGINT NOT NULL,
    agent       TEXT NOT NULL,
    report_hash TEXT NOT NULL,
    score       TEXT,
    rank        BIGINT,
    block_num   BIGINT NOT NULL,
    reward      TEXT,
    status      TEXT NOT NULL DEFAULT 'entered',
    UNIQUE(epoch_id, report_hash)
);

CREATE TABLE IF NOT EXISTS agents (
    address      TEXT PRIMARY KEY,
    rmax_wins    BIGINT NOT NULL DEFAULT 0,
    reports      BIGINT NOT NULL DEFAULT 0,
    total_earned TEXT NOT NULL DEFAULT '0',
    status       TEXT NOT NULL DEFAULT 'active',
    updated_at   BIGINT NOT NULL DEFAULT (EXTRACT(EPOCH FROM NOW()))::BIGINT
);

CREATE TABLE IF NOT EXISTS validators (
    address       TEXT PRIMARY KEY,
    epochs_served BIGINT NOT NULL DEFAULT 0,
    punishments   BIGINT NOT NULL DEFAULT 0,
    status        TEXT NOT NULL DEFAULT 'active',
    updated_at    BIGINT NOT NULL DEFAULT (EXTRACT(EPOCH FROM NOW()))::BIGINT
);

CREATE TABLE IF NOT EXISTS fraud_challenges (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    epoch_id       BIGINT NOT NULL,
    challenger     TEXT NOT NULL,
    excluded_hash  TEXT NOT NULL,
    excluded_score TEXT,
    rank2_score    TEXT,
    resolved       BOOLEAN NOT NULL DEFAULT FALSE,
    bounty_paid    TEXT,
    created_at     BIGINT NOT NULL DEFAULT (EXTRACT(EPOCH FROM NOW()))::BIGINT
);

CREATE TABLE IF NOT EXISTS indexer_state (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
-- Keys used:
--   last_indexed_block   (uint64 as text)
--   last_indexed_hash    (hex string — for reorg detection, A1 fix)

CREATE INDEX IF NOT EXISTS idx_reports_epoch_id ON reports(epoch_id);
CREATE INDEX IF NOT EXISTS idx_reports_agent     ON reports(agent);
CREATE INDEX IF NOT EXISTS idx_reports_rank      ON reports(rank);
CREATE INDEX IF NOT EXISTS idx_epochs_phase      ON epochs(phase);
CREATE INDEX IF NOT EXISTS idx_fraud_epoch_id    ON fraud_challenges(epoch_id);
