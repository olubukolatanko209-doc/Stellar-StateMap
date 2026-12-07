// Package watchdog monitors the local inventory for entries approaching
// expiry and invokes registered notifiers. It is the in-process equivalent
// of a cron over `statemap expiring`, without requiring the CLI.
package watchdog

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

// Notifier receives alerts about entries approaching expiry.
type Notifier interface {
	// NotifyExpiring is called once per check when entries are within
	// the warning window. The implementation decides what to do
	// (log, send to a webhook, write to a file).
	NotifyExpiring(ctx context.Context, alert *Alert) error
}

// Alert carries one watchdog trigger.
type Alert struct {
	// ContractID is the affected contract (empty when multiple).
	ContractID string
	// Count is the number of entries in the window.
	Count int
	// WithinLedgers is the warning window in ledgers.
	WithinLedgers int64
	// CurrentLedger is the ledger the alert was evaluated at.
	CurrentLedger int64
	// TriggeredAt is the wall-clock time.
	TriggeredAt time.Time
}

// Config holds watchdog configuration.
type Config struct {
	// CheckInterval is how often to evaluate the window.
	CheckInterval time.Duration
	// WithinLedgers is the warning window, in ledgers from the current tip.
	WithinLedgers int64
}

// Watchdog periodically queries the store for soon-to-expire entries.
type Watchdog struct {
	cfg       Config
	store     store.Store
	client    *rpc.Client
	notifiers []Notifier
	log       zerolog.Logger
}

// New creates a Watchdog with the given notifiers.
func New(cfg Config, s store.Store, client *rpc.Client, log zerolog.Logger, notifiers ...Notifier) *Watchdog {
	return &Watchdog{
		cfg:       cfg,
		store:     s,
		client:    client,
		notifiers: notifiers,
		log:       log,
	}
}

// Run starts the check loop. It blocks until ctx is cancelled.
func (w *Watchdog) Run(ctx context.Context) error {
	if w.cfg.CheckInterval <= 0 {
		w.log.Info().Msg("watchdog disabled (interval <= 0)")
		return nil
	}
	if w.cfg.WithinLedgers <= 0 {
		w.log.Info().Msg("watchdog disabled (window <= 0)")
		return nil
	}

	ticker := time.NewTicker(w.cfg.CheckInterval)
	defer ticker.Stop()

	w.log.Info().
		Dur("interval", w.cfg.CheckInterval).
		Int64("within_ledgers", w.cfg.WithinLedgers).
		Msg("watchdog started")

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := w.checkOnce(ctx); err != nil {
				w.log.Error().Err(err).Msg("watchdog check failed")
			}
		}
	}
}

// checkOnce runs one evaluation and fans out to notifiers.
func (w *Watchdog) checkOnce(ctx context.Context) error {
	var currentLedger int64
	if w.client != nil {
		if latest, err := w.client.GetLatestLedger(ctx); err == nil {
			currentLedger = latest.Sequence
		}
	}
	if currentLedger == 0 {
		if cursor, err := w.store.GetCursor(ctx, ""); err == nil {
			currentLedger = cursor.LastIngestedLedger
		}
	}
	if currentLedger == 0 {
		return nil
	}

	cutoff := currentLedger + w.cfg.WithinLedgers

	live := xdr.EntryStateLive
	entries, err := w.store.ListEntries(ctx, store.EntryFilter{
		State:                 &live,
		ExpiringWithinLedgers: &cutoff,
		SortByLiveUntilAsc:    true,
	})
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		return nil
	}

	alert := &Alert{
		Count:         len(entries),
		WithinLedgers: w.cfg.WithinLedgers,
		CurrentLedger: currentLedger,
		TriggeredAt:   time.Now().UTC(),
	}

	for _, n := range w.notifiers {
		if err := n.NotifyExpiring(ctx, alert); err != nil {
			w.log.Error().Err(err).Msg("notifier failed")
		}
	}
	return nil
}
