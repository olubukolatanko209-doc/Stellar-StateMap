package ingester

import (
	"testing"

	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
)

func TestShouldIndex_emptyWatchSet(t *testing.T) {
	ing := &Ingester{cfg: Config{WatchContracts: map[string]struct{}{}}}
	assert.True(t, ing.shouldIndex("CABC"))
	assert.True(t, ing.shouldIndex("CDEF"))
	assert.True(t, ing.shouldIndex(""))
}

func TestShouldIndex_withFilter(t *testing.T) {
	ing := &Ingester{cfg: Config{
		WatchContracts: map[string]struct{}{
			"CABC": {},
			"CDEF": {},
		},
	}}
	assert.True(t, ing.shouldIndex("CABC"))
	assert.True(t, ing.shouldIndex("CDEF"))
	assert.False(t, ing.shouldIndex("CGHI"))
}

func TestNewWatchSet(t *testing.T) {
	s := NewWatchSet([]string{"CABC", "CDEF", "CABC"})
	assert.Len(t, s, 2) // deduped
	_, ok := s["CABC"]
	assert.True(t, ok)
}

func TestNewWatchSet_empty(t *testing.T) {
	s := NewWatchSet(nil)
	assert.Empty(t, s)
}

func TestDurabilityFromXDR(t *testing.T) {
	assert.Equal(t, xdr.DurabilityTemporary, DurabilityFromXDR(0))
	assert.Equal(t, xdr.DurabilityPersistent, DurabilityFromXDR(1))
	assert.Equal(t, xdr.DurabilityPersistent, DurabilityFromXDR(99)) // unknown → persistent
}

func TestExtractChanges_shortXDR(t *testing.T) {
	_, err := extractChanges(1, []byte{0x01, 0x02})
	assert.Error(t, err)
}

func TestExtractChanges_emptyResult(t *testing.T) {
	// A minimal-length XDR that passes the length check but has no contract entries.
	xdrBytes := make([]byte, 100)
	changes, err := extractChanges(1, xdrBytes)
	assert.NoError(t, err)
	assert.Nil(t, changes)
}
