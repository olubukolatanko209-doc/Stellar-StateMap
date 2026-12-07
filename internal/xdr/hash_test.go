package xdr

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashBytes_deterministic(t *testing.T) {
	data := []byte("hello stellar")
	h1 := HashBytes(data)
	h2 := HashBytes(data)
	assert.Equal(t, h1, h2)
}

func TestHashBytes_different(t *testing.T) {
	h1 := HashBytes([]byte("key-a"))
	h2 := HashBytes([]byte("key-b"))
	assert.NotEqual(t, h1, h2)
}

func TestHashBytesSlice_length(t *testing.T) {
	s := HashBytesSlice([]byte("test"))
	assert.Len(t, s, 32)
}

func TestHashToHex_roundtrip(t *testing.T) {
	h := HashBytes([]byte("ledger key content"))
	hex := HashToHex(h)
	assert.Len(t, hex, 64)

	back, err := HashFromHex(hex)
	require.NoError(t, err)
	assert.Equal(t, h, back)
}

func TestHashFromHex_invalid(t *testing.T) {
	_, err := HashFromHex("not-hex")
	assert.Error(t, err)

	_, err = HashFromHex("aabb") // too short
	assert.Error(t, err)
}

func TestLedgerKeyHash_b64(t *testing.T) {
	// A minimal XDR blob encoded as base64.
	raw := []byte{0x00, 0x01, 0x02, 0x03}
	b64 := base64.StdEncoding.EncodeToString(raw)

	h, err := LedgerKeyHash(b64)
	require.NoError(t, err)
	assert.Equal(t, HashBytes(raw), h)
}

func TestLedgerKeyHash_invalidB64(t *testing.T) {
	_, err := LedgerKeyHash("!!!not-base64!!!")
	assert.Error(t, err)
}

func TestHashFromSlice_wrongLength(t *testing.T) {
	_, err := HashFromSlice([]byte{0x01, 0x02})
	assert.Error(t, err)
}

func TestHashEqual(t *testing.T) {
	h1 := HashBytes([]byte("same"))
	h2 := HashBytes([]byte("same"))
	h3 := HashBytes([]byte("different"))

	assert.True(t, HashEqual(h1, h2))
	assert.False(t, HashEqual(h1, h3))
}
