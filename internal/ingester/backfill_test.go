package ingester

import (
	"context"
	"fmt"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/statemap/statemap/internal/ingester/backend"
	"github.com/statemap/statemap/internal/store"
)

func TestBackfill_Run_replaysRange(t *testing.T) {
	mem := backend.NewMemoryBackend()
	for seq := int64(100); seq <= 110; seq++ {
		mem.AddLedger(seq, []byte(fmt.Sprintf("ledger-%d", seq)))
	}

	s := store.NewMockStore()
	b := NewBackfill(mem, s, zerolog.Nop())

	processed := 0
	err := b.Run(context.Background(), 100, 105, func(ctx context.Context, seq int64, xdr []byte) error {
		processed++
		assert.Equal(t, fmt.Sprintf("ledger-%d", seq), string(xdr))
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 6, processed) // 100..105 inclusive

	assert.Equal(t, int64(6), b.Status().Processed)
	assert.False(t, b.Status().Active)
}

func TestBackfill_Run_invalidRange(t *testing.T) {
	b := NewBackfill(backend.NewMemoryBackend(), store.NewMockStore(), zerolog.Nop())

	err := b.Run(context.Background(), 10, 5, nil)
	assert.Error(t, err)

	err = b.Run(context.Background(), 0, 5, nil)
	assert.Error(t, err)
}

func TestBackfill_Run_skipsBadLedgers(t *testing.T) {
	mem := backend.NewMemoryBackend()
	for seq := int64(1); seq <= 3; seq++ {
		mem.AddLedger(seq, []byte("x"))
	}

	b := NewBackfill(mem, store.NewMockStore(), zerolog.Nop())

	err := b.Run(context.Background(), 1, 3, func(ctx context.Context, seq int64, xdr []byte) error {
		if seq == 2 {
			return fmt.Errorf("synthetic parse failure")
		}
		return nil
	})
	require.NoError(t, err) // bad ledgers are skipped, not fatal
	assert.Equal(t, int64(3), b.Status().Processed)
}

func TestBackfill_Status(t *testing.T) {
	b := NewBackfill(backend.NewMemoryBackend(), store.NewMockStore(), zerolog.Nop())
	st := b.Status()
	assert.False(t, st.Active)
	assert.Equal(t, int64(0), st.Processed)
}
