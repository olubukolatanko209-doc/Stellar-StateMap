-- Migration 001 down: drop the entries table and its indexes.

DROP INDEX IF EXISTS idx_entries_state;
DROP INDEX IF EXISTS idx_entries_live_until;
DROP INDEX IF EXISTS idx_entries_contract_live_until;
DROP TABLE IF EXISTS entries;
