package main

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/store"
)

func historyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "history <LEDGER_KEY_HASH>",
		Short: "Show the lifecycle history of a single entry",
		Long: `History prints the append-only event log for one storage entry,
identified by the hex-encoded SHA-256 hash of its XDR LedgerKey.

Events include created, updated, ttl_extended, evicted, restored, and deleted.

The hash can be found in the inventory listing (the HASH column) or via
GET /v1/entries/{hash}.

Examples:
  statemap history 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHistory(args[0])
		},
	}
}

func runHistory(hashHex string) error {
	hashBytes, err := hex.DecodeString(hashHex)
	if err != nil {
		return fmt.Errorf("history: invalid hex hash: %w", err)
	}
	if len(hashBytes) != 32 {
		return fmt.Errorf("history: hash must decode to 32 bytes, got %d", len(hashBytes))
	}

	ctx := context.Background()
	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("history: open store: %w", err)
	}
	defer s.Close()

	events, err := s.ListEvents(ctx, hashBytes)
	if err != nil {
		return fmt.Errorf("history: list events: %w", err)
	}

	if len(events) == 0 {
		fmt.Println("No events recorded for this entry. It may not be indexed yet.")
		return nil
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "LEDGER\tEVENT\tTX_HASH\tOLD_UNTIL\tNEW_UNTIL")
	fmt.Fprintln(tw, "------\t-----\t-------\t----------\t----------")

	for _, ev := range events {
		txHash := "—"
		if ev.TxHash != nil && len(ev.TxHash) > 0 {
			txHash = base64.StdEncoding.EncodeToString(ev.TxHash)
			if len(txHash) > 12 {
				txHash = txHash[:12] + "…"
			}
		}
		oldUntil := "—"
		if ev.OldLiveUntil != nil {
			oldUntil = fmt.Sprintf("%d", *ev.OldLiveUntil)
		}
		newUntil := "—"
		if ev.NewLiveUntil != nil {
			newUntil = fmt.Sprintf("%d", *ev.NewLiveUntil)
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n",
			ev.LedgerSeq, ev.Event, txHash, oldUntil, newUntil)
	}
	_ = tw.Flush()
	fmt.Printf("\nTotal: %d events\n", len(events))
	return nil
}
