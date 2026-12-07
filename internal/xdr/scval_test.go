package xdr

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// buildTagged prepends a 4-byte big-endian tag to a payload.
func buildTagged(tag uint32, payload []byte) []byte {
	out := make([]byte, 4, 4+len(payload))
	binary.BigEndian.PutUint32(out, tag)
	return append(out, payload...)
}

func TestDecodeScValAt_u32(t *testing.T) {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, 4242)
	raw := buildTagged(6, payload)

	v, n, err := decodeScValAt(raw, 0)
	require.NoError(t, err)
	assert.Equal(t, 8, n)
	assert.Equal(t, uint32(4242), v.Value)
}

func TestDecodeScValAt_void(t *testing.T) {
	raw := buildTagged(1, nil)
	v, n, err := decodeScValAt(raw, 0)
	require.NoError(t, err)
	assert.Equal(t, 4, n)
	assert.Equal(t, ScValVoid, v.Kind)
}

func TestDecodeScValAt_symbol(t *testing.T) {
	sym := "Balance"
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(sym)))
	raw := buildTagged(14, append(length, []byte(sym)...))

	v, n, err := decodeScValAt(raw, 0)
	require.NoError(t, err)
	// 4 (tag) + 4 (length) + 7 (value) + 1 (padding) = 16
	assert.Equal(t, 16, n)
	assert.Equal(t, ScValSymbol, v.Kind)
	assert.Equal(t, sym, v.Value)
}

func TestDecodeScValAt_bytes(t *testing.T) {
	payload := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(payload)))
	raw := buildTagged(16, append(length, payload...))

	v, n, err := decodeScValAt(raw, 0)
	require.NoError(t, err)
	assert.Equal(t, 12, n)
	assert.Equal(t, ScValBytes, v.Kind)
}

func TestDecodeScValAt_fallback(t *testing.T) {
	// Unknown tag → raw base64 fallback.
	raw := buildTagged(0xEE, []byte("data"))
	v, n, err := decodeScValAt(raw, 0)
	require.NoError(t, err)
	assert.Equal(t, ScValBytes, v.Kind)
	assert.Equal(t, 8, n)
}

func TestDescribeKey_symbol(t *testing.T) {
	d := &DecodedScVal{Kind: ScValSymbol, Value: "Balance"}
	assert.Equal(t, "Balance", DescribeKey(d))
}

func TestDescribeKey_string(t *testing.T) {
	d := &DecodedScVal{Kind: ScValString, Value: "hello"}
	assert.Equal(t, `"hello"`, DescribeKey(d))
}

func TestDescribeKey_bool(t *testing.T) {
	d := &DecodedScVal{Kind: ScValBool, Value: true}
	assert.Equal(t, "true", DescribeKey(d))
}

func TestDescribeKey_generic(t *testing.T) {
	d := &DecodedScVal{Kind: ScValMap}
	assert.Equal(t, "<map>", DescribeKey(d))
}

func TestDescribeKey_nil(t *testing.T) {
	assert.Equal(t, "(nil)", DescribeKey(nil))
}
