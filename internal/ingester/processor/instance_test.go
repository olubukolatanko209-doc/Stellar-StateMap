package processor

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildInstanceEntry(wasmHash []byte, storageTag uint32) []byte {
	raw := make([]byte, 4+32+4)
	binary.BigEndian.PutUint32(raw[0:4], 0) // Wasm executable
	copy(raw[4:36], wasmHash)
	binary.BigEndian.PutUint32(raw[36:40], storageTag)
	return raw
}

func TestParseInstanceEntry_wasm(t *testing.T) {
	wasmHash := make([]byte, 32)
	for i := range wasmHash {
		wasmHash[i] = byte(i)
	}
	raw := buildInstanceEntry(wasmHash, 1)

	fields, err := ParseInstanceEntry(raw)
	require.NoError(t, err)
	assert.True(t, fields.IsInstance)
	assert.Equal(t, wasmHash, fields.WasmHash)
	assert.True(t, fields.StoragePresent)
}

func TestParseInstanceEntry_noStorage(t *testing.T) {
	wasmHash := make([]byte, 32)
	raw := buildInstanceEntry(wasmHash, 0)

	fields, err := ParseInstanceEntry(raw)
	require.NoError(t, err)
	assert.False(t, fields.StoragePresent)
}

func TestParseInstanceEntry_builtin(t *testing.T) {
	raw := make([]byte, 8)
	binary.BigEndian.PutUint32(raw[0:4], 1) // Builtin executable
	raw[7] = 1

	fields, err := ParseInstanceEntry(raw)
	require.NoError(t, err)
	assert.Nil(t, fields.WasmHash)
	assert.True(t, fields.StoragePresent)
}

func TestParseInstanceEntry_unknownTag(t *testing.T) {
	raw := make([]byte, 8)
	binary.BigEndian.PutUint32(raw[0:4], 99)

	_, err := ParseInstanceEntry(raw)
	assert.Error(t, err)
}

func TestParseInstanceEntry_tooShort(t *testing.T) {
	_, err := ParseInstanceEntry([]byte{0x00, 0x01})
	assert.Error(t, err)
}

func TestParseInstanceEntry_wasmTooShort(t *testing.T) {
	raw := make([]byte, 10)
	binary.BigEndian.PutUint32(raw[0:4], 0) // Wasm but no hash follows
	_, err := ParseInstanceEntry(raw)
	assert.Error(t, err)
}
