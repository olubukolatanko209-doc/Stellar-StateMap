package watchdog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/statemap/statemap/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureNotifier records alerts for inspection in tests.
type captureNotifier struct {
	alerts []*Alert
}

func (c *captureNotifier) NotifyExpiring(_ context.Context, alert *Alert) error {
	c.alerts = append(c.alerts, alert)
	return nil
}

func TestWatchdog_CheckOnce_noEntries(t *testing.T) {
	s := store.NewMockStore()
	capture := &captureNotifier{}

	w := New(Config{WithinLedgers: 100}, s, nil, zerolog.Nop(), capture)
	require.NoError(t, w.checkOnce(context.Background()))

	assert.Empty(t, capture.alerts)
}

func TestWatchdog_CheckOnce_alerts(t *testing.T) {
	s := store.NewMockStore()
	// Store without entries: no alert. Add entries via the store.
	liveUntil := int64(50)
	entries := []*store.Entry{
		{LedgerKeyHash: []byte("h1"), EntryType: "contract_data", KeyXDR: []byte("k1"), State: "live", LiveUntilLedger: &liveUntil, UpdatedAt: time.Now()},
	}
	require.NoError(t, s.UpsertEntries(context.Background(), entries))

	// Seed the cursor so currentLedger resolves.
	require.NoError(t, s.SetCursor(context.Background(), "", 10))

	capture := &captureNotifier{}
	w := New(Config{WithinLedgers: 100}, s, nil, zerolog.Nop(), capture)
	require.NoError(t, w.checkOnce(context.Background()))

	require.Len(t, capture.alerts, 1)
	assert.Equal(t, 1, capture.alerts[0].Count)
	assert.Equal(t, int64(10), capture.alerts[0].CurrentLedger)
}

func TestWebhookNotifier_success(t *testing.T) {
	var received map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&received))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	n := NewWebhookNotifier(srv.URL)
	err := n.NotifyExpiring(context.Background(), &Alert{
		Count:         5,
		WithinLedgers: 1000,
		CurrentLedger: 2000,
		TriggeredAt:   time.Now(),
	})
	require.NoError(t, err)

	assert.Equal(t, "entries_expiring", received["event"])
	assert.Equal(t, float64(5), received["count"])
}

func TestWebhookNotifier_serverError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	n := NewWebhookNotifier(srv.URL)
	err := n.NotifyExpiring(context.Background(), &Alert{Count: 1})
	assert.ErrorContains(t, err, "500")
}

func TestLogNotifier_noError(t *testing.T) {
	n := NewLogNotifier(zerolog.Nop())
	err := n.NotifyExpiring(context.Background(), &Alert{Count: 3})
	assert.NoError(t, err)
}
