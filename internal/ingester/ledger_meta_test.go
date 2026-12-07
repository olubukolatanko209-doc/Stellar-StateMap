package ingester

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func metaWithVersion(v uint32) []byte {
	raw := make([]byte, 128)
	binary.BigEndian.PutUint32(raw[0:4], v)
	return raw
}

func TestLedgerCloseMetaVersion_v0(t *testing.T) {
	v, err := ledgerCloseMetaVersion(metaWithVersion(0))
	require.NoError(t, err)
	assert.Equal(t, 0, v)
}

func TestLedgerCloseMetaVersion_v2(t *testing.T) {
	v, err := ledgerCloseMetaVersion(metaWithVersion(2))
	require.NoError(t, err)
	assert.Equal(t, 2, v)
}

func TestLedgerCloseMetaVersion_unknown(t *testing.T) {
	_, err := ledgerCloseMetaVersion(metaWithVersion(3))
	assert.Error(t, err)
}

func TestLedgerCloseMetaVersion_shortInput(t *testing.T) {
	_, err := ledgerCloseMetaVersion([]byte{0x00})
	assert.Error(t, err)
}

func TestSupportsEvictions(t *testing.T) {
	assert.False(t, SupportsEvictions(0))
	assert.False(t, SupportsEvictions(1))
	assert.True(t, SupportsEvictions(2))
}

func TestSupportsRestores(t *testing.T) {
	assert.False(t, SupportsRestores(1))
	assert.True(t, SupportsRestores(2))
}

func TestIsProtocol23Plus(t *testing.T) {
	assert.False(t, IsProtocol23Plus(22))
	assert.True(t, IsProtocol23Plus(23))
	assert.True(t, IsProtocol23Plus(24))
}
