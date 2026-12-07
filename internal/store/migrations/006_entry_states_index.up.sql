-- Migration 006: add a partial index for the expiring query fast path.
-- The /v1/expiring endpoint and CLI expiring command filter on
-- state = 'live' AND live_until_ledger <= cutoff, ordered ascending.

CREATE INDEX IF NOT EXISTS idx_entries_live_expiring
    ON entries (live_until_ledger ASC)
    WHERE state = 'live' AND live_until_ledger IS NOT NULL;

-- Composite index for contract + durability + state filtering used by
-- the entries listing endpoint.
CREATE INDEX IF NOT EXISTS idx_entries_contract_durability_state
    ON entries (contract_id, durability, state);
