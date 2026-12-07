// Package reconciler periodically samples entries from the store and compares
// their liveUntilLedger against the live network via RPC getLedgerEntries.
// Drift is logged as a warning so operators can detect ingestion bugs early.
package reconciler

import (
	"context"
	"encoding/base64"
	"fmt"
	"math/rand"
	"time"

	"github.com/rs/zerolog"

	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

// Config holds configuration for the Reconciler.
type Config struct {
	// Network is the Stellar network name.
	Network string
	// SampleSize is the number of entries to sample per run (max 200, the RPC batch limit).
	SampleSize int
	// Interval is how often to run a reconciliation check.
	Interval time.Duration
}

// DriftRecord records a discrepancy between the store and the live network.
type DriftRecord struct {
	LedgerKeyHash    []byte
	StoredLiveUntil  *int64
	NetworkLiveUntil *int64
	ContractID       *string
}

// Reconciler samples entries and checks them against RPC.
type Reconciler struct {
	cfg    Config
	store  store.Store
	client *rpc.Client
	log    zerolog.Logger
}

// New creates a Reconciler.
func New(cfg Config, s store.Store, client *rpc.Client, log zerolog.Logger) *Reconciler {
	return &Reconciler{cfg: cfg, store: s, client: client, log: log}
}

// Run starts the reconciliation loop, running every cfg.Interval.
// It blocks until ctx is cancelled.
func (r *Reconciler) Run(ctx context.Context) error {
	r.log.Info().Dur("interval", r.cfg.Interval).Msg("reconciler started")
	if r.cfg.Interval <= 0 {
		r.log.Info().Msg("reconciler disabled (interval <= 0)")
		return nil
	}

	ticker := time.NewTicker(r.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			drifts, err := r.RunOnce(ctx)
			if err != nil {
				r.log.Error().Err(err).Msg("reconciliation run failed")
				continue
			}
			if len(drifts) > 0 {
				r.log.Warn().
					Int("drift_count", len(drifts)).
					Msg("reconciliation found drift between store and network")
				for _, d := range drifts {
					r.log.Warn().
						Bytes("key_hash", d.LedgerKeyHash).
						Interface("stored", d.StoredLiveUntil).
						Interface("network", d.NetworkLiveUntil).
						Msg("drift detected")
				}
			} else {
				r.log.Info().Int("sampled", r.cfg.SampleSize).Msg("reconciliation OK")
			}
		}
	}
}

// RunOnce performs a single reconciliation pass. It samples up to SampleSize
// entries, fetches their live state from RPC, and returns any discrepancies.
func (r *Reconciler) RunOnce(ctx context.Context) ([]*DriftRecord, error) {
	// Fetch a sample of live entries from the store.
	liveState := store.EntryStateLive
	entries, err := r.store.ListEntries(ctx, store.EntryFilter{
		State: &liveState,
		Limit: r.cfg.SampleSize * 10, // over-fetch so we can random-sample
	})
	if err != nil {
		return nil, fmt.Errorf("reconciler: list entries: %w", err)
	}

	// Random sample.
	sample := sampleEntries(entries, r.cfg.SampleSize)
	if len(sample) == 0 {
		return nil, nil
	}

	// Build RPC key list.
	keys := make([]string, 0, len(sample))
	for _, e := range sample {
		keys = append(keys, base64.StdEncoding.EncodeToString(e.KeyXDR))
	}

	// Fetch from RPC in batches of 200.
	networkMap := make(map[string]*int64, len(keys))
	for i := 0; i < len(keys); i += 200 {
		end := i + 200
		if end > len(keys) {
			end = len(keys)
		}
		result, err := r.client.GetLedgerEntries(ctx, keys[i:end])
		if err != nil {
			return nil, fmt.Errorf("reconciler: getLedgerEntries: %w", err)
		}
		for _, le := range result.Entries {
			networkMap[le.Key] = le.LiveUntilLedgerSeq
		}
	}

	// Compare.
	var drifts []*DriftRecord
	for idx, e := range sample {
		keyB64 := keys[idx]
		networkLiveUntil := networkMap[keyB64]

		if !liveUntilMatch(e.LiveUntilLedger, networkLiveUntil) {
			drifts = append(drifts, &DriftRecord{
				LedgerKeyHash:    xdr.HashBytesSlice(e.KeyXDR),
				StoredLiveUntil:  e.LiveUntilLedger,
				NetworkLiveUntil: networkLiveUntil,
				ContractID:       e.ContractID,
			})
		}
	}
	return drifts, nil
}

// liveUntilMatch reports whether the stored and network liveUntil values agree.
// A nil network value means the entry no longer exists on the network (evicted
// or deleted), which is a valid state transition.
func liveUntilMatch(stored, network *int64) bool {
	if stored == nil && network == nil {
		return true
	}
	if stored == nil || network == nil {
		return false
	}
	return *stored == *network
}

// sampleEntries returns at most n random entries from the slice.
func sampleEntries(entries []*store.Entry, n int) []*store.Entry {
	if len(entries) <= n {
		return entries
	}
	shuffled := make([]*store.Entry, len(entries))
	copy(shuffled, entries)
	rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	return shuffled[:n]
}
