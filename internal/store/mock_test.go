package store

import (
	"context"
	"testing"
	"time"

	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr64(v int64) *int64 { return &v }
func ptrStr(s string) *string { return &s }
func ptrDur(d xdr.Durability) *xdr.Durability { return &d }

func makeEntry(contractID string, state xdr.EntryState, liveUntil int64) *Entry {
	hash := xdr.HashBytesSlice([]byte(contractID + string(state)))
	return &Entry{
		LedgerKeyHash:      hash,
		ContractID:         ptrStr(contractID),
		EntryType:          xdr.EntryTypeContractData,
		Durability:         ptrDur(xdr.DurabilityPersistent),
		KeyXDR:             []byte(contractID + string(state)),
		LiveUntilLedger:    ptr64(liveUntil),
		LastModifiedLedger: 1000,
		State:              state,
		CreatedLedger:      ptr64(999),
		UpdatedAt:          time.Now(),
	}
}

func TestMockStore_UpsertAndGet(t *testing.T) {
	m := NewMockStore()
	e := makeEntry("CABC", xdr.EntryStateLive, 2_000_000)

	require.NoError(t, m.UpsertEntry(context.Background(), e))

	got, err := m.GetEntry(context.Background(), e.LedgerKeyHash)
	require.NoError(t, err)
	assert.Equal(t, e.LedgerKeyHash, got.LedgerKeyHash)
}

func TestMockStore_GetNotFound(t *testing.T) {
	m := NewMockStore()
	_, err := m.GetEntry(context.Background(), []byte("nonexistent"))
	assert.True(t, IsNotFound(err))
}

func TestMockStore_ListEntries_filterByContract(t *testing.T) {
	m := NewMockStore()
	require.NoError(t, m.UpsertEntry(context.Background(), makeEntry("CABC", xdr.EntryStateLive, 2_000_000)))
	require.NoError(t, m.UpsertEntry(context.Background(), makeEntry("CDEF", xdr.EntryStateLive, 2_000_000)))

	entries, err := m.ListEntries(context.Background(), EntryFilter{ContractID: "CABC"})
	require.NoError(t, err)
	assert.Len(t, entries, 1)
}

func TestMockStore_ListEntries_filterByState(t *testing.T) {
	m := NewMockStore()
	require.NoError(t, m.UpsertEntry(context.Background(), makeEntry("CABC", xdr.EntryStateLive, 2_000_000)))
	require.NoError(t, m.UpsertEntry(context.Background(), makeEntry("CABC", xdr.EntryStateArchived, 0)))

	live := xdr.EntryStateLive
	entries, err := m.ListEntries(context.Background(), EntryFilter{State: &live})
	require.NoError(t, err)
	assert.Len(t, entries, 1)
	assert.Equal(t, xdr.EntryStateLive, entries[0].State)
}

func TestMockStore_ContractSummary(t *testing.T) {
	m := NewMockStore()
	require.NoError(t, m.UpsertEntry(context.Background(), makeEntry("CABC", xdr.EntryStateLive, 2_000_000)))
	require.NoError(t, m.UpsertEntry(context.Background(), makeEntry("CABCa", xdr.EntryStateLive, 2_000_001)))
	require.NoError(t, m.UpsertEntry(context.Background(), makeEntry("CABC", xdr.EntryStateArchived, 0)))

	sum, err := m.GetContractSummary(context.Background(), "CABC")
	require.NoError(t, err)
	assert.Equal(t, int64(1), sum.TotalLive)
	assert.Equal(t, int64(1), sum.TotalArchived)
	assert.Equal(t, int64(1), sum.PersistentLive)
}

func TestMockStore_AppendAndListEvents(t *testing.T) {
	m := NewMockStore()
	hash := []byte("keyHash123")
	ev := &EntryEvent{
		LedgerKeyHash: hash,
		LedgerSeq:     1_000_000,
		Event:         xdr.EventCreated,
	}
	require.NoError(t, m.AppendEvent(context.Background(), ev))

	events, err := m.ListEvents(context.Background(), hash)
	require.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, xdr.EventCreated, events[0].Event)
}

func TestMockStore_Cursor(t *testing.T) {
	m := NewMockStore()
	require.NoError(t, m.SetCursor(context.Background(), "testnet", 1_234_567))

	c, err := m.GetCursor(context.Background(), "testnet")
	require.NoError(t, err)
	assert.Equal(t, int64(1_234_567), c.LastIngestedLedger)

	_, err = m.GetCursor(context.Background(), "mainnet")
	assert.True(t, IsNotFound(err))
}
