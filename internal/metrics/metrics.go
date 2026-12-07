// Package metrics defines the Prometheus metric names exported by StateMap
// (planned for M6). The registry itself is minimal so the API and ingester
// can expose the same metric set without a hard Prometheus dependency
// during the pre-alpha phase.
package metrics

// Metric names and help strings. These are the contract for dashboards.
const (
	// IngesterLedgersProcessed counts ledgers ingested since process start.
	IngesterLedgersProcessed = "statemap_ingester_ledgers_processed_total"

	// IngesterEntriesWritten counts entry rows written.
	IngesterEntriesWritten = "statemap_ingester_entries_written_total"

	// IngesterEventsAppended counts lifecycle events appended.
	IngesterEventsAppended = "statemap_ingester_events_appended_total"

	// IngesterErrors counts processing errors.
	IngesterErrors = "statemap_ingester_errors_total"

	// IngestionLagLedgers is the current lag behind the network tip.
	IngestionLagLedgers = "statemap_ingestion_lag_ledgers"

	// ReconcilerDriftEntries is the number of drifted entries in the last run.
	ReconcilerDriftEntries = "statemap_reconciler_drift_entries"

	// ReconcilerRuns counts reconciliation runs.
	ReconcilerRuns = "statemap_reconciler_runs_total"

	// StoreEntriesLive is the number of live entries in the store.
	StoreEntriesLive = "statemap_store_entries_live"

	// StoreEntriesArchived is the number of archived entries.
	StoreEntriesArchived = "statemap_store_entries_archived"

	// APIRequestsTotal counts HTTP requests by route and status.
	APIRequestsTotal = "statemap_api_requests_total"
)

// Snapshot carries the current values of all metrics for the /metrics
// endpoint (plain-text exposition until a Prometheus client is wired in M6).
type Snapshot struct {
	LedgersProcessed   int64
	EntriesWritten     int64
	EventsAppended     int64
	Errors             int64
	IngestionLagLedgers int64
	ReconcilerDriftEntries int64
	StoreEntriesLive   int64
	StoreEntriesArchived int64
}

// RenderPrometheus renders the snapshot in Prometheus text exposition format.
func RenderPrometheus(s Snapshot) string {
	out := ""
	out += promCounter(IngesterLedgersProcessed, s.LedgersProcessed)
	out += promCounter(IngesterEntriesWritten, s.EntriesWritten)
	out += promCounter(IngesterEventsAppended, s.EventsAppended)
	out += promCounter(IngesterErrors, s.Errors)
	out += promGauge(IngestionLagLedgers, s.IngestionLagLedgers)
	out += promGauge(ReconcilerDriftEntries, s.ReconcilerDriftEntries)
	out += promGauge(StoreEntriesLive, s.StoreEntriesLive)
	out += promGauge(StoreEntriesArchived, s.StoreEntriesArchived)
	return out
}

func promCounter(name string, v int64) string {
	return name + " " + itoa(v) + "\n"
}

func promGauge(name string, v int64) string {
	return name + " " + itoa(v) + "\n"
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var digits []byte
	for v > 0 {
		digits = append([]byte{byte('0' + v%10)}, digits...)
		v /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}
