package ingester

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScanForKeyDiscriminants_findsAll(t *testing.T) {
	raw := make([]byte, 64)
	binary.BigEndian.PutUint32(raw[0:4], 2)   // CONTRACT_DATA at 0
	binary.BigEndian.PutUint32(raw[20:24], 7) // CONTRACT_CODE at 20
	binary.BigEndian.PutUint32(raw[40:44], 8) // TTL at 40

	hits := scanForKeyDiscriminants(raw)
	assert.Len(t, hits, 3)
	assert.EqualValues(t, 0, hits[0].Offset)
	assert.EqualValues(t, 20, hits[1].Offset)
	assert.EqualValues(t, 40, hits[2].Offset)
}

func TestScanForKeyDiscriminants_none(t *testing.T) {
	raw := make([]byte, 64) // all zeros
	hits := scanForKeyDiscriminants(raw)
	assert.Empty(t, hits)
}

func TestScanForKeyDiscriminants_alignedOnly(t *testing.T) {
	// A discriminant at a non-aligned offset must not be found.
	raw := make([]byte, 64)
	raw[1] = 0x00
	raw[2] = 0x00
	raw[3] = 0x00
	raw[4] = 0x02 // bytes 1-4 = 00 00 00 02, but offset 1 is not aligned
	hits := scanForKeyDiscriminants(raw)
	assert.Empty(t, hits)
}

func TestClassifyDiscriminant(t *testing.T) {
	et, ok := classifyDiscriminant(2)
	assert.True(t, ok)
	assert.Equal(t, "contract_data", et)

	et, ok = classifyDiscriminant(7)
	assert.True(t, ok)
	assert.Equal(t, "contract_code", et)

	et, ok = classifyDiscriminant(8)
	assert.True(t, ok)
	assert.Equal(t, "ttl", et)

	_, ok = classifyDiscriminant(0)
	assert.False(t, ok)
}

func TestMinKeyLength(t *testing.T) {
	assert.Equal(t, 16, minKeyLength("contract_data"))
	assert.Equal(t, 40, minKeyLength("contract_code"))
	assert.Equal(t, 36, minKeyLength("ttl"))
	assert.Equal(t, 0, minKeyLength("unknown"))
}

func TestExtractChanges_withKeys(t *testing.T) {
	// Build a ledger XDR with a contract_data key at offset 8.
	raw := make([]byte, 64)
	binary.BigEndian.PutUint32(raw[0:4], 0) // meta version
	binary.BigEndian.PutUint32(raw[8:12], 2) // CONTRACT_DATA
	// Ensure minimum key length passes: bytes 8..24 exist.

	changes, err := extractChanges(1, raw)
	require.NoError(t, err)
	require.Len(t, changes, 1)
	assert.Equal(t, "contract_data", changes[0].EntryType)
	assert.Len(t, changes[0].KeyXDR, 16)
}
