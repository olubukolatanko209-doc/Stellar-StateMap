package xdr

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func u32Bytes(tag, value uint32) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint32(b[0:4], tag)
	binary.BigEndian.PutUint32(b[4:8], value)
	return b
}

func TestDecodeScVal_void(t *testing.T) {
	raw := make([]byte, 4)
	binary.BigEndian.PutUint32(raw, 1) // SCV_VOID tag

	d, err := DecodeScValJSON(raw)
	require.NoError(t, err)
	assert.Equal(t, ScValVoid, d.Kind)
	assert.Nil(t, d.Value)
}

func TestDecodeScVal_u32(t *testing.T) {
	raw := u32Bytes(6, 42) // SCV_U32 tag, value 42

	d, err := DecodeScValJSON(raw)
	require.NoError(t, err)
	assert.Equal(t, ScValU32, d.Kind)
	assert.Equal(t, uint32(42), d.Value)
}

func TestDecodeScVal_i32(t *testing.T) {
	b := make([]byte, 8)
	binary.BigEndian.PutUint32(b[0:4], 7) // SCV_I32
	binary.BigEndian.PutUint32(b[4:8], uint32(int32(-1)))

	d, err := DecodeScValJSON(b)
	require.NoError(t, err)
	assert.Equal(t, ScValI32, d.Kind)
	assert.Equal(t, int32(-1), d.Value)
}

func TestDecodeScVal_bool(t *testing.T) {
	b := make([]byte, 8)
	binary.BigEndian.PutUint32(b[0:4], 0) // SCV_BOOL
	b[7] = 1

	d, err := DecodeScValJSON(b)
	require.NoError(t, err)
	assert.Equal(t, ScValBool, d.Kind)
	assert.Equal(t, true, d.Value)
}

func TestDecodeScVal_symbol(t *testing.T) {
	sym := "Balance"
	payload := make([]byte, 4+4+len(sym))
	binary.BigEndian.PutUint32(payload[0:4], 14) // SCV_SYMBOL
	binary.BigEndian.PutUint32(payload[4:8], uint32(len(sym)))
	copy(payload[8:], sym)

	d, err := DecodeScValJSON(payload)
	require.NoError(t, err)
	assert.Equal(t, ScValSymbol, d.Kind)
	assert.Equal(t, sym, d.Value)
}

func TestDecodeScVal_ledgerKeyContractInstance(t *testing.T) {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, 255)

	d, err := DecodeScValJSON(b)
	require.NoError(t, err)
	assert.Equal(t, ScValLedgerKeyContractInstance, d.Kind)
}

func TestDecodeScVal_empty(t *testing.T) {
	_, err := DecodeScValJSON(nil)
	assert.Error(t, err)
}

func TestDecodeScVal_unknownFallback(t *testing.T) {
	b := []byte{0xFF, 0xFF, 0x00, 0x01, 0xAB, 0xCD}
	d, err := DecodeScValJSON(b)
	require.NoError(t, err)
	// Falls back to raw base64 blob.
	assert.Equal(t, ScValBytes, d.Kind)
	assert.NotEmpty(t, d.Value)
}

func TestDecodedScValToJSON(t *testing.T) {
	d := &DecodedScVal{Kind: ScValSymbol, Value: "Allowance"}
	raw, err := DecodedScValToJSON(d)
	require.NoError(t, err)
	assert.Contains(t, string(raw), "symbol")
	assert.Contains(t, string(raw), "Allowance")
}

func TestDecodedScValToJSON_nil(t *testing.T) {
	raw, err := DecodedScValToJSON(nil)
	require.NoError(t, err)
	assert.Nil(t, raw)
}
