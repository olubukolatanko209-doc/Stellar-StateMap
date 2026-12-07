package backend

import (
	"context"
	"fmt"
	"sort"
)

// MemoryBackend is an in-memory LedgerBackend for tests. It serves
// pre-registered ledgers in sequence and reports a configurable latest.
type MemoryBackend struct {
	ledgers map[int64][]byte
}

// NewMemoryBackend creates an empty MemoryBackend.
func NewMemoryBackend() *MemoryBackend {
	return &MemoryBackend{ledgers: make(map[int64][]byte)}
}

// AddLedger registers a ledger blob for a sequence.
func (m *MemoryBackend) AddLedger(seq int64, xdr []byte) {
	m.ledgers[seq] = xdr
}

// GetLedger returns the registered blob for a sequence.
func (m *MemoryBackend) GetLedger(_ context.Context, seq int64) ([]byte, error) {
	raw, ok := m.ledgers[seq]
	if !ok {
		return nil, ErrLedgerNotFound
	}
	return raw, nil
}

// LatestLedger returns the highest registered sequence.
func (m *MemoryBackend) LatestLedger(_ context.Context) (int64, error) {
	if len(m.ledgers) == 0 {
		return 0, fmt.Errorf("memory backend: no ledgers registered")
	}
	seqs := m.Sequences()
	return seqs[len(seqs)-1], nil
}

// Sequences returns all registered sequences in ascending order.
func (m *MemoryBackend) Sequences() []int64 {
	seqs := make([]int64, 0, len(m.ledgers))
	for seq := range m.ledgers {
		seqs = append(seqs, seq)
	}
	sort.Slice(seqs, func(i, j int) bool { return seqs[i] < seqs[j] })
	return seqs
}

// StreamLedgers streams registered ledgers in sequence order.
// The channel closes when all registered ledgers have been delivered
// (or the context is cancelled).
func (m *MemoryBackend) StreamLedgers(ctx context.Context, startSeq int64) (<-chan LedgerResult, error) {
	ch := make(chan LedgerResult, 100)

	go func() {
		defer close(ch)
		for _, seq := range m.Sequences() {
			if seq < startSeq {
				continue
			}
			select {
			case ch <- LedgerResult{Seq: seq, XDR: m.ledgers[seq]}:
			case <-ctx.Done():
				return
			}
		}
	}()

	return ch, nil
}

// Close is a no-op.
func (m *MemoryBackend) Close() error { return nil }
