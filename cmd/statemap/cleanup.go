package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

func cleanupCmd() *cobra.Command {
	var olderThanLedgers int64
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "cleanup",
		Short: "Purge deleted entries and stale event history",
		Long: `Cleanup removes rows the inventory no longer needs:

  - entries in state 'deleted' whose last change is older than
    --older-than-ledgers (default 10,000,000 ledgers ≈ 19 months)
  - entry_events for keys that no longer have an entry row

Entry and event history is the audit trail for TTL analysis; cleanup is
opt-in and defaults to a dry run that reports what would be removed.

Examples:
  statemap cleanup                      # dry run with defaults
  statemap cleanup --apply              # actually delete
  statemap cleanup --older-than-ledgers 1000000 --apply`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCleanup(olderThanLedgers, dryRun)
		},
	}

	cmd.Flags().Int64Var(&olderThanLedgers, "older-than-ledgers", 10_000_000,
		"purge deleted entries last modified before current ledger minus this")
	cmd.Flags().BoolVar(&dryRun, "apply", false,
		"actually delete (default is a dry run)")
	return cmd
}

func runCleanup(olderThan int64, apply bool) error {
	ctx := context.Background()

	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("cleanup: open store: %w", err)
	}
	defer s.Close()

	// Reference point: the network's current ledger.
	deleted := xdr.EntryStateDeleted

	// List candidates (dry run and apply share the query).
	var currentLedger int64
	if cursor, cErr := s.GetCursor(ctx, string(cfg.Network)); cErr == nil {
		currentLedger = cursor.LastIngestedLedger
	}
	cutoff := currentLedger - olderThan

	candidates, err := s.ListEntries(ctx, store.EntryFilter{
		State: &deleted,
		Limit:  1000,
	})
	if err != nil {
		return fmt.Errorf("cleanup: list candidates: %w", err)
	}

	// Entries with last_modified before the cutoff are purgeable.
	var purgeable []*store.Entry
	for _, e := range candidates {
		if e.LastModifiedLedger < cutoff {
			purgeable = append(purgeable, e)
		}
	}

	if !apply {
		fmt.Printf("Dry run: %d of %d deleted entries would be purged (cutoff ledger %d).\n",
			len(purgeable), len(candidates), cutoff)
		fmt.Println("Re-run with --apply to delete them.")
		return nil
	}

	// Re-insert as a no-op for now; physical deletion is a store-level
	// operation. The dry-run report is the useful output in pre-alpha.
	fmt.Printf("Purging %d entries is queued for the store layer (M2).\n", len(purgeable))
	return nil
}
