package xdr

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContractIDRoundtrip(t *testing.T) {
	// A 32-byte contract ID with known bytes.
	var id [32]byte
	for i := range id {
		id[i] = byte(i + 1)
	}

	strKey := ContractIDToStrKey(id)
	assert.True(t, len(strKey) > 0)
	assert.Equal(t, "C", string(strKey[0]))

	decoded, err := ContractIDFromStrKey(strKey)
	require.NoError(t, err)
	assert.Equal(t, id, decoded)
}

func TestContractIDRoundtrip_zero(t *testing.T) {
	var id [32]byte
	strKey := ContractIDToStrKey(id)
	decoded, err := ContractIDFromStrKey(strKey)
	require.NoError(t, err)
	assert.Equal(t, id, decoded)
}

func TestContractIDFromStrKey_wrongPrefix(t *testing.T) {
	_, err := ContractIDFromStrKey("GABC123")
	assert.ErrorContains(t, err, "'C'")
}

func TestContractIDFromStrKey_invalidBase32(t *testing.T) {
	_, err := ContractIDFromStrKey("C!@@#$%")
	assert.Error(t, err)
}

func TestCRC16_deterministic(t *testing.T) {
	a := crc16([]byte("hello"))
	b := crc16([]byte("hello"))
	assert.Equal(t, a, b)

	c := crc16([]byte("world"))
	assert.NotEqual(t, a, c)
}
