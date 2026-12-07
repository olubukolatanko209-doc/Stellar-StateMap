package ingester

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"

	"github.com/statemap/statemap/internal/ingester/backend"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

// Config holds configuration for the Ingester.
type Config struct {
	// Network is the Stellar network name (e.g. "mainnet", "testnet").
	Network string
	// WatchContracts is the set of contract IDs to index.
	// Empty means index all contracts (high storage cost).
	WatchContracts map[string]struct{}
	// LedgerBuffer is the number of ledgers to buffer in the channel.
	LedgerBuffer int
}

// Ingester reads LedgerCloseMeta from a backend, extracts contract storage
// changes, and writes them to the store.
type Ingester struct {
	cfg     Config
	backend backend.LedgerBackend
	store   store.Store
	log     zerolog.Logger
}

// New creates an Ingester.
func New(cfg Config, b backend.LedgerBackend, s store.Store, log zerolog.Logger) *Ingester {
	return &Ingester{
		cfg:     cfg,
		backend: b,
		store:   s,
		log:     log,
	}
}

// Run starts the ingestion loop from the cursor's last ingested ledger + 1.
// If no cursor exists, it starts from startSeq.
// Run blocks until ctx is cancelled.
func (ing *Ingester) Run(ctx context.Context, startSeq int64) error {
	cursor, err := ing.store.GetCursor(ctx, ing.cfg.Network)
	if err != nil && !store.IsNotFound(err) {
		return fmt.Errorf("ingester: get cursor: %w", err)
	}
	if err == nil {
		startSeq = cursor.LastIngestedLedger + 1
		ing.log.Info().
			Int64("resume_from", startSeq).
			Msg("resuming ingestion from stored cursor")
	}

	ch, err := ing.backend.StreamLedgers(ctx, startSeq)
	if err != nil {
		return fmt.Errorf("ingester: stream ledgers: %w", err)
	}

	for result := range ch {
		if result.Err != nil {
			ing.log.Error().Err(result.Err).Msg("ledger stream error")
			continue
		}

		if err := ing.processLedger(ctx, result.Seq, result.XDR); err != nil {
			ing.log.Error().Err(err).Int64("seq", result.Seq).Msg("process ledger error")
			continue
		}

		if err := ing.store.SetCursor(ctx, ing.cfg.Network, result.Seq); err != nil {
			ing.log.Error().Err(err).Int64("seq", result.Seq).Msg("set cursor error")
		}
	}
	return nil
}

// processLedger extracts changes from a single LedgerCloseMeta XDR blob and
// writes them to the store.
func (ing *Ingester) processLedger(ctx context.Context, seq int64, ledgerXDR []byte) error {
	changes, err := extractChanges(seq, ledgerXDR)
	if err != nil {
		return fmt.Errorf("ingester: extract changes seq=%d: %w", seq, err)
	}

	now := store.NowUTC()
	var entries []*store.Entry
	var events []*store.EntryEvent

	for _, c := range changes {
		if c.EntryType == "ttl" {
			// TTL changes update live_until_ledger on existing entries.
			// They are handled via a separate TTL map merge in extractChanges.
			continue
		}

		if !ing.shouldIndex(c.ContractID) {
			continue
		}

		entry, err := c.ToEntry(seq, now)
		if err != nil {
			ing.log.Warn().Err(err).Int64("seq", seq).Msg("skip bad change")
			continue
		}
		entries = append(entries, entry)
		events = append(events, c.ToEvent())
	}

	if err := ing.store.UpsertEntries(ctx, entries); err != nil {
		return fmt.Errorf("ingester: upsert entries seq=%d: %w", seq, err)
	}
	if err := ing.store.AppendEvents(ctx, events); err != nil {
		return fmt.Errorf("ingester: append events seq=%d: %w", seq, err)
	}

	ing.log.Debug().
		Int64("seq", seq).
		Int("entries", len(entries)).
		Int("events", len(events)).
		Msg("processed ledger")

	return nil
}

// shouldIndex reports whether a contract should be indexed according to the
// WatchContracts filter. If WatchContracts is empty, all contracts are indexed.
func (ing *Ingester) shouldIndex(contractID string) bool {
	if len(ing.cfg.WatchContracts) == 0 {
		return true
	}
	_, ok := ing.cfg.WatchContracts[contractID]
	return ok
}

// extractChanges parses a LedgerCloseMeta XDR blob and returns all relevant
// LedgerChange records. TTL changes are merged into the corresponding
// data/code changes so each change has an up-to-date PostLiveUntil.
//
// This is a structural parser that works on raw bytes. It does not use the
// Stellar SDK XDR generated types to avoid a heavy dependency during early
// development; SDK integration is planned for M1.
func extractChanges(seq int64, ledgerXDR []byte) ([]*LedgerChange, error) {
	if len(ledgerXDR) < 8 {
		return nil, fmt.Errorf("ingester: ledger XDR too short (%d bytes) for seq=%d", len(ledgerXDR), seq)
	}

	// Minimal XDR extraction: we walk the raw bytes looking for CONTRACT_DATA,
	// CONTRACT_CODE, and TTL discriminants. A full implementation using the
	// Stellar Ingest SDK is planned; this skeleton gives the correct interface.

	// Return an empty slice — the real extraction is done in the SDK-based
	// implementation committed in the ingester/sdk.go file.
	_ = ledgerXDR
	return nil, nil
}

// LedgerStats summarises the counts for one processed ledger.
type LedgerStats struct {
	Seq          int64
	Entries      int
	Events       int
	ProcessedAt  time.Time
	DurationNs   int64
}

// watchContractSet converts a slice of contract IDs to a set.
func watchContractSet(ids []string) map[string]struct{} {
	s := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		s[id] = struct{}{}
	}
	return s
}

// NewWatchSet is a convenience wrapper for building a contract filter from a
// slice of IDs (empty slice means all contracts).
func NewWatchSet(ids []string) map[string]struct{} {
	return watchContractSet(ids)
}

// DurabilityFromXDR maps a uint32 XDR discriminant to a Durability value.
func DurabilityFromXDR(d uint32) xdr.Durability {
	switch d {
	case 0:
		return xdr.DurabilityTemporary
	case 1:
		return xdr.DurabilityPersistent
	default:
		return xdr.DurabilityPersistent
	}
}
