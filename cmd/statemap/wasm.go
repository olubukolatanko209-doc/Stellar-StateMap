package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/store"
)

func wasmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "wasm <CONTRACT_ID>",
		Short: "Show the WASM code entries referenced by a contract",
		Long: `Wasm lists the WASM code hashes referenced by the given contract,
with the ledger at which each reference was first observed. Code entries also
carry TTLs and must be extended alongside data entries.

Examples:
  statemap wasm CABC...XYZ`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runWasm(args[0])
		},
	}
}

func runWasm(contractID string) error {
	ctx := context.Background()

	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("wasm: open store: %w", err)
	}
	defer s.Close()

	refs, err := s.GetWasmRefs(ctx, contractID)
	if err != nil {
		return fmt.Errorf("wasm: get refs: %w", err)
	}

	if len(refs) == 0 {
		fmt.Printf("No WASM references recorded for %s. Run the ingester first.\n", contractID)
		return nil
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "WASM_HASH\tFIRST_SEEN")
	fmt.Fprintln(tw, "--------\t----------")
	for _, ref := range refs {
		hash := base64.StdEncoding.EncodeToString(ref.WasmHash)
		if len(hash) > 16 {
			hash = hash[:16] + "…"
		}
		fmt.Fprintf(tw, "%s\t%d\n", hash, ref.FirstSeenLedger)
	}
	_ = tw.Flush()
	fmt.Printf("\nTotal: %d code entries\n", len(refs))
	return nil
}
