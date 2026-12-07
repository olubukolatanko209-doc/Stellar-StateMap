package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/exporter"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

func exportCmd() *cobra.Command {
	var format string
	var includeArchived bool

	cmd := &cobra.Command{
		Use:   "export <CONTRACT_ID>",
		Short: "Export storage keys in a format suitable for TTL tools",
		Long: `Export writes a list of storage keys for the given contract to stdout in
the requested format, so existing TTL monitors and extenders can consume it
without manual key management.

Supported formats:
  keys-json    JSON array of { key_xdr, durability, live_until_ledger }
  keys-xdr     Newline-separated base64 LedgerKey XDR (one per line)
  sorokeep     JSON for Sorokeep --storage-keys
  sentinel     Base64 XDR lines for soroban-state-sentinel --keys
  soroprobe    JSON for SoroProbe --key-file

Examples:
  statemap export CABC...XYZ --format sentinel > keys.txt
  statemap export CABC...XYZ --format keys-json
  statemap export CABC...XYZ --format soroprobe | jq .`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			contractID := args[0]
			return runExport(contractID, format, includeArchived)
		},
	}

	cmd.Flags().StringVarP(&format, "format", "F", string(exporter.FormatJSON),
		"output format: keys-json|keys-xdr|sorokeep|sentinel|soroprobe")
	cmd.Flags().BoolVar(&includeArchived, "include-archived", false,
		"include archived entries in the export (they cannot be used by TTL tools without restoration)")
	return cmd
}

func runExport(contractID, formatStr string, includeArchived bool) error {
	ctx := context.Background()

	format, err := exporter.ParseFormat(formatStr)
	if err != nil {
		return err
	}

	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("export: open store: %w", err)
	}
	defer s.Close()

	filter := store.EntryFilter{
		ContractID: contractID,
		Limit:      cfg.APIPageSizeMax,
	}
	if !includeArchived {
		live := xdr.EntryStateLive
		filter.State = &live
	}

	entries, err := s.ListEntries(ctx, filter)
	if err != nil {
		return fmt.Errorf("export: list entries: %w", err)
	}

	if err := exporter.Export(os.Stdout, entries, format); err != nil {
		return fmt.Errorf("export: write output: %w", err)
	}
	return nil
}
