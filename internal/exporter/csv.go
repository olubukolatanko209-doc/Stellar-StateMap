package exporter

import (
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"github.com/statemap/statemap/internal/store"
)

// encodeB64 base64-encodes raw bytes.
func encodeB64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// WriteCSV writes entries as a CSV with columns key_xdr, durability,
// live_until_ledger, state — a spreadsheet-friendly generic export.
// It is selectable in the API via format=csv.
func WriteCSV(w io.Writer, entries []*store.Entry) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"key_xdr", "durability", "live_until_ledger", "state"}); err != nil {
		return fmt.Errorf("exporter: csv header: %w", err)
	}
	for _, e := range entries {
		dur := ""
		if e.Durability != nil {
			dur = string(*e.Durability)
		}
		liveUntil := ""
		if e.LiveUntilLedger != nil {
			liveUntil = strconv.FormatInt(*e.LiveUntilLedger, 10)
		}
		if err := cw.Write([]string{
			encodeB64(e.KeyXDR), dur, liveUntil, string(e.State),
		}); err != nil {
			return fmt.Errorf("exporter: csv row: %w", err)
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("exporter: csv flush: %w", err)
	}
	return nil
}
