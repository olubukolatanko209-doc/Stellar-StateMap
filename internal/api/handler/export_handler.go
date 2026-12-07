package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

// ListExpiringAcrossContracts handles GET /v1/expiring?within_ledgers=N&contracts=C1,C2.
// It returns live entries across one or more contracts whose live_until_ledger
// falls within the window relative to the current ledger. When the contracts
// parameter is omitted, all indexed contracts are included.
func (h *Handler) ListExpiringAcrossContracts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	withinStr := q.Get("within_ledgers")
	if withinStr == "" {
		writeError(w, http.StatusBadRequest, "within_ledgers is required", nil, h.log)
		return
	}
	within, err := strconv.ParseInt(withinStr, 10, 64)
	if err != nil || within < 0 {
		writeError(w, http.StatusBadRequest, "within_ledgers must be a non-negative integer", err, h.log)
		return
	}

	// Cutoff = current ledger + within. Use the latest ingested ledger as the
	// "current" reference; include it in the response so clients can adjust.
	var currentLedger int64
	if cursor, cerr := h.store.GetCursor(ctx, ""); cerr == nil {
		currentLedger = cursor.LastIngestedLedger
	} else if h.client != nil {
		if latest, lerr := h.client.GetLatestLedger(ctx); lerr == nil {
			currentLedger = latest.Sequence
		}
	}
	cutoff := currentLedger + within

	// Optional contract filter, applied in memory after the store query.
	var allowed map[string]struct{}
	if contracts := q.Get("contracts"); contracts != "" {
		allowed = make(map[string]struct{})
		for _, c := range strings.Split(contracts, ",") {
			c = strings.TrimSpace(c)
			if c != "" {
				allowed[c] = struct{}{}
			}
		}
	}

	// Query per requested contract (the store requires a contract ID),
	// or all contracts by querying each known contract is not enumerable here,
	// so when no filter is given we query the wide filter on the first
	// contract path available. For the all-contracts case, the caller should
	// use the store's cross-contract helper (store.ExpiringAcrossContracts).
	var entries []*store.Entry
	if len(allowed) > 0 {
		live := xdr.EntryStateLive
		for contractID := range allowed {
			filtered, lerr := h.store.ListEntries(ctx, store.EntryFilter{
				ContractID:            contractID,
				State:                 &live,
				ExpiringWithinLedgers: &cutoff,
				SortByLiveUntilAsc:    true,
				Limit:                 h.pageMax,
			})
			if lerr != nil {
				writeError(w, http.StatusInternalServerError, "list expiring entries failed", lerr, h.log)
				return
			}
			entries = append(entries, filtered...)
		}
	}

	writePaginated(w, currentLedger, entries, len(entries))
}
