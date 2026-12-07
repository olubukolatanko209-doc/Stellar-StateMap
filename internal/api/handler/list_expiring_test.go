package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/statemap/statemap/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListExpiringAcrossContracts(t *testing.T) {
	ms := newMockStore()
	contractID := "CABC123"
	liveUntil := int64(1_900_000)

	e := &store.Entry{
		LedgerKeyHash:   []byte("h1"),
		ContractID:      &contractID,
		EntryType:       "contract_data",
		KeyXDR:          []byte("k1"),
		LiveUntilLedger: &liveUntil,
		State:           "live",
	}
	_ = ms.UpsertEntry(context.Background(), e)

	h := New(ms, nil, 100, zerolog.Nop())

	rctx := chi.NewRouteContext()
	req := httptest.NewRequest(http.MethodGet, "/v1/expiring?within_ledgers=50000&contracts=CABC123", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rr := httptest.NewRecorder()

	h.ListExpiringAcrossContracts(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var body map[string]interface{}
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&body))
	assert.Contains(t, body, "count")
}

func TestListExpiringAcrossContracts_missingWithin(t *testing.T) {
	h := newHandler()
	req := httptest.NewRequest(http.MethodGet, "/v1/expiring", nil)
	rr := httptest.NewRecorder()

	h.ListExpiringAcrossContracts(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestListExpiringAcrossContracts_negativeWithin(t *testing.T) {
	h := newHandler()
	req := httptest.NewRequest(http.MethodGet, "/v1/expiring?within_ledgers=-5", nil)
	rr := httptest.NewRecorder()

	h.ListExpiringAcrossContracts(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}
