// Package ingester walks Stellar LedgerCloseMeta and extracts ContractData,
// ContractCode, and TTL entry changes into store.Entry and store.EntryEvent
// records.
package ingester

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
)

// LedgerChange represents a single ledger entry change extracted from
// LedgerCloseMeta. It carries pre/post state so the processor can determine
// the event type.
type LedgerChange struct {
	// LedgerSeq is the sequence of the ledger that produced this change.
	LedgerSeq int64

	// TxHash is the transaction hash, or nil for protocol-driven changes
	// (evictions, upgrade changes).
	TxHash []byte

	// ChangeType is one of "created", "updated", "removed", "restored", "evicted".
	ChangeType string

	// EntryType is "contract_data", "contract_code", or "ttl".
	EntryType string

	// KeyXDR is the raw XDR bytes of the LedgerKey.
	KeyXDR []byte

	// KeyB64 is the base64-encoded XDR LedgerKey (suitable for RPC calls).
	KeyB64 string

	// ContractID is the contract address (C... encoding) for contract_data entries.
	ContractID string

	// Durability is "persistent", "temporary", or "instance" for contract_data entries.
	Durability xdr.Durability

	// WasmHash is the SHA-256 hash of the WASM code, for contract_code entries
	// and instance contract_data entries.
	WasmHash []byte

	// KeyDecoded is the best-effort JSON-decoded ScVal key.
	KeyDecoded []byte

	// PostLiveUntil is the liveUntilLedger from the post-change TTL entry.
	// Zero means the TTL was deleted (eviction) or not present.
	PostLiveUntil int64

	// PreLiveUntil is the liveUntilLedger from the pre-change TTL entry.
	PreLiveUntil int64

	// LastModifiedLedger is the lastModifiedLedgerSeq from the post-change entry.
	LastModifiedLedger int64
}

// LedgerKeyHash computes the SHA-256 hash of this change's LedgerKey.
func (c *LedgerChange) LedgerKeyHash() []byte {
	h := xdr.HashBytesSlice(c.KeyXDR)
	return h
}

// ToEntry converts a LedgerChange into a store.Entry.
// It should only be called for contract_data or contract_code changes, not TTL.
func (c *LedgerChange) ToEntry(ledgerSeq int64, now time.Time) (*store.Entry, error) {
	if c.EntryType == "ttl" {
		return nil, fmt.Errorf("ingester: cannot convert TTL change to entry directly")
	}

	hash := c.LedgerKeyHash()

	var entryType xdr.EntryType
	switch c.EntryType {
	case "contract_data":
		entryType = xdr.EntryTypeContractData
	case "contract_code":
		entryType = xdr.EntryTypeContractCode
	default:
		return nil, fmt.Errorf("ingester: unknown entry type %q", c.EntryType)
	}

	state := xdr.EntryStateLive
	if c.ChangeType == "removed" || c.ChangeType == "deleted" {
		state = xdr.EntryStateDeleted
	} else if c.ChangeType == "evicted" {
		state = xdr.EntryStateArchived
	}

	var contractID *string
	if c.ContractID != "" {
		cid := c.ContractID
		contractID = &cid
	}

	var dur *xdr.Durability
	if c.Durability != "" {
		d := c.Durability
		dur = &d
	}

	var liveUntil *int64
	if c.PostLiveUntil > 0 {
		lu := c.PostLiveUntil
		liveUntil = &lu
	}

	createdLedger := ledgerSeq

	return &store.Entry{
		LedgerKeyHash:      hash,
		ContractID:         contractID,
		EntryType:          entryType,
		Durability:         dur,
		KeyXDR:             c.KeyXDR,
		KeyDecoded:         c.KeyDecoded,
		WasmHash:           c.WasmHash,
		LiveUntilLedger:    liveUntil,
		LastModifiedLedger: c.LastModifiedLedger,
		State:              state,
		CreatedLedger:      &createdLedger,
		UpdatedAt:          now,
	}, nil
}

// ToEvent converts a LedgerChange into a store.EntryEvent.
func (c *LedgerChange) ToEvent() *store.EntryEvent {
	hash := c.LedgerKeyHash()

	var eventType xdr.EventType
	switch c.ChangeType {
	case "created":
		eventType = xdr.EventCreated
	case "updated":
		if c.PreLiveUntil != c.PostLiveUntil {
			eventType = xdr.EventTTLExtended
		} else {
			eventType = xdr.EventUpdated
		}
	case "removed", "deleted":
		eventType = xdr.EventDeleted
	case "evicted":
		eventType = xdr.EventEvicted
	case "restored":
		eventType = xdr.EventRestored
	default:
		eventType = xdr.EventUpdated
	}

	var oldLU, newLU *int64
	if c.PreLiveUntil > 0 {
		v := c.PreLiveUntil
		oldLU = &v
	}
	if c.PostLiveUntil > 0 {
		v := c.PostLiveUntil
		newLU = &v
	}

	return &store.EntryEvent{
		LedgerKeyHash: hash,
		LedgerSeq:     c.LedgerSeq,
		TxHash:        c.TxHash,
		Event:         eventType,
		OldLiveUntil:  oldLU,
		NewLiveUntil:  newLU,
	}
}

// KeyB64FromRaw base64-encodes raw XDR bytes into a RPC-compatible key string.
func KeyB64FromRaw(raw []byte) string {
	return base64.StdEncoding.EncodeToString(raw)
}
