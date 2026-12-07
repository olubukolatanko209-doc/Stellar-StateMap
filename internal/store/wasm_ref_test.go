package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteStore_UpsertWasmRef(t *testing.T) {
	s, err := NewSQLiteStore(t.TempDir() + "/test.db")
	require.NoError(t, err)
	defer s.Close()

	ctx := context.Background()
	require.NoError(t, s.Migrate(ctx))

	require.NoError(t, s.UpsertWasmRef(ctx, "CABC", []byte("hash1"), 1000))
	require.NoError(t, s.UpsertWasmRef(ctx, "CABC", []byte("hash1"), 2000)) // conflict → no-op
	require.NoError(t, s.UpsertWasmRef(ctx, "CABC", []byte("hash2"), 1500))
	require.NoError(t, s.UpsertWasmRef(ctx, "CDEF", []byte("hash1"), 3000))

	// Verify rows via direct query.
	var count int
	require.NoError(t, s.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM contract_wasm_refs").Scan(&count))
	assert.Equal(t, 3, count)

	// First insert wins: first_seen_ledger should be 1000, not 2000.
	var firstSeen int64
	require.NoError(t, s.db.QueryRowContext(ctx,
		"SELECT first_seen_ledger FROM contract_wasm_refs WHERE contract_id = ? AND wasm_hash = ?",
		"CABC", []byte("hash1")).Scan(&firstSeen))
	assert.Equal(t, int64(1000), firstSeen)
}

func TestMockStore_UpsertWasmRef(t *testing.T) {
	m := NewMockStore()
	ctx := context.Background()

	require.NoError(t, m.UpsertWasmRef(ctx, "CABC", []byte("hash1"), 1000))
	require.NoError(t, m.UpsertWasmRef(ctx, "CABC", []byte("hash1"), 2000)) // no-op
	require.NoError(t, m.UpsertWasmRef(ctx, "CDEF", []byte("hash1"), 3000))

	// First-seen preserved.
	assert.Equal(t, int64(1000), m.wasmRefs["CABC"]["hash1"])
	assert.Len(t, m.wasmRefs, 2)
}

func TestRecordWasmRef(t *testing.T) {
	// RecordWasmRef is in the ingester package; here we test the store side
	// with an empty hash (should be skipped by callers, but no panic).
	m := NewMockStore()
	require.NoError(t, m.UpsertWasmRef(context.Background(), "CABC", nil, 1))
	assert.Empty(t, m.wasmRefs)
}
