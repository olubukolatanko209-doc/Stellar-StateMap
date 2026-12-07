package processor

import (
	"encoding/base64"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseEvictedKey_contractData(t *testing.T) {
	raw := make([]byte, 16)
	binary.BigEndian.PutUint32(raw[0:4], 2) // CONTRACT_DATA
	b64 := base64.StdEncoding.EncodeToString(raw)

	fields, err := ParseEvictedKey(b64)
	require.NoError(t, err)
	require.NotNil(t, fields)
	assert.Equal(t, "contract_data", fields.EntryType)
	assert.Len(t, fields.KeyHash, 32)
}

func TestParseEvictedKey_contractCode(t *testing.T) {
	raw := make([]byte, 40)
	binary.BigEndian.PutUint32(raw[0:4], 7) // CONTRACT_CODE
	b64 := base64.StdEncoding.EncodeToString(raw)

	fields, err := ParseEvictedKey(b64)
	require.NoError(t, err)
	require.NotNil(t, fields)
	assert.Equal(t, "contract_code", fields.EntryType)
}

func TestParseEvictedKey_nonSoroban(t *testing.T) {
	raw := make([]byte, 8)
	binary.BigEndian.PutUint32(raw[0:4], 0) // ACCOUNT — not a Soroban entry
	b64 := base64.StdEncoding.EncodeToString(raw)

	fields, err := ParseEvictedKey(b64)
	require.NoError(t, err)
	assert.Nil(t, fields) // nil means skip
}

func TestParseEvictedKey_tooShort(t *testing.T) {
	_, err := ParseEvictedKey(base64.StdEncoding.EncodeToString([]byte{0x01}))
	assert.Error(t, err)
}

func TestIsTemporaryKey_temporary(t *testing.T) {
	raw := make([]byte, 16)
	binary.BigEndian.PutUint32(raw[12:16], 0) // durability = TEMPORARY
	assert.True(t, IsTemporaryKey(raw))
}

func TestIsTemporaryKey_persistent(t *testing.T) {
	raw := make([]byte, 16)
	binary.BigEndian.PutUint32(raw[12:16], 1) // durability = PERSISTENT
	assert.False(t, IsTemporaryKey(raw))
}
