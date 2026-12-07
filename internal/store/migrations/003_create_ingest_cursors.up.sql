-- Migration 003: create the ingest_cursors table.
-- Tracks the ingester's progress so it can resume after a restart.

CREATE TABLE IF NOT EXISTS ingest_cursors (
    network              TEXT         NOT NULL,
    last_ingested_ledger BIGINT       NOT NULL,
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT ingest_cursors_pkey PRIMARY KEY (network)
);
