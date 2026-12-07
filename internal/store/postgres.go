package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// PostgresStore implements Store against a Postgres database.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore opens a Postgres connection and returns a PostgresStore.
// Call Migrate to apply pending schema migrations before first use.
func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("store: open postgres: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	return &PostgresStore{db: db}, nil
}

// Ping checks the database connection.
func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Close releases the database connection pool.
func (s *PostgresStore) Close() error {
	return s.db.Close()
}

// Migrate runs all pending schema migrations using golang-migrate.
func (s *PostgresStore) Migrate(ctx context.Context) error {
	src, err := iofs.New(migrationFS, "migrations")
	if err != nil {
		return fmt.Errorf("store: migration source: %w", err)
	}
	driver, err := postgres.WithInstance(s.db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("store: migration driver: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "postgres", driver)
	if err != nil {
		return fmt.Errorf("store: migrate new: %w", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("store: migrate up: %w", err)
	}
	return nil
}

// UpsertEntry inserts or updates a single entry row.
func (s *PostgresStore) UpsertEntry(ctx context.Context, e *Entry) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO entries (
			ledger_key_hash, contract_id, entry_type, durability,
			key_xdr, key_decoded, wasm_hash,
			live_until_ledger, last_modified_ledger, state,
			created_ledger, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (ledger_key_hash) DO UPDATE SET
			live_until_ledger    = EXCLUDED.live_until_ledger,
			last_modified_ledger = EXCLUDED.last_modified_ledger,
			state                = EXCLUDED.state,
			wasm_hash            = COALESCE(EXCLUDED.wasm_hash, entries.wasm_hash),
			key_decoded          = COALESCE(EXCLUDED.key_decoded, entries.key_decoded),
			updated_at           = EXCLUDED.updated_at`,
		e.LedgerKeyHash, e.ContractID, e.EntryType, e.Durability,
		e.KeyXDR, e.KeyDecoded, e.WasmHash,
		e.LiveUntilLedger, e.LastModifiedLedger, e.State,
		e.CreatedLedger, e.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("store: upsert entry: %w", err)
	}
	return nil
}

// UpsertEntries bulk-upserts entries in a single transaction.
func (s *PostgresStore) UpsertEntries(ctx context.Context, entries []*Entry) error {
	if len(entries) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO entries (
			ledger_key_hash, contract_id, entry_type, durability,
			key_xdr, key_decoded, wasm_hash,
			live_until_ledger, last_modified_ledger, state,
			created_ledger, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (ledger_key_hash) DO UPDATE SET
			live_until_ledger    = EXCLUDED.live_until_ledger,
			last_modified_ledger = EXCLUDED.last_modified_ledger,
			state                = EXCLUDED.state,
			wasm_hash            = COALESCE(EXCLUDED.wasm_hash, entries.wasm_hash),
			key_decoded          = COALESCE(EXCLUDED.key_decoded, entries.key_decoded),
			updated_at           = EXCLUDED.updated_at`)
	if err != nil {
		return fmt.Errorf("store: prepare upsert: %w", err)
	}
	defer stmt.Close()

	for _, e := range entries {
		_, err := stmt.ExecContext(ctx,
			e.LedgerKeyHash, e.ContractID, e.EntryType, e.Durability,
			e.KeyXDR, e.KeyDecoded, e.WasmHash,
			e.LiveUntilLedger, e.LastModifiedLedger, e.State,
			e.CreatedLedger, e.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("store: upsert entry in batch: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit upsert batch: %w", err)
	}
	return nil
}

// GetEntry returns the entry with the given ledger key hash.
func (s *PostgresStore) GetEntry(ctx context.Context, ledgerKeyHash []byte) (*Entry, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT ledger_key_hash, contract_id, entry_type, durability,
		       key_xdr, key_decoded, wasm_hash,
		       live_until_ledger, last_modified_ledger, state,
		       created_ledger, updated_at
		FROM entries WHERE ledger_key_hash = $1`, ledgerKeyHash)

	e := &Entry{}
	err := row.Scan(
		&e.LedgerKeyHash, &e.ContractID, &e.EntryType, &e.Durability,
		&e.KeyXDR, &e.KeyDecoded, &e.WasmHash,
		&e.LiveUntilLedger, &e.LastModifiedLedger, &e.State,
		&e.CreatedLedger, &e.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: get entry: %w", err)
	}
	return e, nil
}

// ListEntries returns entries matching the filter.
func (s *PostgresStore) ListEntries(ctx context.Context, f EntryFilter) ([]*Entry, error) {
	q := `SELECT ledger_key_hash, contract_id, entry_type, durability,
	             key_xdr, key_decoded, wasm_hash,
	             live_until_ledger, last_modified_ledger, state,
	             created_ledger, updated_at
	      FROM entries WHERE contract_id = $1`
	args := []interface{}{f.ContractID}
	idx := 2

	if f.Durability != nil {
		q += fmt.Sprintf(" AND durability = $%d", idx)
		args = append(args, *f.Durability)
		idx++
	}
	if f.State != nil {
		q += fmt.Sprintf(" AND state = $%d", idx)
		args = append(args, *f.State)
		idx++
	}
	if f.ExpiringWithinLedgers != nil {
		q += fmt.Sprintf(" AND live_until_ledger <= $%d", idx)
		args = append(args, *f.ExpiringWithinLedgers)
		idx++
	}
	if f.SortByLiveUntilAsc {
		q += " ORDER BY live_until_ledger ASC NULLS LAST"
	}
	if f.Limit > 0 {
		q += fmt.Sprintf(" LIMIT $%d", idx)
		args = append(args, f.Limit)
	}

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("store: list entries: %w", err)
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
			return nil, fmt.Errorf("store: scan entry row: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// GetContractSummary returns aggregate statistics for a contract.
func (s *PostgresStore) GetContractSummary(ctx context.Context, contractID string) (*ContractSummary, error) {
	sum := &ContractSummary{ContractID: contractID}

	err := s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE state = 'live')     AS total_live,
			COUNT(*) FILTER (WHERE state = 'archived') AS total_archived,
			COUNT(*) FILTER (WHERE state = 'deleted')  AS total_deleted,
			COUNT(*) FILTER (WHERE state = 'live' AND durability = 'persistent') AS persistent_live,
			COUNT(*) FILTER (WHERE state = 'live' AND durability = 'temporary')  AS temporary_live,
			COUNT(*) FILTER (WHERE state = 'live' AND durability = 'instance')   AS instance_live,
			MIN(live_until_ledger) FILTER (WHERE state = 'live')                 AS soonest_expiry
		FROM entries WHERE contract_id = $1`, contractID,
	).Scan(
		&sum.TotalLive, &sum.TotalArchived, &sum.TotalDeleted,
		&sum.PersistentLive, &sum.TemporaryLive, &sum.InstanceLive,
		&sum.SoonestExpiryLedger,
	)
	if err != nil {
		return nil, fmt.Errorf("store: contract summary: %w", err)
	}
	return sum, nil
}

// AppendEvent appends a single lifecycle event.
func (s *PostgresStore) AppendEvent(ctx context.Context, ev *EntryEvent) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO entry_events (ledger_key_hash, ledger_seq, tx_hash, event, old_live_until, new_live_until)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		ev.LedgerKeyHash, ev.LedgerSeq, ev.TxHash, ev.Event, ev.OldLiveUntil, ev.NewLiveUntil,
	)
	if err != nil {
		return fmt.Errorf("store: append event: %w", err)
	}
	return nil
}

// AppendEvents bulk-appends events in a single transaction.
func (s *PostgresStore) AppendEvents(ctx context.Context, events []*EntryEvent) error {
	if len(events) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin events tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO entry_events (ledger_key_hash, ledger_seq, tx_hash, event, old_live_until, new_live_until)
		VALUES ($1,$2,$3,$4,$5,$6)`)
	if err != nil {
		return fmt.Errorf("store: prepare events insert: %w", err)
	}
	defer stmt.Close()

	for _, ev := range events {
		if _, err := stmt.ExecContext(ctx,
			ev.LedgerKeyHash, ev.LedgerSeq, ev.TxHash, ev.Event, ev.OldLiveUntil, ev.NewLiveUntil,
		); err != nil {
			return fmt.Errorf("store: insert event: %w", err)
		}
	}
	return tx.Commit()
}

// ListEvents returns the lifecycle history for a single entry.
func (s *PostgresStore) ListEvents(ctx context.Context, ledgerKeyHash []byte) ([]*EntryEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ledger_key_hash, ledger_seq, tx_hash, event, old_live_until, new_live_until
		FROM entry_events WHERE ledger_key_hash = $1
		ORDER BY ledger_seq ASC`, ledgerKeyHash)
	if err != nil {
		return nil, fmt.Errorf("store: list events: %w", err)
	}
	defer rows.Close()

	var out []*EntryEvent
	for rows.Next() {
		ev := &EntryEvent{}
		if err := rows.Scan(&ev.ID, &ev.LedgerKeyHash, &ev.LedgerSeq, &ev.TxHash,
			&ev.Event, &ev.OldLiveUntil, &ev.NewLiveUntil); err != nil {
			return nil, fmt.Errorf("store: scan event row: %w", err)
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// GetCursor returns the ingestion cursor for the given network.
func (s *PostgresStore) GetCursor(ctx context.Context, network string) (*IngestCursor, error) {
	c := &IngestCursor{}
	err := s.db.QueryRowContext(ctx, `
		SELECT network, last_ingested_ledger, updated_at
		FROM ingest_cursors WHERE network = $1`, network,
	).Scan(&c.Network, &c.LastIngestedLedger, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: get cursor: %w", err)
	}
	return c, nil
}

// SetCursor creates or updates the ingestion cursor.
func (s *PostgresStore) SetCursor(ctx context.Context, network string, lastIngestedLedger int64) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO ingest_cursors (network, last_ingested_ledger, updated_at)
		VALUES ($1, $2, now())
		ON CONFLICT (network) DO UPDATE SET
			last_ingested_ledger = EXCLUDED.last_ingested_ledger,
			updated_at           = EXCLUDED.updated_at`,
		network, lastIngestedLedger,
	)
	if err != nil {
		return fmt.Errorf("store: set cursor: %w", err)
	}
	return nil
}

// UpsertWasmRef records that a contract references a WASM code entry.
func (s *PostgresStore) UpsertWasmRef(ctx context.Context, contractID string, wasmHash []byte, firstSeenLedger int64) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO contract_wasm_refs (contract_id, wasm_hash, first_seen_ledger, updated_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (contract_id, wasm_hash) DO NOTHING`,
		contractID, wasmHash, firstSeenLedger,
	)
	if err != nil {
		return fmt.Errorf("store: upsert wasm ref: %w", err)
	}
	return nil
}
