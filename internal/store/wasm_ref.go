package store

import (
	"context"
	"database/sql"
	"fmt"
)

// WasmRefRecord is one row of the contract_wasm_refs table.
type WasmRefRecord struct {
	ContractID      string `json:"contract_id"`
	WasmHash        []byte `json:"wasm_hash"`
	FirstSeenLedger int64  `json:"first_seen_ledger"`
}

// GetWasmRefs returns the WASM hashes referenced by a contract (Postgres).
func (s *PostgresStore) GetWasmRefs(ctx context.Context, contractID string) ([]*WasmRefRecord, error) {
	return getWasmRefsDB(ctx, s.db, "postgres", contractID)
}

// GetWasmRefs returns the WASM hashes referenced by a contract (SQLite).
func (s *SQLiteStore) GetWasmRefs(ctx context.Context, contractID string) ([]*WasmRefRecord, error) {
	return getWasmRefsDB(ctx, s.db, "sqlite", contractID)
}

func getWasmRefsDB(ctx context.Context, db *sql.DB, flavor, contractID string) ([]*WasmRefRecord, error) {
	// Postgres uses $N placeholders; SQLite uses ?.
	placeholder := "?"
	if flavor == "postgres" {
		placeholder = "$1"
	}
	rows, err := db.QueryContext(ctx, `
		SELECT contract_id, wasm_hash, first_seen_ledger
		FROM contract_wasm_refs
		WHERE contract_id = `+placeholder+`
		ORDER BY first_seen_ledger ASC`, contractID)
	if err != nil {
		return nil, fmt.Errorf("store(%s): get wasm refs: %w", flavor, err)
	}
	defer rows.Close()

	var out []*WasmRefRecord
	for rows.Next() {
		rec := &WasmRefRecord{}
		if err := rows.Scan(&rec.ContractID, &rec.WasmHash, &rec.FirstSeenLedger); err != nil {
			return nil, fmt.Errorf("store(%s): scan wasm ref: %w", flavor, err)
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// GetEntryByHashPrefix finds an entry by hex hash prefix (Postgres).
func (s *PostgresStore) GetEntryByHashPrefix(ctx context.Context, hashPrefix string) (*Entry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT ledger_key_hash, contract_id, entry_type, durability,
		       key_xdr, key_decoded, wasm_hash,
		       live_until_ledger, last_modified_ledger, state,
		       created_ledger, updated_at
		FROM entries
		WHERE encode(ledger_key_hash, 'hex') LIKE $1 || '%'
		LIMIT 1`, hashPrefix)
	if err != nil {
		return nil, fmt.Errorf("store: postgres prefix lookup: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, ErrNotFound
	}
	e := &Entry{}
	if err := rows.Scan(
		&e.LedgerKeyHash, &e.ContractID, &e.EntryType, &e.Durability,
		&e.KeyXDR, &e.KeyDecoded, &e.WasmHash,
		&e.LiveUntilLedger, &e.LastModifiedLedger, &e.State,
		&e.CreatedLedger, &e.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("store: postgres prefix scan: %w", err)
	}
	return e, nil
}

// GetEntryByHashPrefix finds an entry by hex hash prefix (SQLite).
func (s *SQLiteStore) GetEntryByHashPrefix(ctx context.Context, hashPrefix string) (*Entry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT ledger_key_hash, contract_id, entry_type, durability,
		       key_xdr, key_decoded, wasm_hash,
		       live_until_ledger, last_modified_ledger, state,
		       created_ledger, updated_at
		FROM entries
		WHERE lower(hex(ledger_key_hash)) LIKE lower(?) || '%'
		LIMIT 1`, hashPrefix)
	if err != nil {
		return nil, fmt.Errorf("store: sqlite prefix lookup: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		return nil, ErrNotFound
	}
	e := &Entry{}
	var updatedAt string
	if err := rows.Scan(
		&e.LedgerKeyHash, &e.ContractID, &e.EntryType, &e.Durability,
		&e.KeyXDR, &e.KeyDecoded, &e.WasmHash,
		&e.LiveUntilLedger, &e.LastModifiedLedger, &e.State,
		&e.CreatedLedger, &updatedAt,
	); err != nil {
		return nil, fmt.Errorf("store: sqlite prefix scan: %w", err)
	}
	return e, nil
}
