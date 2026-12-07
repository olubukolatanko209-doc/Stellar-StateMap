-- Migration 001: create the entries table.
-- One row per live, archived, or deleted contract storage or code entry.

CREATE TABLE IF NOT EXISTS entries (
    ledger_key_hash      BYTEA        NOT NULL,
    contract_id          TEXT,
    entry_type           TEXT         NOT NULL CHECK (entry_type IN ('contract_data', 'contract_code')),
    durability           TEXT                  CHECK (durability IN ('persistent', 'temporary', 'instance')),
    key_xdr              BYTEA        NOT NULL,
    key_decoded          JSONB,
    wasm_hash            BYTEA,
    live_until_ledger    BIGINT,
    last_modified_ledger BIGINT       NOT NULL,
    state                TEXT         NOT NULL CHECK (state IN ('live', 'archived', 'deleted')),
    created_ledger       BIGINT,
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT entries_pkey PRIMARY KEY (ledger_key_hash)
);

-- Index for contract inventory and expiry queries.
CREATE INDEX IF NOT EXISTS idx_entries_contract_live_until
    ON entries (contract_id, live_until_ledger);

-- Index for expiry-across-contracts queries.
CREATE INDEX IF NOT EXISTS idx_entries_live_until
    ON entries (live_until_ledger)
    WHERE state = 'live';

-- Index for state-filtered scans.
CREATE INDEX IF NOT EXISTS idx_entries_state
    ON entries (state);
