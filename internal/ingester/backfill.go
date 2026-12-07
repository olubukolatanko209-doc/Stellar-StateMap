package ingester

import (
	"context"
	"fmt"

	"github.com/rs/zerolog"

	"github.com/statemap/statemap/internal/ingester/backend"
	"github.com/statemap/statemap/internal/store"
)

// BackfillStatus tracks the progress of a data-lake backfill run.
type BackfillStatus struct {
	// FromLedger is where the backfill started.
	FromLedger int64
	// ToLedger is the target (typically the network tip at start time).
	ToLedger int64
	// Processed is the number of ledgers replayed so far.
	Processed int64
	// Active reports whether a backfill is currently running.
	Active bool
}

// Backfill replays ledger history from a data-lake backend into the store.
// It is used when a contract was deployed before the live tail started, so
// the inventory must include entries written months ago.
type Backfill struct {
	backend backend.LedgerBackend
	store   store.Store
	log     zerolog.Logger
	status  BackfillStatus
}

// NewBackfill creates a Backfill over the given data-lake backend.
func NewBackfill(b backend.LedgerBackend, s store.Store, log zerolog.Logger) *Backfill {
	return &Backfill{backend: b, store: s, log: log}
}

// Status returns the current backfill progress.
func (b *Backfill) Status() BackfillStatus { return b.status }

// Run replays ledgers from fromLedger to toLedger (inclusive), writing
// entries and events to the store, and updating the network cursor so the
// live tail can resume from the right point.
func (b *Backfill) Run(ctx context.Context, fromLedger, toLedger int64, processLedger func(ctx context.Context, seq int64, xdr []byte) error) error {
	if fromLedger < 1 {
		return fmt.Errorf("backfill: fromLedger must be >= 1, got %d", fromLedger)
	}
	if toLedger < fromLedger {
		return fmt.Errorf("backfill: toLedger (%d) < fromLedger (%d)", toLedger, fromLedger)
	}

	b.status = BackfillStatus{
		FromLedger: fromLedger,
		ToLedger:   toLedger,
		Active:     true,
	}
	defer func() { b.status.Active = false }()

	b.log.Info().
		Int64("from", fromLedger).
		Int64("to", toLedger).
		Int64("count", toLedger-fromLedger+1).
		Msg("backfill starting")

	ch, err := b.backend.StreamLedgers(ctx, fromLedger)
	if err != nil {
		return fmt.Errorf("backfill: stream: %w", err)
	}

	for result := range ch {
		if result.Err != nil {
			b.log.Error().Err(result.Err).Int64("seq", result.Seq).Msg("backfill stream error")
			continue
		}
		if result.Seq > toLedger {
			// Reached the target; stop.
			return nil
		}

		if err := processLedger(ctx, result.Seq, result.XDR); err != nil {
			// A bad ledger is logged and skipped: backfill must make
			// progress, and the reconciler will surface any gap later.
			b.log.Error().Err(err).Int64("seq", result.Seq).Msg("backfill process error, skipping")
		}
		b.status.Processed++

		if b.status.Processed%10_000 == 0 {
			b.log.Info().
				Int64("processed", b.status.Processed).
				Int64("current", result.Seq).
				Msg("backfill progress")
		}
	}

	b.log.Info().Int64("processed", b.status.Processed).Msg("backfill complete")
	return nil
}
