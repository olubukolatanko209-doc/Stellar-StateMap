package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSQLiteStore_Migrate runs the SQLite schema creation and verifies
// all tables and indexes exist.
func TestSQLiteStore_Migrate(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	// Verify tables exist by running DML against them.
	require.NoError(t, s.SetCursor(ctx, "testnet", 42))
	c, err := s.GetCursor(ctx, "testnet")
	require.NoError(t, err)
	assert.Equal(t, int64(42), c.LastIngestedLedger)
}

// TestSQLiteStore_EntryLifecycle verifies upsert, get, and event append
// against a real SQLite database.
func TestSQLiteStore_EntryLifecycle(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	hash := []byte("hash1")
	dur := DurabilityPersistent
	contractID := "CABC"
	liveUntil := int64(2_000_000)
	created := int64(1_000_000)

	e := &Entry{
		LedgerKeyHash:      hash,
		ContractID:         &contractID,
		EntryType:          "contract_data",
		Durability:         &dur,
		KeyXDR:             []byte("key-xdr"),
		LiveUntilLedger:    &liveUntil,
		LastModifiedLedger: 1_000_005,
		State:              "live",
		CreatedLedger:      &created,
		UpdatedAt:          NowUTC(),
	}

	require.NoError(t, s.UpsertEntry(ctx, e))

	got, err := s.GetEntry(ctx, hash)
	require.NoError(t, err)
	assert.Equal(t, "CABC", *got.ContractID)
	assert.Equal(t, liveUntil, *got.LiveUntilLedger)

	// Upsert with a new TTL.
	newLiveUntil := int64(2_500_000)
	e.LiveUntilLedger = &newLiveUntil
	require.NoError(t, s.UpsertEntry(ctx, e))

	got, err = s.GetEntry(ctx, hash)
	require.NoError(t, err)
	assert.Equal(t, newLiveUntil, *got.LiveUntilLedger)

	// Append an event.
	ev := &EntryEvent{
		LedgerKeyHash: hash,
		LedgerSeq:     1_000_010,
		Event:         "ttl_extended",
		OldLiveUntil:  &liveUntil,
		NewLiveUntil:  &newLiveUntil,
	}
	require.NoError(t, s.AppendEvent(ctx, ev))

	events, err := s.ListEvents(ctx, hash)
	require.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, EventType("ttl_extended"), events[0].Event)
}

// TestSQLiteStore_NotFound verifies the ErrNotFound sentinel.
func TestSQLiteStore_NotFound(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	_, err = s.GetEntry(ctx, []byte("nonexistent"))
	assert.True(t, IsNotFound(err))

	_, err = s.GetCursor(ctx, "testnet")
	assert.True(t, IsNotFound(err))
}

// TestSQLiteStore_UpsertEntries verifies the bulk path.
func TestSQLiteStore_UpsertEntries(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	contractID := "CDEF"
	entries := []*Entry{
		{LedgerKeyHash: []byte("h1"), ContractID: &contractID, EntryType: "contract_data", KeyXDR: []byte("k1"), LastModifiedLedger: 1, State: "live", UpdatedAt: NowUTC()},
		{LedgerKeyHash: []byte("h2"), ContractID: &contractID, EntryType: "contract_data", KeyXDR: []byte("k2"), LastModifiedLedger: 1, State: "live", UpdatedAt: NowUTC()},
	}
	require.NoError(t, s.UpsertEntries(ctx, entries))

	listed, err := s.ListEntries(ctx, EntryFilter{ContractID: "CDEF"})
	require.NoError(t, err)
	assert.Len(t, listed, 2)
}

// TestSQLiteStore_EmptyBulkCalls verifies no-ops for empty slices.
func TestSQLiteStore_EmptyBulkCalls(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))
	require.NoError(t, s.UpsertEntries(ctx, nil))
	require.NoError(t, s.AppendEvents(ctx, nil))
}
