package metrics

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderPrometheus_allMetrics(t *testing.T) {
	s := Snapshot{
		LedgersProcessed:      100,
		EntriesWritten:        500,
		EventsAppended:        750,
		Errors:                2,
		IngestionLagLedgers:   3,
		ReconcilerDriftEntries: 0,
		StoreEntriesLive:      500,
		StoreEntriesArchived:  10,
	}

	out := RenderPrometheus(s)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	require.Len(t, lines, 8)

	// Each line is "<name> <value>".
	for _, line := range lines {
		parts := strings.Fields(line)
		require.Len(t, parts, 2)
	}
	assert.Contains(t, out, "statemap_ingester_ledgers_processed_total 100\n")
	assert.Contains(t, out, "statemap_ingestion_lag_ledgers 3\n")
}

func TestItoa(t *testing.T) {
	assert.Equal(t, "0", itoa(0))
	assert.Equal(t, "42", itoa(42))
	assert.Equal(t, "-7", itoa(-7))
	assert.Equal(t, "1000000", itoa(1000000))
}
