package processor

import (
	"encoding/base64"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// buildContractDataKey constructs a minimal XDR CONTRACT_DATA LedgerKey.
// Layout: 4 (discriminant=2) + N (ScAddress) + M (ScVal) + 4 (durability).
func buildContractDataKey(durability uint32) string {
	raw := make([]byte, 4+4+4+4) // discriminant + placeholder addr + placeholder val + durability
	binary.BigEndian.PutUint32(raw[0:4], 2)           // CONTRACT_DATA
	binary.BigEndian.PutUint32(raw[4:8], 0)            // placeholder
	binary.BigEndian.PutUint32(raw[8:12], 0)           // placeholder
	binary.BigEndian.PutUint32(raw[12:16], durability) // durability
	return base64.StdEncoding.EncodeToString(raw)
}

func buildContractCodeKey(wasmHash []byte) string {
	raw := make([]byte, 4+4+32) // discriminant=7, ext=0, hash
	binary.BigEndian.PutUint32(raw[0:4], 7) // CONTRACT_CODE
	binary.BigEndian.PutUint32(raw[4:8], 0) // ext
	copy(raw[8:], wasmHash)
	return base64.StdEncoding.EncodeToString(raw)
}

func buildTTLEntry(keyHash []byte, liveUntil uint32) string {
	raw := make([]byte, 4+32+4) // discriminant=8, keyHash, liveUntil
	binary.BigEndian.PutUint32(raw[0:4], 8) // TTL
	copy(raw[4:36], keyHash)
	binary.BigEndian.PutUint32(raw[36:40], liveUntil)
	return base64.StdEncoding.EncodeToString(raw)
}

func buildTTLKey(keyHash []byte) string {
	raw := make([]byte, 4+32) // discriminant=8, keyHash
	binary.BigEndian.PutUint32(raw[0:4], 8)
	copy(raw[4:36], keyHash)
	return base64.StdEncoding.EncodeToString(raw)
}

func TestParseContractDataKey_persistent(t *testing.T) {
	b64 := buildContractDataKey(1) // 1 = PERSISTENT
	fields, err := ParseContractDataKey(b64)
	require.NoError(t, err)
	assert.Equal(t, "persistent", string(fields.Durability))
	assert.NotEmpty(t, fields.KeyXDR)
}

func TestParseContractDataKey_temporary(t *testing.T) {
	b64 := buildContractDataKey(0) // 0 = TEMPORARY
	fields, err := ParseContractDataKey(b64)
	require.NoError(t, err)
	assert.Equal(t, "temporary", string(fields.Durability))
}

func TestParseContractDataKey_wrongDiscriminant(t *testing.T) {
	raw := make([]byte, 16)
	binary.BigEndian.PutUint32(raw, 7) // CONTRACT_CODE, not CONTRACT_DATA
	_, err := ParseContractDataKey(base64.StdEncoding.EncodeToString(raw))
	assert.Error(t, err)
}

func TestParseContractCodeKey(t *testing.T) {
	wasmHash := make([]byte, 32)
	for i := range wasmHash {
		wasmHash[i] = byte(i)
	}
	b64 := buildContractCodeKey(wasmHash)
	fields, err := ParseContractCodeKey(b64)
	require.NoError(t, err)
	assert.Equal(t, wasmHash, fields.WasmHash)
	assert.NotEmpty(t, fields.KeyXDR)
}

func TestParseContractCodeKey_wrongDiscriminant(t *testing.T) {
	raw := make([]byte, 40)
	binary.BigEndian.PutUint32(raw, 2) // CONTRACT_DATA, not CONTRACT_CODE
	_, err := ParseContractCodeKey(base64.StdEncoding.EncodeToString(raw))
	assert.Error(t, err)
}

func TestParseTTLEntry(t *testing.T) {
	hash := make([]byte, 32)
	hash[0] = 0xAB
	b64 := buildTTLEntry(hash, 5_000_000)
	fields, err := ParseTTLEntry(b64)
	require.NoError(t, err)
	assert.Equal(t, int64(5_000_000), fields.LiveUntilLedger)
	assert.Equal(t, hash, fields.KeyHash)
}

func TestParseTTLEntry_wrongDiscriminant(t *testing.T) {
	raw := make([]byte, 40)
	binary.BigEndian.PutUint32(raw, 2) // CONTRACT_DATA
	_, err := ParseTTLEntry(base64.StdEncoding.EncodeToString(raw))
	assert.Error(t, err)
}

func TestParseTTLKey(t *testing.T) {
	hash := make([]byte, 32)
	hash[5] = 0xFF
	b64 := buildTTLKey(hash)
	got, err := ParseTTLKey(b64)
	require.NoError(t, err)
	assert.Equal(t, hash, got)
}

func TestIsInstanceKey_true(t *testing.T) {
	// Build a minimal key with SCV_LEDGER_KEY_CONTRACT_INSTANCE (255) at offset 8.
	raw := make([]byte, 16)
	binary.BigEndian.PutUint32(raw[0:4], 2)   // CONTRACT_DATA
	binary.BigEndian.PutUint32(raw[4:8], 0)   // ScAddress discriminant
	binary.BigEndian.PutUint32(raw[8:12], 255) // SCV_LEDGER_KEY_CONTRACT_INSTANCE
	assert.True(t, IsInstanceKey(raw))
}

func TestIsInstanceKey_false(t *testing.T) {
	raw := make([]byte, 16)
	binary.BigEndian.PutUint32(raw[8:12], 14) // SCV_SYMBOL
	assert.False(t, IsInstanceKey(raw))
}
