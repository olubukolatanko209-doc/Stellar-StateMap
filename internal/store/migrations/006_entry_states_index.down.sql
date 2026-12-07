-- Migration 006 down: drop the new indexes.

DROP INDEX IF EXISTS idx_entries_contract_durability_state;
DROP INDEX IF EXISTS idx_entries_live_expiring;
