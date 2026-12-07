package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// SQLiteStore implements Store against a SQLite database file.
// It is intended for single-contract / local development use. For production
// or multi-contract mode, prefer PostgresStore.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore opens (or creates) a SQLite database at the given path and
// returns a SQLiteStore. Call Migrate before first use.
func NewSQLiteStore(path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("store: open sqlite: %w", err)
	}
	// SQLite supports only one writer at a time.
	db.SetMaxOpenConns(1)
	return &SQLiteStore{db: db}, nil
}

// Ping checks the database connection.
func (s *SQLiteStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Close releases the database connection.
func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// Migrate applies the schema using SQLite-compatible DDL.
// SQLite does not support BYTEA, JSONB, TIMESTAMPTZ, or BIGSERIAL; this
// method rewrites the Postgres-flavoured migration SQL before execution.
func (s *SQLiteStore) Migrate(_ context.Context) error {
	ddl := sqliteDDL()
	_, err := s.db.Exec(ddl)
	if err != nil {
		return fmt.Errorf("store: sqlite migrate: %w", err)
	}
	return nil
}

// sqliteDDL returns the SQLite-compatible schema DDL.
func sqliteDDL() string {
	return strings.Join([]string{
		`CREATE TABLE IF NOT EXISTS entries (
			ledger_key_hash      BLOB     NOT NULL PRIMARY KEY,
			contract_id          TEXT,
			entry_type           TEXT     NOT NULL,
			durability           TEXT,
			key_xdr              BLOB     NOT NULL,
			key_decoded          TEXT,
			wasm_hash            BLOB,
			live_until_ledger    INTEGER,
			last_modified_ledger INTEGER  NOT NULL,
			state                TEXT     NOT NULL,
			created_ledger       INTEGER,
			updated_at           TEXT     NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_entries_contract_live_until ON entries (contract_id, live_until_ledger)`,
		`CREATE INDEX IF NOT EXISTS idx_entries_live_until ON entries (live_until_ledger) WHERE state = 'live'`,
		`CREATE INDEX IF NOT EXISTS idx_entries_state ON entries (state)`,
		`CREATE TABLE IF NOT EXISTS entry_events (
			id               INTEGER  NOT NULL PRIMARY KEY AUTOINCREMENT,
			ledger_key_hash  BLOB     NOT NULL,
			ledger_seq       INTEGER  NOT NULL,
			tx_hash          BLOB,
			event            TEXT     NOT NULL,
			old_live_until   INTEGER,
			new_live_until   INTEGER
		)`,
		`CREATE INDEX IF NOT EXISTS idx_entry_events_key_hash ON entry_events (ledger_key_hash, ledger_seq)`,
		`CREATE INDEX IF NOT EXISTS idx_entry_events_ledger_seq ON entry_events (ledger_seq)`,
		`CREATE TABLE IF NOT EXISTS ingest_cursors (
			network              TEXT     NOT NULL PRIMARY KEY,
			last_ingested_ledger INTEGER  NOT NULL,
			updated_at           TEXT     NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS contract_wasm_refs (
			contract_id         TEXT    NOT NULL,
			wasm_hash           BLOB    NOT NULL,
			first_seen_ledger   INTEGER NOT NULL,
			updated_at          TEXT    NOT NULL,
			PRIMARY KEY (contract_id, wasm_hash)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_contract_wasm_refs_wasm ON contract_wasm_refs (wasm_hash)`,
		`CREATE INDEX IF NOT EXISTS idx_entries_live_expiring ON entries (live_until_ledger ASC) WHERE state = 'live' AND live_until_ledger IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_entries_contract_durability_state ON entries (contract_id, durability, state)`,
	}, ";\n")
}

// UpsertEntry inserts or updates a single entry row.
func (s *SQLiteStore) UpsertEntry(ctx context.Context, e *Entry) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO entries (
			ledger_key_hash, contract_id, entry_type, durability,
			key_xdr, key_decoded, wasm_hash,
			live_until_ledger, last_modified_ledger, state,
			created_ledger, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT (ledger_key_hash) DO UPDATE SET
			live_until_ledger    = excluded.live_until_ledger,
			last_modified_ledger = excluded.last_modified_ledger,
			state                = excluded.state,
			wasm_hash            = COALESCE(excluded.wasm_hash, entries.wasm_hash),
			key_decoded          = COALESCE(excluded.key_decoded, entries.key_decoded),
			updated_at           = excluded.updated_at`,
		e.LedgerKeyHash, e.ContractID, e.EntryType, e.Durability,
		e.KeyXDR, e.KeyDecoded, e.WasmHash,
		e.LiveUntilLedger, e.LastModifiedLedger, e.State,
		e.CreatedLedger, e.UpdatedAt.Format("2006-01-02T15:04:05.999999Z"),
	)
	if err != nil {
		return fmt.Errorf("store: sqlite upsert entry: %w", err)
	}
	return nil
}

// UpsertEntries bulk-upserts entries in a single transaction.
func (s *SQLiteStore) UpsertEntries(ctx context.Context, entries []*Entry) error {
	if len(entries) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: sqlite begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO entries (
			ledger_key_hash, contract_id, entry_type, durability,
			key_xdr, key_decoded, wasm_hash,
			live_until_ledger, last_modified_ledger, state,
			created_ledger, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT (ledger_key_hash) DO UPDATE SET
			live_until_ledger    = excluded.live_until_ledger,
			last_modified_ledger = excluded.last_modified_ledger,
			state                = excluded.state,
			wasm_hash            = COALESCE(excluded.wasm_hash, entries.wasm_hash),
			key_decoded          = COALESCE(excluded.key_decoded, entries.key_decoded),
			updated_at           = excluded.updated_at`)
	if err != nil {
		return fmt.Errorf("store: sqlite prepare upsert: %w", err)
	}
	defer stmt.Close()

	for _, e := range entries {
		_, err := stmt.ExecContext(ctx,
			e.LedgerKeyHash, e.ContractID, e.EntryType, e.Durability,
			e.KeyXDR, e.KeyDecoded, e.WasmHash,
			e.LiveUntilLedger, e.LastModifiedLedger, e.State,
			e.CreatedLedger, e.UpdatedAt.Format("2006-01-02T15:04:05.999999Z"),
		)
		if err != nil {
			return fmt.Errorf("store: sqlite upsert entry batch: %w", err)
		}
	}
	return tx.Commit()
}

// GetEntry returns the entry with the given ledger key hash.
func (s *SQLiteStore) GetEntry(ctx context.Context, ledgerKeyHash []byte) (*Entry, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT ledger_key_hash, contract_id, entry_type, durability,
		       key_xdr, key_decoded, wasm_hash,
		       live_until_ledger, last_modified_ledger, state,
		       created_ledger, updated_at
		FROM entries WHERE ledger_key_hash = ?`, ledgerKeyHash)

	e := &Entry{}
	var updatedAt string
	err := row.Scan(
		&e.LedgerKeyHash, &e.ContractID, &e.EntryType, &e.Durability,
		&e.KeyXDR, &e.KeyDecoded, &e.WasmHash,
		&e.LiveUntilLedger, &e.LastModifiedLedger, &e.State,
		&e.CreatedLedger, &updatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: sqlite get entry: %w", err)
	}
	e.UpdatedAt, err = parseSQLiteTime(updatedAt)
	if err != nil {
		return nil, err
	}
	return e, nil
}

// ListEntries returns entries matching the filter.
func (s *SQLiteStore) ListEntries(ctx context.Context, f EntryFilter) ([]*Entry, error) {
	q := `SELECT ledger_key_hash, contract_id, entry_type, durability,
	             key_xdr, key_decoded, wasm_hash,
	             live_until_ledger, last_modified_ledger, state,
	             created_ledger, updated_at
	      FROM entries WHERE contract_id = ?`
	args := []interface{}{f.ContractID}

	if f.Durability != nil {
		q += " AND durability = ?"
		args = append(args, *f.Durability)
	}
	if f.State != nil {
		q += " AND state = ?"
		args = append(args, *f.State)
	}
	if f.ExpiringWithinLedgers != nil {
		q += " AND live_until_ledger <= ?"
		args = append(args, *f.ExpiringWithinLedgers)
	}
	if f.SortByLiveUntilAsc {
		q += " ORDER BY live_until_ledger ASC"
	}
	if f.Limit > 0 {
		q += " LIMIT ?"
		args = append(args, f.Limit)
	}

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("store: sqlite list entries: %w", err)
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
			return nil, fmt.Errorf("store: sqlite scan entry: %w", err)
		}
		e.UpdatedAt, err = parseSQLiteTime(updatedAt)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// GetContractSummary returns aggregate statistics for a contract.
func (s *SQLiteStore) GetContractSummary(ctx context.Context, contractID string) (*ContractSummary, error) {
	sum := &ContractSummary{ContractID: contractID}
	err := s.db.QueryRowContext(ctx, `
		SELECT
			SUM(CASE WHEN state = 'live' THEN 1 ELSE 0 END),
			SUM(CASE WHEN state = 'archived' THEN 1 ELSE 0 END),
			SUM(CASE WHEN state = 'deleted' THEN 1 ELSE 0 END),
			SUM(CASE WHEN state = 'live' AND durability = 'persistent' THEN 1 ELSE 0 END),
			SUM(CASE WHEN state = 'live' AND durability = 'temporary' THEN 1 ELSE 0 END),
			SUM(CASE WHEN state = 'live' AND durability = 'instance' THEN 1 ELSE 0 END),
			MIN(CASE WHEN state = 'live' THEN live_until_ledger END)
		FROM entries WHERE contract_id = ?`, contractID,
	).Scan(
		&sum.TotalLive, &sum.TotalArchived, &sum.TotalDeleted,
		&sum.PersistentLive, &sum.TemporaryLive, &sum.InstanceLive,
		&sum.SoonestExpiryLedger,
	)
	if err != nil {
		return nil, fmt.Errorf("store: sqlite contract summary: %w", err)
	}
	return sum, nil
}

// AppendEvent appends a single lifecycle event.
func (s *SQLiteStore) AppendEvent(ctx context.Context, ev *EntryEvent) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO entry_events (ledger_key_hash, ledger_seq, tx_hash, event, old_live_until, new_live_until)
		VALUES (?,?,?,?,?,?)`,
		ev.LedgerKeyHash, ev.LedgerSeq, ev.TxHash, ev.Event, ev.OldLiveUntil, ev.NewLiveUntil,
	)
	if err != nil {
		return fmt.Errorf("store: sqlite append event: %w", err)
	}
	return nil
}

// AppendEvents bulk-appends events in a single transaction.
func (s *SQLiteStore) AppendEvents(ctx context.Context, events []*EntryEvent) error {
	if len(events) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: sqlite begin events tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO entry_events (ledger_key_hash, ledger_seq, tx_hash, event, old_live_until, new_live_until)
		VALUES (?,?,?,?,?,?)`)
	if err != nil {
		return fmt.Errorf("store: sqlite prepare events: %w", err)
	}
	defer stmt.Close()

	for _, ev := range events {
		if _, err := stmt.ExecContext(ctx,
			ev.LedgerKeyHash, ev.LedgerSeq, ev.TxHash, ev.Event, ev.OldLiveUntil, ev.NewLiveUntil,
		); err != nil {
			return fmt.Errorf("store: sqlite insert event: %w", err)
		}
	}
	return tx.Commit()
}

// ListEvents returns the lifecycle history for a single entry.
func (s *SQLiteStore) ListEvents(ctx context.Context, ledgerKeyHash []byte) ([]*EntryEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, ledger_key_hash, ledger_seq, tx_hash, event, old_live_until, new_live_until
		FROM entry_events WHERE ledger_key_hash = ?
		ORDER BY ledger_seq ASC`, ledgerKeyHash)
	if err != nil {
		return nil, fmt.Errorf("store: sqlite list events: %w", err)
	}
	defer rows.Close()

	var out []*EntryEvent
	for rows.Next() {
		ev := &EntryEvent{}
		if err := rows.Scan(&ev.ID, &ev.LedgerKeyHash, &ev.LedgerSeq, &ev.TxHash,
			&ev.Event, &ev.OldLiveUntil, &ev.NewLiveUntil); err != nil {
			return nil, fmt.Errorf("store: sqlite scan event: %w", err)
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// GetCursor returns the ingestion cursor for the given network.
func (s *SQLiteStore) GetCursor(ctx context.Context, network string) (*IngestCursor, error) {
	c := &IngestCursor{}
	var updatedAt string
	err := s.db.QueryRowContext(ctx, `
		SELECT network, last_ingested_ledger, updated_at
		FROM ingest_cursors WHERE network = ?`, network,
	).Scan(&c.Network, &c.LastIngestedLedger, &updatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: sqlite get cursor: %w", err)
	}
	c.UpdatedAt, err = parseSQLiteTime(updatedAt)
	return c, err
}

// SetCursor creates or updates the ingestion cursor.
func (s *SQLiteStore) SetCursor(ctx context.Context, network string, lastIngestedLedger int64) error {
	now := NowUTC().Format("2006-01-02T15:04:05.999999Z")
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO ingest_cursors (network, last_ingested_ledger, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT (network) DO UPDATE SET
			last_ingested_ledger = excluded.last_ingested_ledger,
			updated_at           = excluded.updated_at`,
		network, lastIngestedLedger, now,
	)
	if err != nil {
		return fmt.Errorf("store: sqlite set cursor: %w", err)
	}
	return nil
}

// parseSQLiteTime parses a time string stored by SQLiteStore.
func parseSQLiteTime(s string) (t interface{ IsZero() bool }, err error) {
	// Accept ISO-8601 with or without sub-seconds.
	formats := []string{
		"2006-01-02T15:04:05.999999Z",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05.999999+00:00",
		"2006-01-02 15:04:05+00:00",
	}
	for _, f := range formats {
		if tt, perr := parseTimeLayout(f, s); perr == nil {
			return tt, nil
		}
	}
	return nil, fmt.Errorf("store: sqlite parse time %q", s)
}

// UpsertWasmRef records that a contract references a WASM code entry.
func (s *SQLiteStore) UpsertWasmRef(ctx context.Context, contractID string, wasmHash []byte, firstSeenLedger int64) error {
	now := NowUTC().Format("2006-01-02T15:04:05.999999Z")
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO contract_wasm_refs (contract_id, wasm_hash, first_seen_ledger, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (contract_id, wasm_hash) DO NOTHING`,
		contractID, wasmHash, firstSeenLedger, now,
	)
	if err != nil {
		return fmt.Errorf("store: sqlite upsert wasm ref: %w", err)
	}
	return nil
}
