//go:build integration

// Integration tests against a real Postgres. Run with:
//
//	docker compose -f deploy/docker-compose.test.yml up -d
//	go test -tags integration ./internal/store/
package store

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openTestPostgres(t *testing.T) *PostgresStore {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://statemap:statemap@localhost:5432/statemap_test?sslmode=disable"
	}

	s, err := NewPostgresStore(dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))
	return s
}

func TestPostgresStore_CursorRoundTrip(t *testing.T) {
	s := openTestPostgres(t)
	ctx := context.Background()

	_ = s.SetCursor(ctx, "mainnet", 1)
	require.NoError(t, s.SetCursor(ctx, "testnet", 123456))

	c, err := s.GetCursor(ctx, "testnet")
	require.NoError(t, err)
	assert.Equal(t, int64(123456), c.LastIngestedLedger)
	assert.Equal(t, "testnet", c.Network)

	// Upsert.
	require.NoError(t, s.SetCursor(ctx, "testnet", 123457))
	c, err = s.GetCursor(ctx, "testnet")
	require.NoError(t, err)
	assert.Equal(t, int64(123457), c.LastIngestedLedger)
}

func TestPostgresStore_EntryLifecycle(t *testing.T) {
	s := openTestPostgres(t)
	ctx := context.Background()

	hash := []byte("pg-test-hash-1")
	contractID := "CPGTEST"
	dur := DurabilityPersistent
	liveUntil := int64(2_000_000)
	created := int64(1_000_000)

	e := &Entry{
		LedgerKeyHash:      hash,
		ContractID:         &contractID,
		EntryType:          "contract_data",
		Durability:         &dur,
		KeyXDR:             []byte("pg-key-xdr"),
		LiveUntilLedger:    &liveUntil,
		LastModifiedLedger: 1000005,
		State:              "live",
		CreatedLedger:      &created,
		UpdatedAt:          NowUTC(),
	}

	require.NoError(t, s.UpsertEntry(ctx, e))

	got, err := s.GetEntry(ctx, hash)
	require.NoError(t, err)
	require.NotNil(t, got.ContractID)
	assert.Equal(t, "CPGTEST", *got.ContractID)

	// TTL extension.
	newLiveUntil := int64(2_500_000)
	e.LiveUntilLedger = &newLiveUntil
	require.NoError(t, s.UpsertEntry(ctx, e))

	got, err = s.GetEntry(ctx, hash)
	require.NoError(t, err)
	assert.Equal(t, newLiveUntil, *got.LiveUntilLedger)

	// Event log.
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
}

func TestPostgresStore_EntryFilters(t *testing.T) {
	s := openTestPostgres(t)
	ctx := context.Background()

	contractID := "CPFILT"
	entries := []*Entry{
		{LedgerKeyHash: []byte("f1"), ContractID: &contractID, EntryType: "contract_data", KeyXDR: []byte("k1"), State: "live", LastModifiedLedger: 1, UpdatedAt: NowUTC()},
		{LedgerKeyHash: []byte("f2"), ContractID: &contractID, EntryType: "contract_data", KeyXDR: []byte("k2"), State: "archived", LastModifiedLedger: 1, UpdatedAt: NowUTC()},
	}
	require.NoError(t, s.UpsertEntries(ctx, entries))

	live, err := s.ListEntries(ctx, EntryFilter{ContractID: contractID})
	require.NoError(t, err)
	// Both entries belong to the contract (filter is by contract, not state).
	assert.GreaterOrEqual(t, len(live), 2)
}
