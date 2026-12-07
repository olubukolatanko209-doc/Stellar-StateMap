package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/statemap/statemap/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthHandler_withCursor(t *testing.T) {
	ms := newMockStore()
	require.NoError(t, ms.SetCursor(context.Background(), "testnet", 1_234_567))

	h := New(ms, nil, 100, zerolog.Nop())
	req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	rr := httptest.NewRecorder()

	h.Health(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	var resp HealthResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.Equal(t, "ok", resp.Status)
	assert.Equal(t, int64(1_234_567), resp.LatestIngestedLedger)
	// No RPC client: network fields stay zero.
	assert.Equal(t, int64(0), resp.NetworkLatestLedger)
	assert.NotZero(t, resp.UpdatedAt)
}

func TestHealthHandler_withoutCursor(t *testing.T) {
	h := newHandler()

	req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	rr := httptest.NewRecorder()

	h.Health(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	var resp HealthResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.Equal(t, int64(0), resp.LatestIngestedLedger)
	assert.Equal(t, "ok", resp.Status)
}
