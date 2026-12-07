// Package store defines the data model and database interface for StateMap.
// It supports both SQLite (single-contract / local mode) and Postgres
// (production / multi-contract mode).
package store

import (
	"time"

	"github.com/statemap/statemap/internal/xdr"
)

// Entry is one row from the entries table: a single contract storage or code
// entry and its current TTL state.
type Entry struct {
	// LedgerKeyHash is the SHA-256 hash of the XDR-serialised LedgerKey.
	// It is the primary key and joins to TTL entries on-chain.
	LedgerKeyHash []byte `db:"ledger_key_hash"`

	// ContractID is the Stellar contract address (C... encoding).
	// NULL for contract code entries.
	ContractID *string `db:"contract_id"`

	// EntryType is 'contract_data' or 'contract_code'.
	EntryType xdr.EntryType `db:"entry_type"`

	// Durability is 'persistent', 'temporary', or 'instance'.
	// NULL for code entries.
	Durability *xdr.Durability `db:"durability"`

	// KeyXDR is the raw XDR bytes of the LedgerKey.
	KeyXDR []byte `db:"key_xdr"`

	// KeyDecoded is a best-effort JSON representation of the ScVal key.
	KeyDecoded []byte `db:"key_decoded"` // JSONB in Postgres, TEXT in SQLite

	// WasmHash is the SHA-256 hash of the WASM code for code entries, or the
	// WASM hash referenced by a contract instance entry.
	WasmHash []byte `db:"wasm_hash"`

	// LiveUntilLedger is the last ledger sequence at which this entry is live.
	// Sourced from the TTL entry. NULL if no TTL entry has been seen yet.
	LiveUntilLedger *int64 `db:"live_until_ledger"`

	// LastModifiedLedger is the ledger sequence of the last write to this entry.
	LastModifiedLedger int64 `db:"last_modified_ledger"`

	// State is the current lifecycle state: 'live', 'archived', or 'deleted'.
	State xdr.EntryState `db:"state"`

	// CreatedLedger is the ledger sequence when this entry was first seen.
	CreatedLedger *int64 `db:"created_ledger"`

	// UpdatedAt is the wall-clock time of the last store write.
	UpdatedAt time.Time `db:"updated_at"`
}

// EntryEvent is one row from the entry_events table: an append-only lifecycle
// log entry.
type EntryEvent struct {
	// ID is an auto-increment primary key (not part of the domain model).
	ID int64 `db:"id"`

	// LedgerKeyHash references entries.ledger_key_hash.
	LedgerKeyHash []byte `db:"ledger_key_hash"`

	// LedgerSeq is the ledger sequence when this event occurred.
	LedgerSeq int64 `db:"ledger_seq"`

	// TxHash is the transaction hash that caused this event. NULL for evictions,
	// which are protocol-driven rather than transaction-driven.
	TxHash []byte `db:"tx_hash"`

	// Event is the lifecycle event type.
	Event xdr.EventType `db:"event"`

	// OldLiveUntil is the liveUntilLedger before this event. NULL if not applicable.
	OldLiveUntil *int64 `db:"old_live_until"`

	// NewLiveUntil is the liveUntilLedger after this event. NULL if not applicable.
	NewLiveUntil *int64 `db:"new_live_until"`
}

// IngestCursor tracks the ingester's progress through the ledger sequence.
type IngestCursor struct {
	// Network identifies which Stellar network this cursor belongs to.
	Network string `db:"network"`

	// LastIngestedLedger is the most recently fully processed ledger sequence.
	LastIngestedLedger int64 `db:"last_ingested_ledger"`

	// UpdatedAt is the wall-clock time of the last cursor update.
	UpdatedAt time.Time `db:"updated_at"`
}

// ContractSummary is a computed view over the entries table for a single
// contract, returned by the /v1/contracts/{id}/summary endpoint.
type ContractSummary struct {
	ContractID string `json:"contract_id"`

	TotalLive       int64 `json:"total_live"`
	TotalArchived   int64 `json:"total_archived"`
	TotalDeleted    int64 `json:"total_deleted"`

	PersistentLive int64 `json:"persistent_live"`
	TemporaryLive  int64 `json:"temporary_live"`
	InstanceLive   int64 `json:"instance_live"`

	// SoonestExpiryLedger is the smallest live_until_ledger among live entries.
	// NULL if there are no live entries with a known TTL.
	SoonestExpiryLedger *int64 `json:"soonest_expiry_ledger,omitempty"`

	// CodeEntryState is the state of the contract's WASM code entry.
	CodeEntryState *xdr.EntryState `json:"code_entry_state,omitempty"`
}

// EntryFilter holds optional filter parameters for entry list queries.
type EntryFilter struct {
	ContractID           string
	Durability           *xdr.Durability
	State                *xdr.EntryState
	ExpiringWithinLedgers *int64
	SortByLiveUntilAsc   bool
	Cursor               string
	Limit                int
}

// HealthStatus is returned by the /v1/health endpoint.
type HealthStatus struct {
	LatestIngestedLedger int64     `json:"latest_ingested_ledger"`
	NetworkLatestLedger  int64     `json:"network_latest_ledger,omitempty"`
	LagLedgers           int64     `json:"lag_ledgers,omitempty"`
	BackfillActive       bool      `json:"backfill_active"`
	BackfillFromLedger   *int64    `json:"backfill_from_ledger,omitempty"`
	UpdatedAt            time.Time `json:"updated_at"`
}
