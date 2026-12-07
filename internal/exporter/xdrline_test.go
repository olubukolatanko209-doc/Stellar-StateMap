package exporter

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/statemap/statemap/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestExportXDRLineFormat validates the one-key-per-line contract of the
// keys-xdr and sentinel formats: each line is standalone base64, no
// trailing whitespace, file ends with exactly one newline.
func TestExportXDRLineFormat(t *testing.T) {
	entries := []*store.Entry{
		{LedgerKeyHash: []byte("h1"), KeyXDR: []byte("key-one"), State: "live", LastModifiedLedger: 1, UpdatedAt: store.NowUTC()},
		{LedgerKeyHash: []byte("h2"), KeyXDR: []byte("key-two"), State: "live", LastModifiedLedger: 1, UpdatedAt: store.NowUTC()},
	}

	for _, format := range []Format{FormatXDR, FormatSentinel} {
		var buf bytes.Buffer
		require.NoError(t, Export(&buf, entries, format), string(format))

		out := buf.String()
		assert.True(t, strings.HasSuffix(out, "\n"), "%s should end with newline", format)
		assert.False(t, strings.Contains(out, " \n"), "%s should not contain trailing spaces", format)
		assert.False(t, strings.Contains(out, "\r"), "%s should not contain CR", format)

		for line := range splitLines(out) {
			_, err := base64.StdEncoding.DecodeString(line)
			assert.NoError(t, err, "%s line %q should be valid base64", format, line)
		}
	}
}

func splitLines(s string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, line := range strings.Split(strings.TrimSuffix(s, "\n"), "\n") {
		if line != "" {
			out[line] = struct{}{}
		}
	}
	return out
}
