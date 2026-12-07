package store

import (
	"context"
	"testing"

	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSQLiteEventOrdering verifies that ListEvents returns the lifecycle
// history in ledger order regardless of insertion order.
func TestSQLiteEventOrdering(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	hash := []byte("ordering-key")

	// Insert events out of ledger order.
	events := []*EntryEvent{
		{LedgerKeyHash: hash, LedgerSeq: 300, Event: xdr.EventDeleted},
		{LedgerKeyHash: hash, LedgerSeq: 100, Event: xdr.EventCreated},
		{LedgerKeyHash: hash, LedgerSeq: 200, Event: xdr.EventTTLExtended},
	}
	require.NoError(t, s.AppendEvents(ctx, events))

	got, err := s.ListEvents(ctx, hash)
	require.NoError(t, err)
	require.Len(t, got, 3)

	// Ordered ascending by ledger_seq.
	assert.Equal(t, int64(100), got[0].LedgerSeq)
	assert.Equal(t, xdr.EventCreated, got[0].Event)
	assert.Equal(t, int64(200), got[1].LedgerSeq)
	assert.Equal(t, xdr.EventTTLExtended, got[1].Event)
	assert.Equal(t, int64(300), got[2].LedgerSeq)
	assert.Equal(t, xdr.EventDeleted, got[2].Event)
}

// TestSQLiteStoreEntryIsolation verifies entries from different contracts
// do not leak into each other's queries.
func TestSQLiteStoreEntryIsolation(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	contractA, contractB := "CISOL-A", "CISOL-B"
	entries := []*Entry{
		{LedgerKeyHash: []byte("a1"), ContractID: &contractA, EntryType: "contract_data", KeyXDR: []byte("k"), State: "live", LastModifiedLedger: 1, UpdatedAt: NowUTC()},
		{LedgerKeyHash: []byte("b1"), ContractID: &contractB, EntryType: "contract_data", KeyXDR: []byte("k"), State: "live", LastModifiedLedger: 1, UpdatedAt: NowUTC()},
	}
	require.NoError(t, s.UpsertEntries(ctx, entries))

	onlyA, err := s.ListEntries(ctx, EntryFilter{ContractID: contractA})
	require.NoError(t, err)
	require.Len(t, onlyA, 1)
	assert.Equal(t, contractA, *onlyA[0].ContractID)

	onlyB, err := s.ListEntries(ctx, EntryFilter{ContractID: contractB})
	require.NoError(t, err)
	require.Len(t, onlyB, 1)
	assert.Equal(t, contractB, *onlyB[0].ContractID)
}
