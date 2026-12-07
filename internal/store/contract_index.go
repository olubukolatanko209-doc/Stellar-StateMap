package store

import (
	"context"
	"fmt"
)

// ContractInfo is a lightweight per-contract index row, used by the
// multi-contract dashboard (M5) and the all-contract mode (M6).
type ContractInfo struct {
	// ContractID is the Stellar contract address (C... encoding).
	ContractID string `json:"contract_id"`
	// EntryCount is the number of live entries.
	EntryCount int64 `json:"entry_count"`
	// ArchivedCount is the number of archived entries.
	ArchivedCount int64 `json:"archived_count"`
	// SoonestExpiryLedger is the earliest live_until_ledger across live entries.
	SoonestExpiryLedger *int64 `json:"soonest_expiry_ledger,omitempty"`
	// FirstSeenLedger is the ledger of the earliest created entry.
	FirstSeenLedger *int64 `json:"first_seen_ledger,omitempty"`
	// LastActivityLedger is the ledger of the most recent change.
	LastActivityLedger *int64 `json:"last_activity_ledger,omitempty"`
}

// ListContracts returns a summary row per indexed contract.
// It is the building block for the multi-contract view.
func ListContracts(ctx context.Context, s Store) ([]*ContractInfo, error) {
	switch impl := s.(type) {
	case *PostgresStore:
		return listContractsPostgres(ctx, impl)
	case *SQLiteStore:
		return listContractsSQLite(ctx, impl)
	default:
		return listContractsGeneric(ctx, s)
	}
}

func listContractsPostgres(ctx context.Context, s *PostgresStore) ([]*ContractInfo, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT contract_id,
		       COUNT(*) FILTER (WHERE state = 'live'),
		       COUNT(*) FILTER (WHERE state = 'archived'),
		       MIN(live_until_ledger) FILTER (WHERE state = 'live'),
		       MIN(created_ledger),
		       MAX(last_modified_ledger)
		FROM entries
		WHERE contract_id IS NOT NULL
		GROUP BY contract_id
		ORDER BY contract_id`)
	if err != nil {
		return nil, fmt.Errorf("store: list contracts postgres: %w", err)
	}
	defer rows.Close()

	var out []*ContractInfo
	for rows.Next() {
		ci := &ContractInfo{}
		if err := rows.Scan(&ci.ContractID, &ci.EntryCount, &ci.ArchivedCount,
			&ci.SoonestExpiryLedger, &ci.FirstSeenLedger, &ci.LastActivityLedger); err != nil {
			return nil, fmt.Errorf("store: scan contract info: %w", err)
		}
		out = append(out, ci)
	}
	return out, rows.Err()
}

func listContractsSQLite(ctx context.Context, s *SQLiteStore) ([]*ContractInfo, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT contract_id,
		       SUM(CASE WHEN state = 'live' THEN 1 ELSE 0 END),
		       SUM(CASE WHEN state = 'archived' THEN 1 ELSE 0 END),
		       MIN(CASE WHEN state = 'live' THEN live_until_ledger END),
		       MIN(created_ledger),
		       MAX(last_modified_ledger)
		FROM entries
		WHERE contract_id IS NOT NULL
		GROUP BY contract_id
		ORDER BY contract_id`)
	if err != nil {
		return nil, fmt.Errorf("store: list contracts sqlite: %w", err)
	}
	defer rows.Close()

	var out []*ContractInfo
	for rows.Next() {
		ci := &ContractInfo{}
		if err := rows.Scan(&ci.ContractID, &ci.EntryCount, &ci.ArchivedCount,
			&ci.SoonestExpiryLedger, &ci.FirstSeenLedger, &ci.LastActivityLedger); err != nil {
			return nil, fmt.Errorf("store: sqlite scan contract info: %w", err)
		}
		out = append(out, ci)
	}
	return out, rows.Err()
}

func listContractsGeneric(_ context.Context, _ Store) ([]*ContractInfo, error) {
	// The generic Store interface cannot enumerate contracts without a
	// contract_id parameter; this path requires Postgres or SQLite.
	return nil, fmt.Errorf("store: contract listing requires the Postgres or SQLite backend")
}
