-- Migration 005 down: drop the contract_wasm_refs table.

DROP INDEX IF EXISTS idx_contract_wasm_refs_wasm;
DROP TABLE IF EXISTS contract_wasm_refs;
