-- Migration 004: SQLite compatibility shims.
-- This migration is a no-op on Postgres. On SQLite, some column types from
-- migrations 001-003 are stored differently (BYTEA → BLOB, JSONB → TEXT,
-- TIMESTAMPTZ → TEXT, BIGSERIAL → INTEGER PRIMARY KEY AUTOINCREMENT).
-- SQLite migrations are managed by the sqlite.go driver, which rewrites
-- CREATE TABLE statements before executing them. This file documents the
-- differences and is kept for auditability.

-- No DDL changes needed here; see internal/store/sqlite/migrate.go for the
-- type-rewriting logic.

SELECT 1; -- placeholder to satisfy the migration runner
