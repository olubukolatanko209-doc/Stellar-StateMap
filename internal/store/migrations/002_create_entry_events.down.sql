-- Migration 002 down: drop the entry_events table.

DROP INDEX IF EXISTS idx_entry_events_ledger_seq;
DROP INDEX IF EXISTS idx_entry_events_key_hash;
DROP TABLE IF EXISTS entry_events;
