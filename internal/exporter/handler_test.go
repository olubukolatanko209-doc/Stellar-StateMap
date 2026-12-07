package exporter

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSortFormatsByOrder(t *testing.T) {
	in := []Format{FormatSentinel, FormatJSON, FormatSoroProbe, FormatXDR, FormatSorokeep}
	out := SortFormatsByOrder(in)
	assert.Equal(t, FormatJSON, out[0])
	assert.Equal(t, FormatXDR, out[1])
	assert.Equal(t, FormatSorokeep, out[2])
	assert.Equal(t, FormatSentinel, out[3])
	assert.Equal(t, FormatSoroProbe, out[4])
}

func TestSanitizeKey(t *testing.T) {
	assert.Equal(t, "AAAA", SanitizeKey("  AAAA\n"))
	assert.Equal(t, "BBBB", SanitizeKey("BBBB\r\n"))
	assert.Equal(t, "CCCC", SanitizeKey("CCCC"))
}

func TestCountByDurability(t *testing.T) {
	counts := CountByDurability([]string{
		"persistent", "persistent", "temporary", "", "persistent",
	})
	assert.Equal(t, 3, counts["persistent"])
	assert.Equal(t, 1, counts["temporary"])
	assert.Equal(t, 1, counts["unknown"])
}

func TestPrintSummaryTable(t *testing.T) {
	var buf bytes.Buffer
	PrintSummaryTable(&buf, []Format{FormatJSON, FormatSentinel}, map[Format]int{
		FormatJSON:     42,
		FormatSentinel: 42,
	})
	out := buf.String()
	require.Contains(t, out, "keys-json")
	require.Contains(t, out, "sentinel")
	require.Contains(t, out, "42")
}
