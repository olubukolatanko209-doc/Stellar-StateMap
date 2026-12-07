package ingester

import (
	"sync"
	"time"
)

// Stats collects runtime metrics for the ingester, exposed via the API
// health endpoint and (planned M6) Prometheus.
type Stats struct {
	mu sync.Mutex

	// LedgersProcessed is the total number of ledgers ingested since start.
	LedgersProcessed int64

	// ChangesExtracted is the total number of entry changes extracted.
	ChangesExtracted int64

	// EntriesWritten is the total number of entry rows written.
	EntriesWritten int64

	// EventsAppended is the total number of lifecycle events appended.
	EventsAppended int64

	// Errors is the total number of processing errors.
	Errors int64

	// StartedAt is when the ingester started.
	StartedAt time.Time

	// LastLedgerAt is when the last ledger was processed.
	LastLedgerAt time.Time

	// LastLedgerSeq is the sequence of the last processed ledger.
	LastLedgerSeq int64
}

// NewStats creates a zeroed Stats with StartedAt set to now.
func NewStats() *Stats {
	return &Stats{StartedAt: time.Now().UTC()}
}

// RecordLedger increments counters for one processed ledger.
func (s *Stats) RecordLedger(seq int64, entries, events int, elapsed time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LedgersProcessed++
	s.EntriesWritten += int64(entries)
	s.EventsAppended += int64(events)
	s.LastLedgerAt = time.Now().UTC()
	s.LastLedgerSeq = seq
}

// RecordError increments the error counter.
func (s *Stats) RecordError() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Errors++
}

// RecordChanges adds extracted change count.
func (s *Stats) RecordChanges(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ChangesExtracted += int64(n)
}

// Snapshot returns a copy of the current stats.
func (s *Stats) Snapshot() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Stats{
		LedgersProcessed: s.LedgersProcessed,
		ChangesExtracted: s.ChangesExtracted,
		EntriesWritten:   s.EntriesWritten,
		EventsAppended:    s.EventsAppended,
		Errors:            s.Errors,
		StartedAt:         s.StartedAt,
		LastLedgerAt:      s.LastLedgerAt,
		LastLedgerSeq:     s.LastLedgerSeq,
	}
}
