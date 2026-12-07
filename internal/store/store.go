package store

import (
	"context"
	"time"
)

// Store is the database interface used by the ingester, API, and CLI.
// Both the SQLite and Postgres backends implement this interface.
type Store interface {
	// UpsertEntry inserts or updates a single entry row.
	// If an entry with the same ledger_key_hash already exists, its mutable
	// fields (live_until_ledger, last_modified_ledger, state, updated_at) are
	// updated. Immutable fields (contract_id, entry_type, durability, key_xdr,
	// created_ledger) are set only on insert.
	UpsertEntry(ctx context.Context, e *Entry) error

	// UpsertEntries bulk-upserts a slice of entries in a single transaction.
	UpsertEntries(ctx context.Context, entries []*Entry) error

	// GetEntry returns the entry with the given ledger key hash, or
	// ErrNotFound if it does not exist.
	GetEntry(ctx context.Context, ledgerKeyHash []byte) (*Entry, error)

	// ListEntries returns entries matching the given filter, in order.
	ListEntries(ctx context.Context, f EntryFilter) ([]*Entry, error)

	// GetContractSummary returns aggregate statistics for a contract.
	GetContractSummary(ctx context.Context, contractID string) (*ContractSummary, error)

	// AppendEvent appends a lifecycle event to entry_events.
	AppendEvent(ctx context.Context, ev *EntryEvent) error

	// AppendEvents bulk-appends events in a single transaction.
	AppendEvents(ctx context.Context, events []*EntryEvent) error

	// ListEvents returns the lifecycle history for a single entry, ordered by
	// ledger_seq ascending.
	ListEvents(ctx context.Context, ledgerKeyHash []byte) ([]*EntryEvent, error)

	// GetCursor returns the ingestion cursor for the given network.
	// Returns ErrNotFound if no cursor has been set.
	GetCursor(ctx context.Context, network string) (*IngestCursor, error)

	// SetCursor creates or updates the ingestion cursor for the given network.
	SetCursor(ctx context.Context, network string, lastIngestedLedger int64) error

	// UpsertWasmRef records that a contract references a WASM code entry.
	UpsertWasmRef(ctx context.Context, contractID string, wasmHash []byte, firstSeenLedger int64) error

	// GetWasmRefs returns the WASM hashes referenced by a contract.
	GetWasmRefs(ctx context.Context, contractID string) ([]WasmRefRecord, error)

	// GetEntryByHashPrefix finds an entry whose hex ledger key hash starts
	// with the given prefix. Returns ErrNotFound on no match.
	GetEntryByHashPrefix(ctx context.Context, hashPrefix string) (*Entry, error)

	// Close releases any resources held by the store.
	Close() error

	// Ping checks the database connection.
	Ping(ctx context.Context) error

	// Migrate runs all pending schema migrations.
	Migrate(ctx context.Context) error
}

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errNotFound("record not found")

type errNotFound string

func (e errNotFound) Error() string { return string(e) }

// IsNotFound reports whether err is an ErrNotFound sentinel.
func IsNotFound(err error) bool {
	_, ok := err.(errNotFound)
	return ok
}

// NowUTC returns the current UTC time truncated to microseconds, suitable for
// storage in TIMESTAMPTZ columns.
func NowUTC() time.Time {
	return time.Now().UTC().Truncate(time.Microsecond)
}
