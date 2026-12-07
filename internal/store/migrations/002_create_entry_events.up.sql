-- Migration 002: create the entry_events table.
-- Append-only lifecycle log: one row per event (created, updated, ttl_extended,
-- evicted, restored, deleted).

CREATE TABLE IF NOT EXISTS entry_events (
    id               BIGSERIAL    NOT NULL,
    ledger_key_hash  BYTEA        NOT NULL,
    ledger_seq       BIGINT       NOT NULL,
    tx_hash          BYTEA,
    event            TEXT         NOT NULL
                         CHECK (event IN ('created', 'updated', 'ttl_extended', 'evicted', 'restored', 'deleted')),
    old_live_until   BIGINT,
    new_live_until   BIGINT,

    CONSTRAINT entry_events_pkey PRIMARY KEY (id)
);

-- FK-style index (no actual FK to allow insert ordering flexibility).
CREATE INDEX IF NOT EXISTS idx_entry_events_key_hash
    ON entry_events (ledger_key_hash, ledger_seq);

-- Index for time-ordered history queries.
CREATE INDEX IF NOT EXISTS idx_entry_events_ledger_seq
    ON entry_events (ledger_seq);
