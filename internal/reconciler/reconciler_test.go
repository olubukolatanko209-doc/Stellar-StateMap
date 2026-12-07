package reconciler

import (
	"testing"

	"github.com/statemap/statemap/internal/store"
	"github.com/stretchr/testify/assert"
)

func ptr64(v int64) *int64 { return &v }

func TestLiveUntilMatch(t *testing.T) {
	assert.True(t, liveUntilMatch(nil, nil))
	assert.True(t, liveUntilMatch(ptr64(100), ptr64(100)))
	assert.False(t, liveUntilMatch(ptr64(100), ptr64(200)))
	assert.False(t, liveUntilMatch(ptr64(100), nil))
	assert.False(t, liveUntilMatch(nil, ptr64(100)))
}

func TestSampleEntries_underLimit(t *testing.T) {
	entries := make([]*store.Entry, 5)
	sample := sampleEntries(entries, 10)
	assert.Len(t, sample, 5)
}

func TestSampleEntries_overLimit(t *testing.T) {
	entries := make([]*store.Entry, 100)
	sample := sampleEntries(entries, 10)
	assert.Len(t, sample, 10)
}

func TestSampleEntries_exact(t *testing.T) {
	entries := make([]*store.Entry, 10)
	sample := sampleEntries(entries, 10)
	assert.Len(t, sample, 10)
}

func TestSampleEntries_empty(t *testing.T) {
	sample := sampleEntries(nil, 10)
	assert.Len(t, sample, 0)
}
