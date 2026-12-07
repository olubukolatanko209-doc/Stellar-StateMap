package processor

import (
	"encoding/base64"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseRestoredEntry_contractData(t *testing.T) {
	raw := make([]byte, 16)
	binary.BigEndian.PutUint32(raw[0:4], 2) // CONTRACT_DATA
	b64 := base64.StdEncoding.EncodeToString(raw)

	fields, err := ParseRestoredEntry(b64, 5_000_000)
	require.NoError(t, err)
	assert.Equal(t, "contract_data", fields.EntryType)
	assert.Equal(t, int64(5_000_000), fields.NewLiveUntil)
	assert.Len(t, fields.KeyHash, 32)
}

func TestParseRestoredEntry_contractCode(t *testing.T) {
	raw := make([]byte, 40)
	binary.BigEndian.PutUint32(raw[0:4], 7) // CONTRACT_CODE
	b64 := base64.StdEncoding.EncodeToString(raw)

	fields, err := ParseRestoredEntry(b64, 3_000_000)
	require.NoError(t, err)
	assert.Equal(t, "contract_code", fields.EntryType)
	assert.Equal(t, int64(3_000_000), fields.NewLiveUntil)
}

func TestParseRestoredEntry_wrongType(t *testing.T) {
	raw := make([]byte, 8)
	binary.BigEndian.PutUint32(raw[0:4], 0) // ACCOUNT — not Soroban
	b64 := base64.StdEncoding.EncodeToString(raw)

	_, err := ParseRestoredEntry(b64, 1)
	assert.Error(t, err)
}

func TestParseRestoredEntry_tooShort(t *testing.T) {
	_, err := ParseRestoredEntry(base64.StdEncoding.EncodeToString([]byte{0x00}), 1)
	assert.Error(t, err)
}
