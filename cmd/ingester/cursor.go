package main

import (
	"context"

	"github.com/statemap/statemap/internal/store"
)

// CursorManager centralises cursor resolution for the ingester daemon.
// It encapsulates the resume-vs-fresh-start decision so main stays small.
type CursorManager struct {
	// network is the Stellar network name for cursor storage.
	network string
	// defaultLookback is how far back a fresh start goes, in ledgers.
	defaultLookback int64
}

// NewCursorManager creates a CursorManager with a default 7-day lookback
// (approximately 120,960 ledgers at 5 seconds per ledger).
func NewCursorManager(network string) *CursorManager {
	return &CursorManager{
		network:         network,
		defaultLookback: 120_960,
	}
}

// WithLookback overrides the default fresh-start lookback.
func (c *CursorManager) WithLookback(ledgers int64) *CursorManager {
	c.defaultLookback = ledgers
	return c
}

// StartLedger returns the ledger sequence to start ingestion from:
//   - If a cursor exists: cursor.LastIngestedLedger + 1 (resume)
//   - Otherwise: latestLedger - defaultLookback, clamped to >= 1 (fresh start)
//
// The resumed flag reports which path was taken.
func (c *CursorManager) StartLedger(ctx context.Context, s store.Store, latestLedger int64) (start int64, resumed bool) {
	cursor, err := s.GetCursor(ctx, c.network)
	if err == nil {
		return cursor.LastIngestedLedger + 1, true
	}
	start = latestLedger - c.defaultLookback
	if start < 1 {
		start = 1
	}
	return start, false
}
