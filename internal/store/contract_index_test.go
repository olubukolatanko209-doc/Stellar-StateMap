package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteListContracts(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	// Insert entries for two contracts.
	contractA := "CAAAA"
	contractB := "CBBBB"
	liveUntil := int64(2_000_000)
	created := int64(1_000_000)

	for i, cid := range []string{contractA, contractA, contractB} {
		e := &Entry{
			LedgerKeyHash:      []byte{byte(i), 1, 2, 3},
			ContractID:         &cid,
			EntryType:          "contract_data",
			KeyXDR:             []byte{byte(i)},
			LiveUntilLedger:    &liveUntil,
			LastModifiedLedger: 1_000_005,
			State:              "live",
			CreatedLedger:      &created,
			UpdatedAt:          NowUTC(),
		}
		require.NoError(t, s.UpsertEntry(ctx, e))
	}

	// Archive one entry of contract A.
	e := &Entry{
		LedgerKeyHash:      []byte{0, 1, 2, 3},
		ContractID:         &contractA,
		EntryType:          "contract_data",
		KeyXDR:             []byte{0},
		LastModifiedLedger: 1_000_006,
		State:              "archived",
		UpdatedAt:          NowUTC(),
	}
	require.NoError(t, s.UpsertEntry(ctx, e))

	contracts, err := ListContracts(ctx, s)
	require.NoError(t, err)
	require.Len(t, contracts, 2)

	// Sorted by contract_id.
	assert.Equal(t, contractA, contracts[0].ContractID)
	assert.Equal(t, contractB, contracts[1].ContractID)

	// Contract A has 1 live + 1 archived.
	// (Upsert on same hash replaced the first live entry.)
	assert.Equal(t, int64(1), contracts[0].EntryCount)
	assert.Equal(t, int64(1), contracts[0].ArchivedCount)
	assert.Equal(t, int64(1), contracts[1].EntryCount)
}
