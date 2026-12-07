package handler

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

// EntryJSON is the JSON-serialisable representation of a store.Entry.
// It base64-encodes binary fields (ledger_key_hash, key_xdr, wasm_hash) so
// they are safe to include in JSON responses without further encoding.
type EntryJSON struct {
	LedgerKeyHash      string          `json:"ledger_key_hash"`
	ContractID         *string         `json:"contract_id,omitempty"`
	EntryType          xdr.EntryType   `json:"entry_type"`
	Durability         *xdr.Durability `json:"durability,omitempty"`
	KeyXDR             string          `json:"key_xdr"`
	KeyDecoded         json.RawMessage `json:"key_decoded,omitempty"`
	WasmHash           *string         `json:"wasm_hash,omitempty"`
	LiveUntilLedger    *int64          `json:"live_until_ledger,omitempty"`
	LastModifiedLedger int64           `json:"last_modified_ledger"`
	State              xdr.EntryState  `json:"state"`
	CreatedLedger      *int64          `json:"created_ledger,omitempty"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

// EntryToJSON converts a store.Entry to its JSON-serialisable form.
func EntryToJSON(e *store.Entry) *EntryJSON {
	j := &EntryJSON{
		LedgerKeyHash:      base64.StdEncoding.EncodeToString(e.LedgerKeyHash),
		ContractID:         e.ContractID,
		EntryType:          e.EntryType,
		Durability:         e.Durability,
		KeyXDR:             base64.StdEncoding.EncodeToString(e.KeyXDR),
		KeyDecoded:         e.KeyDecoded,
		LiveUntilLedger:    e.LiveUntilLedger,
		LastModifiedLedger: e.LastModifiedLedger,
		State:              e.State,
		CreatedLedger:      e.CreatedLedger,
		UpdatedAt:          e.UpdatedAt,
	}
	if len(e.WasmHash) > 0 {
		h := base64.StdEncoding.EncodeToString(e.WasmHash)
		j.WasmHash = &h
	}
	return j
}

// EntriesToJSON converts a slice of entries.
func EntriesToJSON(entries []*store.Entry) []*EntryJSON {
	out := make([]*EntryJSON, len(entries))
	for i, e := range entries {
		out[i] = EntryToJSON(e)
	}
	return out
}

// EventJSON is the JSON-serialisable representation of a store.EntryEvent.
type EventJSON struct {
	ID            int64          `json:"id"`
	LedgerKeyHash string         `json:"ledger_key_hash"`
	LedgerSeq     int64          `json:"ledger_seq"`
	TxHash        *string        `json:"tx_hash,omitempty"`
	Event         xdr.EventType  `json:"event"`
	OldLiveUntil  *int64         `json:"old_live_until,omitempty"`
	NewLiveUntil  *int64         `json:"new_live_until,omitempty"`
}

// EventToJSON converts a store.EntryEvent to its JSON form.
func EventToJSON(ev *store.EntryEvent) *EventJSON {
	j := &EventJSON{
		ID:            ev.ID,
		LedgerKeyHash: base64.StdEncoding.EncodeToString(ev.LedgerKeyHash),
		LedgerSeq:     ev.LedgerSeq,
		Event:         ev.Event,
		OldLiveUntil:  ev.OldLiveUntil,
		NewLiveUntil:  ev.NewLiveUntil,
	}
	if len(ev.TxHash) > 0 {
		h := base64.StdEncoding.EncodeToString(ev.TxHash)
		j.TxHash = &h
	}
	return j
}

// paginatedResponse wraps a list response with standard metadata.
type paginatedResponse struct {
	LatestIngestedLedger int64       `json:"latest_ingested_ledger,omitempty"`
	Count                int         `json:"count"`
	Data                 interface{} `json:"data"`
}

// writePaginated writes a paginated JSON response.
func writePaginated(w http.ResponseWriter, ingestedLedger int64, data interface{}, count int) {
	writeJSON(w, http.StatusOK, paginatedResponse{
		LatestIngestedLedger: ingestedLedger,
		Count:                count,
		Data:                 data,
	})
}
