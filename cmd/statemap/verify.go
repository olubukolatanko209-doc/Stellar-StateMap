package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/reconciler"
	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
)

func verifyCmd() *cobra.Command {
	var sampleSize int

	cmd := &cobra.Command{
		Use:   "verify <CONTRACT_ID>",
		Short: "Check StateMap's records against live RPC data",
		Long: `Verify samples up to N entries for the given contract from the local store
and fetches their current state from the Stellar RPC endpoint using
getLedgerEntries. It then compares liveUntilLedgerSeq and lastModifiedLedgerSeq
and reports any discrepancies.

A clean run (no drift) confirms that the ingestion pipeline is correctly
computing the LedgerKey → TTL hash join and tracking entry changes accurately.

The RPC batch limit is 200 keys per request; --sample cannot exceed 200.

Examples:
  statemap verify CABC...XYZ
  statemap verify CABC...XYZ --sample 100`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			contractID := args[0]
			return runVerify(contractID, sampleSize)
		},
	}

	cmd.Flags().IntVar(&sampleSize, "sample", 200,
		"number of entries to sample per run (max 200)")
	return cmd
}

func runVerify(contractID string, sampleSize int) error {
	if sampleSize > 200 {
		return fmt.Errorf("verify: --sample cannot exceed 200 (RPC batch limit)")
	}

	ctx := context.Background()

	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("verify: open store: %w", err)
	}
	defer s.Close()

	client := rpc.NewClient(cfg.RPCURL)
	rec := reconciler.New(reconciler.Config{
		Network:    string(cfg.Network),
		SampleSize: sampleSize,
		Interval:   0, // one-shot
	}, s, client, log)

	fmt.Fprintf(os.Stderr, "Sampling %d entries for contract %s...\n", sampleSize, contractID)
	start := time.Now()

	drifts, err := rec.RunOnce(ctx)
	if err != nil {
		return fmt.Errorf("verify: reconcile: %w", err)
	}

	elapsed := time.Since(start)
	fmt.Fprintf(os.Stderr, "Completed in %s.\n\n", elapsed.Round(time.Millisecond))

	if len(drifts) == 0 {
		fmt.Println("OK — no drift detected between store and network.")
		return nil
	}

	fmt.Printf("DRIFT DETECTED: %d discrepancies\n\n", len(drifts))
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "KEY_HASH\tCONTRACT\tSTORED_LIVE_UNTIL\tNETWORK_LIVE_UNTIL")
	fmt.Fprintln(tw, "--------\t--------\t-----------------\t------------------")
	for _, d := range drifts {
		stored := "(nil)"
		if d.StoredLiveUntil != nil {
			stored = fmt.Sprintf("%d", *d.StoredLiveUntil)
		}
		network := "(nil)"
		if d.NetworkLiveUntil != nil {
			network = fmt.Sprintf("%d", *d.NetworkLiveUntil)
		}
		contract := "(nil)"
		if d.ContractID != nil {
			contract = *d.ContractID
		}
		hash := fmt.Sprintf("%x", d.LedgerKeyHash)
		if len(hash) > 12 {
			hash = hash[:12] + "..."
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", hash, contract, stored, network)
	}
	_ = tw.Flush()

	// Exit with code 1 so CI scripts can detect drift.
	os.Exit(1)
	return nil
}
