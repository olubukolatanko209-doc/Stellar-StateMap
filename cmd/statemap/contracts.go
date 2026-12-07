package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/store"
)

func contractsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "contracts",
		Short: "List all indexed contracts with entry counts",
		Long: `Contracts lists every contract present in the local store, with live
entry counts, archived counts, soonest expiry, and activity range. This is
the multi-contract view over the inventory.

Requires the SQLite or Postgres backend (the generic store interface cannot
enumerate contracts).

Examples:
  statemap contracts
  statemap contracts --db ./statemap.db`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runContracts()
		},
	}
}

func runContracts() error {
	ctx := context.Background()

	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("contracts: open store: %w", err)
	}
	defer s.Close()

	contracts, err := store.ListContracts(ctx, s)
	if err != nil {
		return fmt.Errorf("contracts: list: %w", err)
	}

	if len(contracts) == 0 {
		fmt.Println("No contracts indexed yet. Run 'statemap inventory <CONTRACT_ID>' first.")
		return nil
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CONTRACT\tLIVE\tARCHIVED\tSOONEST_EXPIRY\tFIRST_SEEN\tLAST_ACTIVITY")
	fmt.Fprintln(tw, "--------\t----\t--------\t---------------\t-----------\t-------------")

	for _, c := range contracts {
		soonest := "-"
		if c.SoonestExpiryLedger != nil {
			soonest = fmt.Sprintf("%d", *c.SoonestExpiryLedger)
		}
		firstSeen := "-"
		if c.FirstSeenLedger != nil {
			firstSeen = fmt.Sprintf("%d", *c.FirstSeenLedger)
		}
		lastActivity := "-"
		if c.LastActivityLedger != nil {
			lastActivity = fmt.Sprintf("%d", *c.LastActivityLedger)
		}
		fmt.Fprintf(tw, "%s\t%d\t%d\t%s\t%s\t%s\n",
			c.ContractID, c.EntryCount, c.ArchivedCount, soonest, firstSeen, lastActivity)
	}
	_ = tw.Flush()
	fmt.Printf("\nTotal: %d contracts\n", len(contracts))
	return nil
}
