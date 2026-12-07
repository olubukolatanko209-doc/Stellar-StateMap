package store

import (
	"context"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHasHexPrefix_exact(t *testing.T) {
	hash := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	assert.True(t, hasHexPrefix(hash, "deadbeef"))
}

func TestHasHexPrefix_caseInsensitive(t *testing.T) {
	hash := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	assert.True(t, hasHexPrefix(hash, "DEAD"))
	assert.True(t, hasHexPrefix(hash, "dead"))
	assert.True(t, hasHexPrefix(hash, "DeAd"))
}

func TestHasHexPrefix_partial(t *testing.T) {
	hash := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	assert.True(t, hasHexPrefix(hash, "dea"))
	assert.False(t, hasHexPrefix(hash, "faf"))
}

func TestHasHexPrefix_tooLongPrefix(t *testing.T) {
	hash := []byte{0x01}
	assert.False(t, hasHexPrefix(hash, "0102"))
}

func TestEqualFold(t *testing.T) {
	assert.True(t, equalFold("abc", "ABC"))
	assert.True(t, equalFold("", ""))
	assert.False(t, equalFold("ab", "abc"))
	assert.False(t, equalFold("ab", "cd"))
}

func TestMockStore_GetWasmRefs(t *testing.T) {
	m := NewMockStore()
	ctx := context.Background()

	require.NoError(t, m.UpsertWasmRef(ctx, "CABC", []byte("hash1"), 100))
	require.NoError(t, m.UpsertWasmRef(ctx, "CABC", []byte("hash2"), 200))
	require.NoError(t, m.UpsertWasmRef(ctx, "CDEF", []byte("hash1"), 300))

	refs, err := m.GetWasmRefs(ctx, "CABC")
	require.NoError(t, err)
	assert.Len(t, refs, 2)

	refs, err = m.GetWasmRefs(ctx, "CZZZ")
	require.NoError(t, err)
	assert.Empty(t, refs)
}

func TestMockStore_GetEntryByHashPrefix(t *testing.T) {
	m := NewMockStore()
	ctx := context.Background()

	// Create an entry with a known hash.
	e := makeEntry("CABC", "live", 1000)
	require.NoError(t, m.UpsertEntry(ctx, e))

	// Compute the hex prefix of its hash.
	full := hexOf(e.LedgerKeyHash)
	found, err := m.GetEntryByHashPrefix(ctx, full[:8])
	require.NoError(t, err)
	assert.Equal(t, e.LedgerKeyHash, found.LedgerKeyHash)

	// Unknown prefix.
	_, err = m.GetEntryByHashPrefix(ctx, "00000000")
	assert.True(t, IsNotFound(err))
}

// hexOf hex-encodes a byte slice.
func hexOf(b []byte) string { return hex.EncodeToString(b) }
