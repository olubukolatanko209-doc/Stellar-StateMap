package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/store"
)

func summaryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "summary <CONTRACT_ID>",
		Short: "Show aggregate entry statistics for a contract",
		Long: `Summary prints counts per durability and state, the soonest expiry,
and the code entry status for the given contract, using the local store.

Examples:
  statemap summary CABC...XYZ`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSummary(args[0])
		},
	}
}

func runSummary(contractID string) error {
	ctx := context.Background()

	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("summary: open store: %w", err)
	}
	defer s.Close()

	sum, err := s.GetContractSummary(ctx, contractID)
	if err != nil {
		return fmt.Errorf("summary: get: %w", err)
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "METRIC\tVALUE")
	fmt.Fprintln(tw, "------\t-----")
	fmt.Fprintf(tw, "contract_id\t%s\n", sum.ContractID)
	fmt.Fprintf(tw, "total_live\t%d\n", sum.TotalLive)
	fmt.Fprintf(tw, "total_archived\t%d\n", sum.TotalArchived)
	fmt.Fprintf(tw, "total_deleted\t%d\n", sum.TotalDeleted)
	fmt.Fprintf(tw, "persistent_live\t%d\n", sum.PersistentLive)
	fmt.Fprintf(tw, "temporary_live\t%d\n", sum.TemporaryLive)
	fmt.Fprintf(tw, "instance_live\t%d\n", sum.InstanceLive)
	soonest := "—"
	if sum.SoonestExpiryLedger != nil {
		soonest = fmt.Sprintf("%d", *sum.SoonestExpiryLedger)
	}
	fmt.Fprintf(tw, "soonest_expiry_ledger\t%s\n", soonest)
	if sum.CodeEntryState != nil {
		fmt.Fprintf(tw, "code_entry_state\t%s\n", *sum.CodeEntryState)
	}
	_ = tw.Flush()
	return nil
}
