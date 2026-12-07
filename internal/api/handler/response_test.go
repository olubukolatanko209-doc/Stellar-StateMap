package handler

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr64(v int64) *int64 { return &v }
func ptrStr(s string) *string { return &s }
func ptrDur(d xdr.Durability) *xdr.Durability { return &d }

func TestEntryToJSON_binaryFields(t *testing.T) {
	keyXDR := []byte("raw-key-xdr")
	wasmHash := []byte("raw-wasm-hash")
	hash := xdr.HashBytesSlice(keyXDR)

	e := &store.Entry{
		LedgerKeyHash:      hash,
		ContractID:         ptrStr("CABC"),
		EntryType:          xdr.EntryTypeContractData,
		Durability:         ptrDur(xdr.DurabilityPersistent),
		KeyXDR:             keyXDR,
		WasmHash:           wasmHash,
		LiveUntilLedger:    ptr64(2_000_000),
		LastModifiedLedger: 1_000_000,
		State:              xdr.EntryStateLive,
		UpdatedAt:          time.Now(),
	}

	j := EntryToJSON(e)
	require.NotNil(t, j)

	assert.Equal(t, base64.StdEncoding.EncodeToString(hash), j.LedgerKeyHash)
	assert.Equal(t, base64.StdEncoding.EncodeToString(keyXDR), j.KeyXDR)
	assert.NotNil(t, j.WasmHash)
	assert.Equal(t, base64.StdEncoding.EncodeToString(wasmHash), *j.WasmHash)
}

func TestEntryToJSON_noWasmHash(t *testing.T) {
	e := &store.Entry{
		LedgerKeyHash:      []byte("hash"),
		EntryType:          xdr.EntryTypeContractData,
		KeyXDR:             []byte("key"),
		State:              xdr.EntryStateLive,
		LastModifiedLedger: 1,
		UpdatedAt:          time.Now(),
	}
	j := EntryToJSON(e)
	assert.Nil(t, j.WasmHash)
}

func TestEntriesToJSON_length(t *testing.T) {
	entries := []*store.Entry{
		{LedgerKeyHash: []byte("h1"), KeyXDR: []byte("k1"), EntryType: xdr.EntryTypeContractData, State: xdr.EntryStateLive, UpdatedAt: time.Now()},
		{LedgerKeyHash: []byte("h2"), KeyXDR: []byte("k2"), EntryType: xdr.EntryTypeContractData, State: xdr.EntryStateLive, UpdatedAt: time.Now()},
	}
	result := EntriesToJSON(entries)
	assert.Len(t, result, 2)
}

func TestEventToJSON_txHash(t *testing.T) {
	ev := &store.EntryEvent{
		LedgerKeyHash: []byte("key-hash"),
		LedgerSeq:     1_000_000,
		TxHash:        []byte("tx-hash-bytes"),
		Event:         xdr.EventCreated,
	}
	j := EventToJSON(ev)
	assert.NotNil(t, j.TxHash)
	assert.Equal(t, base64.StdEncoding.EncodeToString([]byte("tx-hash-bytes")), *j.TxHash)
}

func TestEventToJSON_noTxHash(t *testing.T) {
	ev := &store.EntryEvent{
		LedgerKeyHash: []byte("key-hash"),
		LedgerSeq:     1_000_000,
		Event:         xdr.EventEvicted,
	}
	j := EventToJSON(ev)
	assert.Nil(t, j.TxHash) // evictions have no tx
}
