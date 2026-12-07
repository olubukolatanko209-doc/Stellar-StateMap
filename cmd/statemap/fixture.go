package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/rpc"
)

func fixtureCmd() *cobra.Command {
	var ledgerSeq int64
	var out string

	cmd := &cobra.Command{
		Use:   "fixture record",
		Short: "Record a real ledger XDR blob as a test fixture",
		Long: `Fixture record fetches the LedgerCloseMeta XDR for a specific ledger
sequence from the configured RPC endpoint and writes it as a base64-encoded
file suitable for use in tests.

The fixture is written to --out (default: fixtures/<network>_<seq>.b64).
Add an entry in fixtures/README.md describing what makes the ledger interesting.

Examples:
  statemap fixture record --ledger 12345678
  statemap fixture record --ledger 12345678 --out fixtures/testnet_eviction.b64`,
	}

	record := &cobra.Command{
		Use:   "record",
		Short: "Record a ledger XDR fixture",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runFixtureRecord(ledgerSeq, out)
		},
	}
	record.Flags().Int64Var(&ledgerSeq, "ledger", 0, "ledger sequence to record (required)")
	record.Flags().StringVar(&out, "out", "", "output file path (default: fixtures/<network>_<seq>.b64)")
	_ = record.MarkFlagRequired("ledger")

	cmd.AddCommand(record)
	return cmd
}

func runFixtureRecord(seq int64, outPath string) error {
	ctx := context.Background()
	client := rpc.NewClient(cfg.RPCURL)

	result, err := client.GetLedgers(ctx, rpc.GetLedgersParams{
		StartLedger: seq,
		Limit:       1,
	})
	if err != nil {
		return fmt.Errorf("fixture: get ledger %d: %w", seq, err)
	}
	if len(result.Ledgers) == 0 {
		return fmt.Errorf("fixture: ledger %d not found in RPC history", seq)
	}

	xdrB64 := result.Ledgers[0].LedgerMetaXDR

	// Validate it decodes.
	raw, err := base64.StdEncoding.DecodeString(xdrB64)
	if err != nil {
		return fmt.Errorf("fixture: decode XDR: %w", err)
	}

	if outPath == "" {
		outPath = fmt.Sprintf("fixtures/%s_%d.b64", cfg.Network, seq)
	}

	if err := os.MkdirAll("fixtures", 0o755); err != nil {
		return fmt.Errorf("fixture: create fixtures dir: %w", err)
	}

	if err := os.WriteFile(outPath, []byte(xdrB64), 0o644); err != nil {
		return fmt.Errorf("fixture: write file: %w", err)
	}

	fmt.Printf("Recorded ledger %d → %s (%d bytes raw XDR)\n", seq, outPath, len(raw))
	return nil
}
