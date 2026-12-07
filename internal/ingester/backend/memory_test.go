package backend

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryBackend_GetLedger(t *testing.T) {
	m := NewMemoryBackend()
	m.AddLedger(100, []byte("ledger-100"))

	raw, err := m.GetLedger(context.Background(), 100)
	require.NoError(t, err)
	assert.Equal(t, []byte("ledger-100"), raw)

	_, err = m.GetLedger(context.Background(), 101)
	assert.True(t, IsLedgerNotFound(err))
}

func TestMemoryBackend_LatestLedger(t *testing.T) {
	m := NewMemoryBackend()

	_, err := m.LatestLedger(context.Background())
	assert.Error(t, err) // no ledgers

	m.AddLedger(50, []byte("a"))
	m.AddLedger(200, []byte("b"))
	m.AddLedger(120, []byte("c"))

	latest, err := m.LatestLedger(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(200), latest)
}

func TestMemoryBackend_StreamLedgers_ordered(t *testing.T) {
	m := NewMemoryBackend()
	m.AddLedger(30, []byte("c"))
	m.AddLedger(10, []byte("a"))
	m.AddLedger(20, []byte("b"))

	ch, err := m.StreamLedgers(context.Background(), 10)
	require.NoError(t, err)

	var seqs []int64
	for result := range ch {
		require.NoError(t, result.Err)
		seqs = append(seqs, result.Seq)
	}
	assert.Equal(t, []int64{10, 20, 30}, seqs)
}

func TestMemoryBackend_StreamLedgers_startSeq(t *testing.T) {
	m := NewMemoryBackend()
	m.AddLedger(10, []byte("a"))
	m.AddLedger(20, []byte("b"))
	m.AddLedger(30, []byte("c"))

	ch, err := m.StreamLedgers(context.Background(), 20)
	require.NoError(t, err)

	var seqs []int64
	for result := range ch {
		seqs = append(seqs, result.Seq)
	}
	assert.Equal(t, []int64{20, 30}, seqs)
}

func TestMemoryBackend_StreamLedgers_cancel(t *testing.T) {
	m := NewMemoryBackend()
	for i := int64(0); i < 100; i++ {
		m.AddLedger(i, []byte{byte(i)})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	ch, err := m.StreamLedgers(ctx, 0)
	require.NoError(t, err)
	for range ch {
	}
}
