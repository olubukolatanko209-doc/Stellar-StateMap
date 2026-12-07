package main

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

// durationPattern matches strings like "14d", "7d", "2h", "30m".
var durationPattern = regexp.MustCompile(`^(\d+)(d|h|m|s)$`)

func expiringCmd() *cobra.Command {
	var within string

	cmd := &cobra.Command{
		Use:   "expiring <CONTRACT_ID>",
		Short: "Show entries expiring within a given window",
		Long: `Expiring queries the local store for entries whose liveUntilLedger falls
within the specified window, relative to the current network ledger.

The --within flag accepts ledger counts (e.g. "17280") or duration strings
using the approximate ledger close time of 5 seconds:
  14d  → 14 days → 241,920 ledgers
  7d   → 7 days  → 120,960 ledgers
  2h   → 2 hours → 1,440 ledgers

The output includes a note that ledger counts from duration strings are
approximate estimates. The authoritative source is live RPC data.

Examples:
  statemap expiring CABC...XYZ --within 14d
  statemap expiring CABC...XYZ --within 17280
  statemap expiring CABC...XYZ --within 7d --network mainnet`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			contractID := args[0]
			return runExpiring(contractID, within)
		},
	}

	cmd.Flags().StringVar(&within, "within", "14d",
		`window as ledger count or duration string (e.g. "14d", "7d", "17280")`)
	return cmd
}

func runExpiring(contractID, withinStr string) error {
	ctx := context.Background()

	s, err := store.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("expiring: open store: %w", err)
	}
	defer s.Close()

	client := rpc.NewClient(cfg.RPCURL)
	latest, err := client.GetLatestLedger(ctx)
	if err != nil {
		return fmt.Errorf("expiring: get latest ledger: %w", err)
	}

	withinLedgers, approximate, err := parseWithin(withinStr, cfg.LedgerCloseSeconds)
	if err != nil {
		return fmt.Errorf("expiring: parse --within: %w", err)
	}

	cutoff := latest.Sequence + withinLedgers

	liveState := xdr.EntryStateLive
	entries, err := s.ListEntries(ctx, store.EntryFilter{
		ContractID:           contractID,
		State:                &liveState,
		ExpiringWithinLedgers: &cutoff,
		SortByLiveUntilAsc:   true,
		Limit:                cfg.APIPageSizeMax,
	})
	if err != nil {
		return fmt.Errorf("expiring: list entries: %w", err)
	}

	if approximate {
		fmt.Fprintf(os.Stderr,
			"Note: %q converted to %d ledgers using ~%ds/ledger (estimate).\n",
			withinStr, withinLedgers, cfg.LedgerCloseSeconds)
	}

	printExpiringTable(entries, latest.Sequence)
	return nil
}

// parseWithin converts a "within" flag value to a ledger count.
// If the value is a plain integer it is used directly.
// If it matches the duration pattern it is converted using ledgerCloseSeconds.
func parseWithin(s string, ledgerCloseSeconds int) (ledgers int64, approximate bool, err error) {
	// Try plain integer first.
	if n, perr := strconv.ParseInt(s, 10, 64); perr == nil {
		return n, false, nil
	}

	m := durationPattern.FindStringSubmatch(s)
	if m == nil {
		return 0, false, fmt.Errorf("cannot parse %q: use a ledger count or a duration like 14d, 7d, 2h", s)
	}

	n, _ := strconv.ParseInt(m[1], 10, 64)
	unit := m[2]

	var dur time.Duration
	switch unit {
	case "d":
		dur = time.Duration(n) * 24 * time.Hour
	case "h":
		dur = time.Duration(n) * time.Hour
	case "m":
		dur = time.Duration(n) * time.Minute
	case "s":
		dur = time.Duration(n) * time.Second
	}

	if ledgerCloseSeconds <= 0 {
		ledgerCloseSeconds = 5
	}
	ledgers = int64(dur.Seconds()) / int64(ledgerCloseSeconds)
	return ledgers, true, nil
}

func printExpiringTable(entries []*store.Entry, currentLedger int64) {
	if len(entries) == 0 {
		fmt.Println("No entries expiring in this window.")
		return
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "HASH\tDURABILITY\tLIVE_UNTIL\tLEDGERS_LEFT\tEST_DAYS")
	fmt.Fprintln(tw, "----\t----------\t----------\t------------\t--------")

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
		estDays := "-"
		if e.LiveUntilLedger != nil {
			left := *e.LiveUntilLedger - currentLedger
			liveUntil = fmt.Sprintf("%d", *e.LiveUntilLedger)
			ledgersLeft = fmt.Sprintf("%d", left)
			days := float64(left) * 5 / 86400
			estDays = fmt.Sprintf("%.1f", days)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
			hash, durability, liveUntil, ledgersLeft, estDays)
	}
	_ = tw.Flush()
	fmt.Printf("\nTotal: %d expiring entries  (current ledger: %d)\n",
		len(entries), currentLedger)
}
