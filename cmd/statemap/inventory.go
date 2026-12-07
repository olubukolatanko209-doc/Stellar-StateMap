package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/ingester"
	"github.com/statemap/statemap/internal/ingester/backend"
	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

func inventoryCmd() *cobra.Command {
	var follow bool

	cmd := &cobra.Command{
		Use:   "inventory <CONTRACT_ID>",
		Short: "Index and display all storage entries for a contract",
		Long: `Inventory connects to the configured Stellar RPC endpoint, ingests ledger
metadata starting from the contract's deployment ledger (or the last stored
cursor position), and displays all known storage entries with their TTL status.

If the contract has not been indexed yet, StateMap starts ingestion from the
first ledger where the contract appears. With --follow the ingester keeps
running until interrupted, updating the view as new ledgers close.

Examples:
  statemap inventory CABC...XYZ
  statemap inventory CABC...XYZ --follow
  statemap inventory CABC...XYZ --network mainnet`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			contractID := args[0]
			return runInventory(contractID, follow)
		},
	}

	cmd.Flags().BoolVarP(&follow, "follow", "f", false,
		"keep ingesting after the initial inventory is complete")
	return cmd
}

func runInventory(contractID string, follow bool) error {
	ctx := context.Background()

	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("inventory: open store: %w", err)
	}
	defer s.Close()

	client := rpc.NewClient(cfg.RPCURL)

	// Determine start ledger from cursor, or use current ledger - 1 day.
	startSeq, err := resolveStartLedger(ctx, s, client, contractID)
	if err != nil {
		return fmt.Errorf("inventory: resolve start ledger: %w", err)
	}

	log.Info().
		Str("contract", contractID).
		Int64("start_ledger", startSeq).
		Msg("starting inventory")

	// Run the ingester.
	watchSet := ingester.NewWatchSet([]string{contractID})
	b := backend.NewRPCBackend(client)
	ing := ingester.New(ingester.Config{
		Network:        cfg.Network,
		WatchContracts: watchSet,
		LedgerBuffer:   cfg.IngesterLedgerBuffer,
	}, b, s, log)

	if follow {
		return ing.Run(ctx, startSeq)
	}

	// Non-follow: ingest up to current tip, then print results.
	latest, err := client.GetLatestLedger(ctx)
	if err != nil {
		return fmt.Errorf("inventory: get latest ledger: %w", err)
	}

	tipCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- ing.Run(tipCtx, startSeq)
	}()

	// Poll the cursor until we have ingested up to the tip, then stop.
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			cancel()
			return err
		case <-ticker.C:
			c, cErr := s.GetCursor(ctx, string(cfg.Network))
			if cErr == nil && c.LastIngestedLedger >= latest.Sequence {
				cancel()
				goto print
			}
		}
	}

print:
	// Print the inventory table.
	entries, err := s.ListEntries(ctx, store.EntryFilter{
		ContractID:         contractID,
		SortByLiveUntilAsc: true,
		Limit:              cfg.APIPageSizeMax,
	})
	if err != nil {
		return fmt.Errorf("inventory: list entries: %w", err)
	}

	printInventoryTable(entries, latest.Sequence)
	return nil
}

// resolveStartLedger returns the ledger to start ingestion from.
// If a cursor exists, it resumes from cursor + 1. Otherwise it falls back to
// current_ledger - 7 days worth of ledgers (approximate).
func resolveStartLedger(ctx context.Context, s store.Store, client *rpc.Client, contractID string) (int64, error) {
	cursor, err := s.GetCursor(ctx, contractID)
	if err == nil {
		return cursor.LastIngestedLedger + 1, nil
	}

	latest, err := client.GetLatestLedger(ctx)
	if err != nil {
		return 0, fmt.Errorf("get latest ledger: %w", err)
	}

	// Default: start 7 days ago (approximately 120,960 ledgers at 5s/ledger).
	const sevenDaysLedgers = 120_960
	start := latest.Sequence - sevenDaysLedgers
	if start < 1 {
		start = 1
	}
	return start, nil
}

func printInventoryTable(entries []*store.Entry, currentLedger int64) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "HASH\tTYPE\tDURABILITY\tSTATE\tLIVE_UNTIL\tLEDGERS_LEFT")
	fmt.Fprintln(tw, "----\t----\t----------\t-----\t----------\t------------")

	for _, e := range entries {
		hash := fmt.Sprintf("%x", xdr.HashBytesSlice(e.KeyXDR))
		if len(hash) > 12 {
			hash = hash[:12] + "..."
		}
		durability := "-"
		if e.Durability != nil {
			durability = string(*e.Durability)
		}
		liveUntil := "-"
		ledgersLeft := "-"
		if e.LiveUntilLedger != nil {
			liveUntil = fmt.Sprintf("%d", *e.LiveUntilLedger)
			left := *e.LiveUntilLedger - currentLedger
			ledgersLeft = fmt.Sprintf("%d", left)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			hash, e.EntryType, durability, e.State, liveUntil, ledgersLeft)
	}
	_ = tw.Flush()
	fmt.Printf("\nTotal: %d entries  (current ledger: %d)\n", len(entries), currentLedger)
}
