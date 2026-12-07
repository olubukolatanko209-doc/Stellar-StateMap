package handler

import (
	"context"
	"encoding/hex"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/statemap/statemap/internal/store"
)

// GetContractsListing handles GET /v1/contracts.
// Returns the per-contract aggregate index used by the multi-contract view.
func (h *Handler) GetContractsListing(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	contracts, err := store.ListContracts(ctx, h.store)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list contracts failed", err, h.log)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"contracts": contracts,
		"count":     len(contracts),
	})
}

// GetContractWasmRefs handles GET /v1/contracts/{contractId}/wasm.
// Returns the WASM code entries referenced by this contract.
func (h *Handler) GetContractWasmRefs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	contractID := chi.URLParam(r, "contractId")

	refs, err := h.store.GetWasmRefs(ctx, contractID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "get wasm refs failed", err, h.log)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"contract_id": contractID,
		"wasm_refs":   refs,
		"count":       len(refs),
	})
}

// GetEntryByHashPrefix handles GET /v1/entries/by-prefix/{hashPrefix}.
// Looks up an entry by the leading characters of its hex key hash, for
// operators who only have a truncated hash from logs.
func (h *Handler) GetEntryByHashPrefix(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	prefix := chi.URLParam(r, "hashPrefix")

	if len(prefix) < 8 {
		writeError(w, http.StatusBadRequest, "hash prefix must be at least 4 bytes (8 hex chars)", nil, h.log)
		return
	}
	if _, err := hex.DecodeString(prefix); err != nil {
		writeError(w, http.StatusBadRequest, "invalid hex hash prefix", err, h.log)
		return
	}

	entry, err := h.store.GetEntryByHashPrefix(ctx, prefix)
	if store.IsNotFound(err) {
		writeError(w, http.StatusNotFound, "no entry matches this hash prefix", err, h.log)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "prefix lookup failed", err, h.log)
		return
	}

	writeJSON(w, http.StatusOK, entry)
}
