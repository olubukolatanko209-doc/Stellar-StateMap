package xdr

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildScAddress(disc uint32, payload []byte) []byte {
	raw := make([]byte, 4+32)
	binary.BigEndian.PutUint32(raw[0:4], disc)
	copy(raw[4:], payload)
	return raw
}

func TestParseScAddress_contract(t *testing.T) {
	payload := make([]byte, 32)
	for i := range payload {
		payload[i] = byte(0x40 + i)
	}
	raw := buildScAddress(1, payload)

	addrType, got, consumed, err := ParseScAddress(raw)
	require.NoError(t, err)
	assert.Equal(t, ScAddressTypeContract, addrType)
	assert.Equal(t, payload, got)
	assert.Equal(t, 36, consumed)
}

func TestParseScAddress_account(t *testing.T) {
	raw := buildScAddress(0, make([]byte, 32))

	addrType, _, _, err := ParseScAddress(raw)
	require.NoError(t, err)
	assert.Equal(t, ScAddressTypeAccount, addrType)
}

func TestParseScAddress_invalidDiscriminant(t *testing.T) {
	raw := buildScAddress(9, make([]byte, 32))
	_, _, _, err := ParseScAddress(raw)
	assert.Error(t, err)
}

func TestParseScAddress_tooShort(t *testing.T) {
	_, _, _, err := ParseScAddress([]byte{0x00, 0x01})
	assert.Error(t, err)
}

func TestIsContractAddress(t *testing.T) {
	contract := buildScAddress(1, make([]byte, 32))
	account := buildScAddress(0, make([]byte, 32))

	isC, err := IsContractAddress(contract)
	require.NoError(t, err)
	assert.True(t, isC)

	isC, err = IsContractAddress(account)
	require.NoError(t, err)
	assert.False(t, isC)
}

func TestContractIDFromScAddress(t *testing.T) {
	payload := make([]byte, 32)
	for i := range payload {
		payload[i] = byte(i)
	}
	raw := buildScAddress(1, payload)

	id, err := ContractIDFromScAddress(raw)
	require.NoError(t, err)
	var expected [32]byte
	copy(expected[:], payload)
	assert.Equal(t, expected, id)
}

func TestContractIDFromScAddress_accountFails(t *testing.T) {
	raw := buildScAddress(0, make([]byte, 32))
	_, err := ContractIDFromScAddress(raw)
	assert.Error(t, err)
}
