package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMockStore_ExpiringFilter verifies the ExpiringWithinLedgers filter
// semantics: only entries with live_until_ledger <= cutoff are returned.
func TestMockStore_ExpiringFilter(t *testing.T) {
	m := NewMockStore()
	ctx := context.Background()

	liveUntil1 := int64(1_900_000) // expiring
	liveUntil2 := int64(2_500_000) // not expiring

	e1 := &Entry{LedgerKeyHash: []byte("h1"), EntryType: "contract_data", KeyXDR: []byte("k1"), LiveUntilLedger: &liveUntil1, State: "live", UpdatedAt: NowUTC()}
	e2 := &Entry{LedgerKeyHash: []byte("h2"), EntryType: "contract_data", KeyXDR: []byte("k2"), LiveUntilLedger: &liveUntil2, State: "live", UpdatedAt: NowUTC()}
	require.NoError(t, m.UpsertEntry(ctx, e1))
	require.NoError(t, m.UpsertEntry(ctx, e2))

	cutoff := int64(2_000_000)
	filtered, err := m.ListEntries(ctx, EntryFilter{ExpiringWithinLedgers: &cutoff})
	require.NoError(t, err)
	assert.Len(t, filtered, 1)
	assert.Equal(t, liveUntil1, *filtered[0].LiveUntilLedger)
}

// TestMockStore_NilLiveUntilExcludedFromExpiring verifies that entries
// without a TTL (never seen) are excluded from expiry queries.
func TestMockStore_NilLiveUntilExcludedFromExpiring(t *testing.T) {
	m := NewMockStore()
	ctx := context.Background()

	e := &Entry{LedgerKeyHash: []byte("h1"), EntryType: "contract_data", KeyXDR: []byte("k1"), LiveUntilLedger: nil, State: "live", UpdatedAt: NowUTC()}
	require.NoError(t, m.UpsertEntry(ctx, e))

	cutoff := int64(2_000_000)
	filtered, err := m.ListEntries(ctx, EntryFilter{ExpiringWithinLedgers: &cutoff})
	require.NoError(t, err)
	assert.Len(t, filtered, 0)
}

// TestMockStore_Limit verifies the result limit.
func TestMockStore_Limit(t *testing.T) {
	m := NewMockStore()
	ctx := context.Background()

	for i := 0; i < 10; i++ {
		e := &Entry{LedgerKeyHash: []byte(string(rune('a'+i)), 0), EntryType: "contract_data", KeyXDR: []byte("k"), State: "live", UpdatedAt: NowUTC()}
		require.NoError(t, m.UpsertEntry(ctx, e))
	}

	entries, err := m.ListEntries(ctx, EntryFilter{Limit: 3})
	require.NoError(t, err)
	assert.Len(t, entries, 3)
}
