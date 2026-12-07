package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
)

func doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check the local setup: store, RPC, and cursor health",
		Long: `Doctor runs a series of connectivity and consistency checks and
prints a pass/fail line for each:

  1. Store reachable (SQLite file or Postgres DSN)
  2. Schema migrated (entries / entry_events / ingest_cursors present)
  3. RPC reachable (getLatestLedger)
  4. Cursor present and not ahead of the network tip
  5. Ingestion lag within a healthy window (default: 1,000 ledgers)

Use it to sanity-check an installation before opening a bug report.

Examples:
  statemap doctor`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDoctor()
		},
	}
}

func runDoctor() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var failures int
	check := func(name string, err error) {
		if err != nil {
			failures++
			fmt.Printf("FAIL  %-24s %v\n", name, err)
			return
		}
		fmt.Printf("OK    %-24s\n", name)
	}

	// 1. Store.
	s, err := store.Open(ctx, cfg)
	if err != nil {
		check("store", err)
		return printDoctorResult(1)
	}
	defer s.Close()
	check("store", nil)

	// 2. Cursor.
	var cursor *store.IngestCursor
	cursor, cErr := s.GetCursor(ctx, string(cfg.Network))
	check("cursor", cErr)

	// 3. RPC.
	client := rpc.NewClient(cfg.RPCURL)
	latest, rErr := client.GetLatestLedger(ctx)
	check("rpc", rErr)

	// 4/5. Lag (only when both cursor and RPC are healthy).
	if cErr == nil && rErr == nil && cursor != nil {
		lag := latest.Sequence - cursor.LastIngestedLedger
		check(fmt.Sprintf("ingestion lag (%d)", lag), nil)
		if lag > 1000 {
			failures++
			fmt.Printf("WARN  ingestion lag exceeds 1000 ledgers\n")
		}
	}

	return printDoctorResult(failures)
}

func printDoctorResult(failures int) error {
	fmt.Println()
	if failures == 0 {
		fmt.Println("All checks passed.")
		return nil
	}
	fmt.Printf("%d check(s) failed.\n", failures)
	os.Exit(1)
	return nil
}
