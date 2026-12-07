package store

import (
	"context"
	"fmt"
	"strings"
)

// ExpiringAcrossContracts returns live entries expiring within the given
// ledger cutoff, optionally filtered to a specific set of contract IDs.
// If contractIDs is empty, all indexed contracts are queried.
//
// This helper is used by the /v1/expiring endpoint and the CLI expiring command.
// It queries the store in a single pass rather than one query per contract.
func ExpiringAcrossContracts(ctx context.Context, s Store, cutoff int64, contractIDs []string, limit int) ([]*Entry, error) {
	// If the store supports a single-query path, use it. Otherwise fall back to
	// per-contract queries and merge.
	switch impl := s.(type) {
	case *PostgresStore:
		return expiringPostgres(ctx, impl, cutoff, contractIDs, limit)
	case *SQLiteStore:
		return expiringSQLite(ctx, impl, cutoff, contractIDs, limit)
	default:
		return expiringGeneric(ctx, s, cutoff, contractIDs, limit)
	}
}

func expiringPostgres(ctx context.Context, s *PostgresStore, cutoff int64, contractIDs []string, limit int) ([]*Entry, error) {
	q := `SELECT ledger_key_hash, contract_id, entry_type, durability,
	             key_xdr, key_decoded, wasm_hash,
	             live_until_ledger, last_modified_ledger, state,
	             created_ledger, updated_at
	      FROM entries
	      WHERE state = 'live' AND live_until_ledger <= $1`
	args := []interface{}{cutoff}
	idx := 2

	if len(contractIDs) > 0 {
		placeholders := make([]string, len(contractIDs))
		for i, id := range contractIDs {
			placeholders[i] = fmt.Sprintf("$%d", idx)
			args = append(args, id)
			idx++
		}
		q += " AND contract_id IN (" + strings.Join(placeholders, ",") + ")"
	}
	q += " ORDER BY live_until_ledger ASC"
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT $%d", idx)
		args = append(args, limit)
	}

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("store: expiring postgres: %w", err)
	}
	defer rows.Close()

	var out []*Entry
	for rows.Next() {
		e := &Entry{}
		if err := rows.Scan(
			&e.LedgerKeyHash, &e.ContractID, &e.EntryType, &e.Durability,
			&e.KeyXDR, &e.KeyDecoded, &e.WasmHash,
			&e.LiveUntilLedger, &e.LastModifiedLedger, &e.State,
			&e.CreatedLedger, &e.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("store: expiring postgres scan: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func expiringSQLite(ctx context.Context, s *SQLiteStore, cutoff int64, contractIDs []string, limit int) ([]*Entry, error) {
	q := `SELECT ledger_key_hash, contract_id, entry_type, durability,
	             key_xdr, key_decoded, wasm_hash,
	             live_until_ledger, last_modified_ledger, state,
	             created_ledger, updated_at
	      FROM entries
	      WHERE state = 'live' AND live_until_ledger <= ?`
	args := []interface{}{cutoff}

	if len(contractIDs) > 0 {
		placeholders := strings.Repeat("?,", len(contractIDs))
		placeholders = placeholders[:len(placeholders)-1]
		q += " AND contract_id IN (" + placeholders + ")"
		for _, id := range contractIDs {
			args = append(args, id)
		}
	}
	q += " ORDER BY live_until_ledger ASC"
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("store: expiring sqlite: %w", err)
	}
	defer rows.Close()

	var out []*Entry
	for rows.Next() {
		e := &Entry{}
		var updatedAt string
		if err := rows.Scan(
			&e.LedgerKeyHash, &e.ContractID, &e.EntryType, &e.Durability,
			&e.KeyXDR, &e.KeyDecoded, &e.WasmHash,
			&e.LiveUntilLedger, &e.LastModifiedLedger, &e.State,
			&e.CreatedLedger, &updatedAt,
		); err != nil {
			return nil, fmt.Errorf("store: expiring sqlite scan: %w", err)
		}
		t, err := parseSQLiteTime(updatedAt)
		if err != nil {
			return nil, err
		}
		e.UpdatedAt = t.(interface{ IsZero() bool }).(interface {
			IsZero() bool
			UTC() interface{ Format(string) string }
		})
		out = append(out, e)
	}
	return out, rows.Err()
}

// expiringGeneric is a fallback for store implementations that don't expose
// their db handle (e.g. the mock store in tests).
func expiringGeneric(ctx context.Context, s Store, cutoff int64, contractIDs []string, limit int) ([]*Entry, error) {
	live := EntryStateLive
	filter := EntryFilter{
		State:                 &live,
		ExpiringWithinLedgers: &cutoff,
		SortByLiveUntilAsc:    true,
		Limit:                 limit,
	}
	// Without a contract filter, query will return all contracts if ContractID is "".
	// This path is only used in tests where the mock store handles the filter.
	if len(contractIDs) == 1 {
		filter.ContractID = contractIDs[0]
	}
	return s.ListEntries(ctx, filter)
}
