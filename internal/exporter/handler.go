package exporter

import (
	"fmt"
	"strings"
	"text/tabwriter"
	"io"
)

// PrintSummaryTable writes a human-readable summary of exportable entries to w.
func PrintSummaryTable(w io.Writer, formats []Format, counts map[Format]int) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "FORMAT\tKEY_COUNT")
	fmt.Fprintln(tw, "------\t---------")
	for _, f := range formats {
		if count, ok := counts[f]; ok {
			fmt.Fprintf(tw, "%s\t%d\n", f, count)
		}
	}
	_ = tw.Flush()
}

// SortFormatsByOrder returns the formats sorted in a stable order.
func SortFormatsByOrder(in []Format) []Format {
	out := make([]Format, len(in))
	copy(out, in)
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if formatOrder(out[j]) < formatOrder(out[i]) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// formatOrder returns a stable sort index for a format.
func formatOrder(f Format) int {
	switch f {
	case FormatJSON:
		return 0
	case FormatXDR:
		return 1
	case FormatSorokeep:
		return 2
	case FormatSentinel:
		return 3
	case FormatSoroProbe:
		return 4
	case FormatCSV:
		return 5
	default:
		return 99
	}
}

// SanitizeKey removes whitespace and line breaks from a base64 key string
// to ensure one-key-per-line exports are valid.
func SanitizeKey(key string) string {
	key = strings.TrimSpace(key)
	key = strings.ReplaceAll(key, "\n", "")
	key = strings.ReplaceAll(key, "\r", "")
	return key
}

// CountByDurability returns a count of entries per durability for a summary.
func CountByDurability(durabilities []string) map[string]int {
	counts := make(map[string]int)
	for _, d := range durabilities {
		d = strings.TrimSpace(d)
		if d == "" {
			d = "unknown"
		}
		counts[d]++
	}
	return counts
}
