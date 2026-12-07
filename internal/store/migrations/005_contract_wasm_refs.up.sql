-- Migration 005: add the contract_wasm_refs table.
-- Tracks which contracts reference which WASM code entries, so the
-- inventory can answer "which contracts use this code" and exports can
-- include code keys per contract.

CREATE TABLE IF NOT EXISTS contract_wasm_refs (
    contract_id   TEXT   NOT NULL,
    wasm_hash     BYTEA  NOT NULL,
    first_seen_ledger BIGINT NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT contract_wasm_refs_pkey PRIMARY KEY (contract_id, wasm_hash)
);

CREATE INDEX IF NOT EXISTS idx_contract_wasm_refs_wasm
    ON contract_wasm_refs (wasm_hash);
