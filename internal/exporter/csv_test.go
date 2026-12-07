package exporter

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportCSV(t *testing.T) {
	entries := sampleEntries()

	var buf bytes.Buffer
	err := Export(&buf, entries, FormatCSV)
	require.NoError(t, err)

	// Parse the CSV back and verify.
	reader := csv.NewReader(&buf)
	rows, err := reader.ReadAll()
	require.NoError(t, err)

	require.Len(t, rows, 3) // header + 2 entries
	assert.Equal(t, []string{"key_xdr", "durability", "live_until_ledger", "state"}, rows[0])
	assert.Equal(t, "persistent", rows[1][1])
	assert.Equal(t, "2000000", rows[1][2])
	assert.Equal(t, "live", rows[1][3])
}

func TestExportCSV_empty(t *testing.T) {
	var buf bytes.Buffer
	err := Export(&buf, nil, FormatCSV)
	require.NoError(t, err)

	reader := csv.NewReader(&buf)
	rows, err := reader.ReadAll()
	require.NoError(t, err)
	assert.Len(t, rows, 1) // header only
}

func TestExportCSV_nilTTL(t *testing.T) {
	entries := []*store.Entry{
		{KeyXDR: []byte("k"), State: xdr.EntryStateLive, LastModifiedLedger: 1},
	}
	var buf bytes.Buffer
	err := Export(&buf, entries, FormatCSV)
	require.NoError(t, err)

	reader := csv.NewReader(&buf)
	rows, err := reader.ReadAll()
	require.NoError(t, err)
	assert.Equal(t, "", rows[1][2]) // empty live_until
}

func TestParseFormat_includesCSV(t *testing.T) {
	f, err := ParseFormat("csv")
	require.NoError(t, err)
	assert.Equal(t, FormatCSV, f)
}

func TestSortFormats_includesCSV(t *testing.T) {
	out := SortFormatsByOrder(KnownFormats)
	assert.Equal(t, FormatCSV, out[len(out)-1])
}

// TestAllFormatsProduceOutput verifies every known format can export.
func TestAllFormatsProduceOutput(t *testing.T) {
	entries := sampleEntries()
	for _, f := range KnownFormats {
		var buf bytes.Buffer
		err := Export(&buf, entries, f)
		require.NoError(t, err, "format %s", f)
		assert.NotEmpty(t, buf.String(), "format %s", f)
	}
}

// TestExportJSONIsValidJSON guards against malformed JSON output.
func TestExportJSONIsValidJSON(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, Export(&buf, sampleEntries(), FormatJSON))

	var out interface{}
	err := json.NewDecoder(strings.NewReader(buf.String())).Decode(&out)
	require.NoError(t, err)

	_ = io.Discard
}
