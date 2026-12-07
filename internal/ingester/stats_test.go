package ingester

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestStats_RecordLedger(t *testing.T) {
	s := NewStats()
	s.RecordLedger(100, 10, 5, time.Millisecond)
	s.RecordLedger(101, 3, 1, time.Millisecond)

	snap := s.Snapshot()
	assert.Equal(t, int64(2), snap.LedgersProcessed)
	assert.Equal(t, int64(13), snap.EntriesWritten)
	assert.Equal(t, int64(6), snap.EventsAppended)
	assert.Equal(t, int64(101), snap.LastLedgerSeq)
}

func TestStats_RecordError(t *testing.T) {
	s := NewStats()
	s.RecordError()
	s.RecordError()
	assert.Equal(t, int64(2), s.Snapshot().Errors)
}

func TestStats_RecordChanges(t *testing.T) {
	s := NewStats()
	s.RecordChanges(50)
	s.RecordChanges(20)
	assert.Equal(t, int64(70), s.Snapshot().ChangesExtracted)
}

func TestStats_ConcurrentAccess(t *testing.T) {
	s := NewStats()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.RecordLedger(1, 1, 1, 0)
			s.RecordError()
		}()
	}
	wg.Wait()

	snap := s.Snapshot()
	assert.Equal(t, int64(100), snap.LedgersProcessed)
	assert.Equal(t, int64(100), snap.Errors)
}

func TestStats_SnapshotIsCopy(t *testing.T) {
	s := NewStats()
	s.RecordLedger(1, 1, 1, 0)
	snap := s.Snapshot()

	s.RecordLedger(2, 1, 1, 0)
	// Snapshot is unaffected.
	assert.Equal(t, int64(1), snap.LedgersProcessed)
	assert.Equal(t, int64(2), s.Snapshot().LedgersProcessed)
}
