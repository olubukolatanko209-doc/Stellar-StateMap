package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSQLitePaginationLimit verifies the Limit filter clamps result size.
func TestSQLitePaginationLimit(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	contractID := "CPAGE"
	var entries []*Entry
	for i := 0; i < 25; i++ {
		entries = append(entries, &Entry{
			LedgerKeyHash: []byte{byte(i), byte(i + 1), byte(i + 2), byte(i + 3)},
			ContractID:    &contractID,
			EntryType:     "contract_data",
			KeyXDR:        []byte{byte(i)},
			State:         "live",
			LastModifiedLedger: int64(i),
			UpdatedAt:      NowUTC(),
		})
	}
	require.NoError(t, s.UpsertEntries(ctx, entries))

	got, err := s.ListEntries(ctx, EntryFilter{ContractID: contractID, Limit: 10})
	require.NoError(t, err)
	assert.Len(t, got, 10)

	// Without limit: all 25.
	got, err = s.ListEntries(ctx, EntryFilter{ContractID: contractID})
	require.NoError(t, err)
	assert.Len(t, got, 25)
}

// TestSQLiteContractSummaryEmpty verifies the summary of an unknown
// contract is all zeros rather than an error.
func TestSQLiteContractSummaryEmpty(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	sum, err := s.GetContractSummary(ctx, "CUNKNOWN")
	require.NoError(t, err)
	assert.Equal(t, "CUNKNOWN", sum.ContractID)
	assert.Equal(t, int64(0), sum.TotalLive)
	assert.Equal(t, int64(0), sum.TotalArchived)
	assert.Equal(t, int64(0), sum.TotalDeleted)
	assert.Nil(t, sum.SoonestExpiryLedger)
}
