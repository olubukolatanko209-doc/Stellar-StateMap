// Package exporter produces key-file outputs in formats consumed by the
// ecosystem TTL tools: Sorokeep, soroban-state-sentinel, SoroProbe, and
// generic JSON / XDR formats.
package exporter

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

// Format identifies the export format.
type Format string

const (
	// FormatJSON produces a JSON array of objects with key_xdr, durability,
	// and live_until_ledger fields.
	FormatJSON Format = "keys-json"

	// FormatXDR produces newline-separated base64-encoded LedgerKey XDR,
	// one key per line.
	FormatXDR Format = "keys-xdr"

	// FormatSorokeep produces JSON in the format expected by Sorokeep's
	// --storage-keys flag. Format to be confirmed with maintainers.
	FormatSorokeep Format = "sorokeep"

	// FormatSentinel produces a text file compatible with soroban-state-sentinel's
	// --keys flag: one base64 LedgerKey XDR per line.
	FormatSentinel Format = "sentinel"

	// FormatSoroProbe produces a JSON file compatible with SoroProbe's
	// --key-file flag.
	FormatSoroProbe Format = "soroprobe"

	// FormatCSV produces a spreadsheet-friendly CSV with columns
	// key_xdr, durability, live_until_ledger, state.
	FormatCSV Format = "csv"
)

// KnownFormats lists all supported export formats.
var KnownFormats = []Format{
	FormatJSON, FormatXDR, FormatSorokeep, FormatSentinel, FormatSoroProbe, FormatCSV,
}

// JSONKeyEntry is one entry in the keys-json export.
type JSONKeyEntry struct {
	KeyXDR          string  `json:"key_xdr"`            // base64-encoded XDR LedgerKey
	Durability      string  `json:"durability"`
	LiveUntilLedger *int64  `json:"live_until_ledger"`
	ContractID      *string `json:"contract_id,omitempty"`
	State           string  `json:"state"`
}

// SorokeepEntry is one entry in the Sorokeep export format.
// Field names follow Sorokeep's --storage-keys expected structure
// (to be confirmed with maintainers; this is our best-guess alignment).
type SorokeepEntry struct {
	Key        string `json:"key"`
	Durability string `json:"durability"`
}

// SoroProbeEntry is one entry in the SoroProbe key file format.
type SoroProbeEntry struct {
	Key string `json:"key"`
	TTL *int64 `json:"liveUntilLedger,omitempty"`
}

// Export writes entries to w in the requested format.
func Export(w io.Writer, entries []*store.Entry, format Format) error {
	switch format {
	case FormatJSON:
		return exportJSON(w, entries)
	case FormatXDR:
		return exportXDR(w, entries)
	case FormatSorokeep:
		return exportSorokeep(w, entries)
	case FormatSentinel:
		return exportSentinel(w, entries)
	case FormatSoroProbe:
		return exportSoroProbe(w, entries)
	case FormatCSV:
		return WriteCSV(w, entries)
	default:
		return fmt.Errorf("exporter: unknown format %q; valid formats: %s",
			format, strings.Join(formatsAsStrings(), ", "))
	}
}

func exportJSON(w io.Writer, entries []*store.Entry) error {
	out := make([]JSONKeyEntry, 0, len(entries))
	for _, e := range entries {
		dur := ""
		if e.Durability != nil {
			dur = string(*e.Durability)
		}
		out = append(out, JSONKeyEntry{
			KeyXDR:          base64.StdEncoding.EncodeToString(e.KeyXDR),
			Durability:      dur,
			LiveUntilLedger: e.LiveUntilLedger,
			ContractID:      e.ContractID,
			State:           string(e.State),
		})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func exportXDR(w io.Writer, entries []*store.Entry) error {
	for _, e := range entries {
		line := base64.StdEncoding.EncodeToString(e.KeyXDR) + "\n"
		if _, err := io.WriteString(w, line); err != nil {
			return fmt.Errorf("exporter: write xdr line: %w", err)
		}
	}
	return nil
}

func exportSorokeep(w io.Writer, entries []*store.Entry) error {
	out := make([]SorokeepEntry, 0, len(entries))
	for _, e := range entries {
		dur := ""
		if e.Durability != nil {
			dur = string(*e.Durability)
		}
		out = append(out, SorokeepEntry{
			Key:        base64.StdEncoding.EncodeToString(e.KeyXDR),
			Durability: dur,
		})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func exportSentinel(w io.Writer, entries []*store.Entry) error {
	// soroban-state-sentinel --keys expects one base64 LedgerKey XDR per line.
	return exportXDR(w, entries)
}

func exportSoroProbe(w io.Writer, entries []*store.Entry) error {
	out := make([]SoroProbeEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, SoroProbeEntry{
			Key: base64.StdEncoding.EncodeToString(e.KeyXDR),
			TTL: e.LiveUntilLedger,
		})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func formatsAsStrings() []string {
	out := make([]string, len(KnownFormats))
	for i, f := range KnownFormats {
		out[i] = string(f)
	}
	return out
}

// ParseFormat parses a format string, returning an error if unrecognised.
func ParseFormat(s string) (Format, error) {
	f := Format(s)
	for _, known := range KnownFormats {
		if f == known {
			return f, nil
		}
	}
	return "", fmt.Errorf("exporter: unknown format %q", s)
}

// FilterLiveEntries returns only entries with state == live.
func FilterLiveEntries(entries []*store.Entry) []*store.Entry {
	var out []*store.Entry
	for _, e := range entries {
		if e.State == xdr.EntryStateLive {
			out = append(out, e)
		}
	}
	return out
}
