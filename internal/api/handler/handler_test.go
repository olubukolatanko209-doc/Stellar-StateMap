package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockStore is a minimal in-memory store for handler tests.
type mockStore struct {
	entries map[string][]*store.Entry
	events  map[string][]*store.EntryEvent
	cursor  *store.IngestCursor
}

func newMockStore() *mockStore {
	return &mockStore{
		entries: make(map[string][]*store.Entry),
		events:  make(map[string][]*store.EntryEvent),
	}
}

func (m *mockStore) UpsertEntry(_ context.Context, e *store.Entry) error {
	if e.ContractID != nil {
		m.entries[*e.ContractID] = append(m.entries[*e.ContractID], e)
	}
	return nil
}
func (m *mockStore) UpsertEntries(_ context.Context, entries []*store.Entry) error {
	for _, e := range entries {
		_ = m.UpsertEntry(context.Background(), e)
	}
	return nil
}
func (m *mockStore) GetEntry(_ context.Context, hash []byte) (*store.Entry, error) {
	for _, es := range m.entries {
		for _, e := range es {
			if string(xdr.HashBytesSlice(e.KeyXDR)) == string(hash) {
				return e, nil
			}
		}
	}
	return nil, store.ErrNotFound
}
func (m *mockStore) ListEntries(_ context.Context, f store.EntryFilter) ([]*store.Entry, error) {
	return m.entries[f.ContractID], nil
}
func (m *mockStore) GetContractSummary(_ context.Context, id string) (*store.ContractSummary, error) {
	entries := m.entries[id]
	sum := &store.ContractSummary{ContractID: id, TotalLive: int64(len(entries))}
	return sum, nil
}
func (m *mockStore) AppendEvent(_ context.Context, ev *store.EntryEvent) error {
	key := string(ev.LedgerKeyHash)
	m.events[key] = append(m.events[key], ev)
	return nil
}
func (m *mockStore) AppendEvents(_ context.Context, evs []*store.EntryEvent) error {
	for _, ev := range evs {
		_ = m.AppendEvent(context.Background(), ev)
	}
	return nil
}
func (m *mockStore) ListEvents(_ context.Context, hash []byte) ([]*store.EntryEvent, error) {
	return m.events[string(hash)], nil
}
func (m *mockStore) GetCursor(_ context.Context, _ string) (*store.IngestCursor, error) {
	if m.cursor == nil {
		return nil, store.ErrNotFound
	}
	return m.cursor, nil
}
func (m *mockStore) SetCursor(_ context.Context, network string, seq int64) error {
	m.cursor = &store.IngestCursor{Network: network, LastIngestedLedger: seq, UpdatedAt: time.Now()}
	return nil
}
func (m *mockStore) Close() error  { return nil }
func (m *mockStore) Ping(_ context.Context) error { return nil }
func (m *mockStore) Migrate(_ context.Context) error { return nil }

// chiCtx injects URL parameters into a request context for chi handlers.
func chiCtx(r *http.Request, key, val string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, val)
	return r.WithContext(chi.NewRouteContext().SetURLVars(r.Context(), key, val))
}

func newHandler() *Handler {
	return New(newMockStore(), nil, 100, zerolog.Nop())
}

func TestHealth(t *testing.T) {
	h := newHandler()
	req := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	rr := httptest.NewRecorder()

	h.Health(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp HealthResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.Equal(t, "ok", resp.Status)
}

func TestGetContractSummary(t *testing.T) {
	ms := newMockStore()
	contractID := "CABC123"
	dur := xdr.DurabilityPersistent
	ms.entries[contractID] = []*store.Entry{
		{KeyXDR: []byte("k1"), Durability: &dur, State: xdr.EntryStateLive},
	}

	h := New(ms, nil, 100, zerolog.Nop())
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("contractId", contractID)
	req := httptest.NewRequest(http.MethodGet, "/v1/contracts/"+contractID+"/summary", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rr := httptest.NewRecorder()

	h.GetContractSummary(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var body map[string]interface{}
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&body))
	assert.Equal(t, contractID, body["contract_id"])
}

func TestListEntries(t *testing.T) {
	ms := newMockStore()
	contractID := "CABC123"
	dur := xdr.DurabilityPersistent
	ms.entries[contractID] = []*store.Entry{
		{KeyXDR: []byte("k1"), Durability: &dur, State: xdr.EntryStateLive},
		{KeyXDR: []byte("k2"), Durability: &dur, State: xdr.EntryStateLive},
	}

	h := New(ms, nil, 100, zerolog.Nop())
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("contractId", contractID)
	req := httptest.NewRequest(http.MethodGet, "/v1/contracts/"+contractID+"/entries", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rr := httptest.NewRecorder()

	h.ListEntries(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var body EntriesResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&body))
	assert.Equal(t, 2, body.Count)
}

func TestListExpiring_missingParam(t *testing.T) {
	h := newHandler()
	req := httptest.NewRequest(http.MethodGet, "/v1/expiring", nil)
	rr := httptest.NewRecorder()
	h.ListExpiring(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func (m *mockStore) UpsertWasmRef(_ context.Context, contractID string, wasmHash []byte, firstSeenLedger int64) error {
	return nil
}

func (m *mockStore) GetWasmRefs(_ context.Context, contractID string) ([]*store.WasmRefRecord, error) {
	return nil, nil
}

func (m *mockStore) GetEntryByHashPrefix(_ context.Context, hashPrefix string) (*store.Entry, error) {
	return nil, store.ErrNotFound
}
