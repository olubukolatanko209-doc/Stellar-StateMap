package api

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

// TestServerRoutes verifies that all registered routes return a valid HTTP
// status (not 404) using the mock store.
func TestServerRoutes(t *testing.T) {
	s := store.NewMockStore()

	cfg := DefaultConfig()
	cfg.Addr = "127.0.0.1:0"

	srv := New(cfg, s, nil, zerolog.Nop())
	ts := httptest.NewServer(srv.srv.Handler)
	defer ts.Close()

	routes := []struct {
		path   string
		status int
	}{
		{"/v1/health", http.StatusOK},
		{"/v1/contracts/CABC/entries", http.StatusOK},
		{"/v1/contracts/CABC/summary", http.StatusOK},
		{"/v1/contracts/CABC/export?format=keys-json", http.StatusOK},
		{"/v1/contracts/CABC/wasm", http.StatusOK},
		{"/v1/entries/deadbeef", http.StatusNotFound},   // valid hex, unknown hash
		{"/v1/contracts", http.StatusInternalServerError}, // mock store cannot enumerate
	}

	for _, tc := range routes {
		resp, err := http.Get(ts.URL + tc.path)
		require.NoError(t, err, tc.path)
		assert.Equal(t, tc.status, resp.StatusCode, tc.path)
	}
}

// TestHealthResponseShape verifies the health endpoint JSON structure.
func TestHealthResponseShape(t *testing.T) {
	s := store.NewMockStore()
	_ = s.SetCursor(context.Background(), "testnet", 42)

	cfg := DefaultConfig()
	cfg.Addr = "127.0.0.1:0"
	srv := New(cfg, s, nil, zerolog.Nop())
	ts := httptest.NewServer(srv.srv.Handler)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/v1/health")
	require.NoError(t, err)
	defer resp.Body.Close()

	var body map[string]interface{}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "ok", body["status"])
	assert.Equal(t, float64(42), body["latest_ingested_ledger"])
	assert.NotEmpty(t, body["updated_at"])
}

// TestServerTimeouts verifies default timeout configuration.
func TestServerTimeouts(t *testing.T) {
	cfg := DefaultConfig()
	assert.Equal(t, 15*time.Second, cfg.ReadTimeout)
	assert.Equal(t, 30*time.Second, cfg.WriteTimeout)
	assert.Equal(t, 120*time.Second, cfg.IdleTimeout)
}
