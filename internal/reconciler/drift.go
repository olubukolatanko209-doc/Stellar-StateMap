package reconciler

import (
	"fmt"
	"io"
	"sort"
	"text/tabwriter"
)

// FormatDriftReport writes a human-readable report of drift records to w.
// Used by `statemap verify` and the ingester's logs.
func FormatDriftReport(w io.Writer, drifts []*DriftRecord) error {
	if len(drifts) == 0 {
		_, err := fmt.Fprintln(w, "OK — no drift detected between store and network.")
		return err
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, err := fmt.Fprintf(tw, "DRIFT REPORT: %d discrepancies\n\n", len(drifts))
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(tw, "KEY_HASH\tCONTRACT\tSTORED\tNETWORK")
	_, _ = fmt.Fprintln(tw, "--------\t--------\t-------\t-------")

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
			hash = hash[:12] + "…"
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", hash, contract, stored, network)
	}

	if err := tw.Flush(); err != nil {
		return fmt.Errorf("reconciler: flush drift report: %w", err)
	}
	return nil
}

// SortDriftsByContract sorts drift records by contract ID for stable output.
func SortDriftsByContract(drifts []*DriftRecord) {
	sort.SliceStable(drifts, func(i, j int) bool {
		a, b := "(nil)", "(nil)"
		if drifts[i].ContractID != nil {
			a = *drifts[i].ContractID
		}
		if drifts[j].ContractID != nil {
			b = *drifts[j].ContractID
		}
		return a < b
	})
}

// ClassifyDrift returns a human-readable explanation of a drift record.
// Possible outcomes:
//   - "entry missing on network" (evicted or deleted)
//   - "store stale" (network TTL > stored TTL — ingestion lag)
//   - "store ahead" (stored TTL > network TTL — possible ingestion bug)
//   - "unknown" (both nil or equal)
func ClassifyDrift(d *DriftRecord) string {
	switch {
	case d.NetworkLiveUntil == nil && d.StoredLiveUntil != nil:
		return "entry missing on network (evicted or deleted)"
	case d.NetworkLiveUntil != nil && d.StoredLiveUntil == nil:
		return "store stale (missing TTL record)"
	case d.NetworkLiveUntil != nil && d.StoredLiveUntil != nil && *d.NetworkLiveUntil > *d.StoredLiveUntil:
		return "store stale (ingestion lag)"
	case d.NetworkLiveUntil != nil && d.StoredLiveUntil != nil && *d.StoredLiveUntil > *d.NetworkLiveUntil:
		return "store ahead (possible ingestion bug)"
	default:
		return "unknown"
	}
}
