package api

import (
	"fmt"
	"net/http"

	"github.com/statemap/statemap/internal/metrics"
)

// metricsHandler serves the /metrics endpoint in Prometheus text format.
// It reads a snapshot provider supplied by the ingester through the store.
type metricsHandler struct {
	provider func() metrics.Snapshot
}

func (m metricsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if m.provider == nil {
		http.Error(w, "metrics unavailable", http.StatusServiceUnavailable)
		return
	}
	snap := m.provider()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprint(w, metrics.RenderPrometheus(snap))
}
