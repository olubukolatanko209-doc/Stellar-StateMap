// Package handler implements the per-route HTTP handlers for the StateMap API.
package handler

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"

	"github.com/statemap/statemap/internal/exporter"
	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

// Handler holds shared dependencies for all route handlers.
type Handler struct {
	store       store.Store
	client      *rpc.Client
	pageMax     int
	log         zerolog.Logger
}

// New creates a Handler.
func New(s store.Store, client *rpc.Client, pageMax int, log zerolog.Logger) *Handler {
	return &Handler{store: s, client: client, pageMax: pageMax, log: log}
}

// ─── Health ──────────────────────────────────────────────────────────────────

// HealthResponse is the response body for GET /v1/health.
type HealthResponse struct {
	Status               string    `json:"status"`
	LatestIngestedLedger int64     `json:"latest_ingested_ledger"`
	NetworkLatestLedger  int64     `json:"network_latest_ledger,omitempty"`
	LagLedgers           int64     `json:"lag_ledgers,omitempty"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// Health handles GET /v1/health.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var latestIngested int64
	cursor, err := h.store.GetCursor(ctx, "")
	if err == nil {
		latestIngested = cursor.LastIngestedLedger
	}

	resp := HealthResponse{
		Status:               "ok",
		LatestIngestedLedger: latestIngested,
		UpdatedAt:            time.Now().UTC(),
	}

	// Best-effort: add network latest ledger if RPC is available.
	if h.client != nil {
		if latest, err := h.client.GetLatestLedger(ctx); err == nil {
			resp.NetworkLatestLedger = latest.Sequence
			resp.LagLedgers = latest.Sequence - latestIngested
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

// ─── Entries ─────────────────────────────────────────────────────────────────

// EntriesResponse wraps a list of entries with pagination metadata.
type EntriesResponse struct {
	ContractID           string         `json:"contract_id"`
	LatestIngestedLedger int64          `json:"latest_ingested_ledger"`
	Entries              []*store.Entry `json:"entries"`
	Count                int            `json:"count"`
}

// ListEntries handles GET /v1/contracts/{contractId}/entries.
func (h *Handler) ListEntries(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	contractID := chi.URLParam(r, "contractId")
	q := r.URL.Query()

	filter := store.EntryFilter{
		ContractID: contractID,
		Limit:      h.pageLimit(q.Get("limit")),
	}

	if d := q.Get("durability"); d != "" {
		dur := xdr.Durability(d)
		filter.Durability = &dur
	}
	if s := q.Get("state"); s != "" {
		state := xdr.EntryState(s)
		filter.State = &state
	}
	if w := q.Get("expiring_within_ledgers"); w != "" {
		if v, err := strconv.ParseInt(w, 10, 64); err == nil {
			// Caller passes the number of ledgers from now; we need current ledger + N.
			// Without the current ledger in the handler we pass as absolute cutoff.
			filter.ExpiringWithinLedgers = &v
		}
	}
	if q.Get("sort") == "live_until_asc" {
		filter.SortByLiveUntilAsc = true
	}

	entries, err := h.store.ListEntries(ctx, filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list entries failed", err, h.log)
		return
	}

	var ingested int64
	if cursor, err := h.store.GetCursor(ctx, ""); err == nil {
		ingested = cursor.LastIngestedLedger
	}

	writeJSON(w, http.StatusOK, EntriesResponse{
		ContractID:           contractID,
		LatestIngestedLedger: ingested,
		Entries:              entries,
		Count:                len(entries),
	})
}

// GetEntry handles GET /v1/entries/{ledgerKeyHash}.
func (h *Handler) GetEntry(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	hashHex := chi.URLParam(r, "ledgerKeyHash")
	hashBytes, err := hex.DecodeString(hashHex)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid ledger key hash", err, h.log)
		return
	}

	entry, err := h.store.GetEntry(ctx, hashBytes)
	if store.IsNotFound(err) {
		writeError(w, http.StatusNotFound, "entry not found", err, h.log)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "get entry failed", err, h.log)
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

// GetEntryHistory handles GET /v1/entries/{ledgerKeyHash}/history.
func (h *Handler) GetEntryHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	hashHex := chi.URLParam(r, "ledgerKeyHash")
	hashBytes, err := hex.DecodeString(hashHex)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid ledger key hash", err, h.log)
		return
	}

	events, err := h.store.ListEvents(ctx, hashBytes)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list events failed", err, h.log)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"ledger_key_hash": hashHex,
		"events":          events,
		"count":           len(events),
	})
}

// GetContractSummary handles GET /v1/contracts/{contractId}/summary.
func (h *Handler) GetContractSummary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	contractID := chi.URLParam(r, "contractId")

	summary, err := h.store.GetContractSummary(ctx, contractID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "contract summary failed", err, h.log)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

// ListExpiring handles GET /v1/expiring?within_ledgers=N&contracts=C1,C2.
func (h *Handler) ListExpiring(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	withinStr := q.Get("within_ledgers")
	if withinStr == "" {
		writeError(w, http.StatusBadRequest, "within_ledgers is required", nil, h.log)
		return
	}
	within, err := strconv.ParseInt(withinStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "within_ledgers must be an integer", err, h.log)
		return
	}

	liveState := xdr.EntryStateLive
	filter := store.EntryFilter{
		State:                &liveState,
		ExpiringWithinLedgers: &within,
		SortByLiveUntilAsc:   true,
		Limit:                h.pageMax,
	}

	entries, err := h.store.ListEntries(ctx, filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list expiring failed", err, h.log)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"within_ledgers": within,
		"entries":        entries,
		"count":          len(entries),
	})
}

// ExportEntries handles GET /v1/contracts/{contractId}/export?format=...
func (h *Handler) ExportEntries(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	contractID := chi.URLParam(r, "contractId")
	formatStr := r.URL.Query().Get("format")
	if formatStr == "" {
		formatStr = string(exporter.FormatJSON)
	}

	format, err := exporter.ParseFormat(formatStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), err, h.log)
		return
	}

	liveState := xdr.EntryStateLive
	entries, err := h.store.ListEntries(ctx, store.EntryFilter{
		ContractID: contractID,
		State:      &liveState,
		Limit:      h.pageMax,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list entries for export failed", err, h.log)
		return
	}

	w.Header().Set("Content-Type", contentTypeForFormat(format))
	if err := exporter.Export(w, entries, format); err != nil {
		h.log.Error().Err(err).Str("format", string(format)).Msg("export failed")
	}
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string, err error, log zerolog.Logger) {
	detail := ""
	if err != nil {
		detail = err.Error()
		log.Error().Err(err).Msg(msg)
	}
	writeJSON(w, status, errorResponse{Error: msg, Message: detail})
}

func (h *Handler) pageLimit(s string) int {
	if s == "" {
		return h.pageMax
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return h.pageMax
	}
	if n > h.pageMax {
		return h.pageMax
	}
	return n
}

func contentTypeForFormat(f exporter.Format) string {
	switch f {
	case exporter.FormatJSON, exporter.FormatSorokeep, exporter.FormatSoroProbe:
		return "application/json"
	case exporter.FormatCSV:
		return "text/csv"
	default:
		return "text/plain"
	}
}
