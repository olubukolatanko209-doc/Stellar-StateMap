package ingester

import (
	"testing"
	"time"

	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleChange(changeType, entryType string) *LedgerChange {
	return &LedgerChange{
		LedgerSeq:          1_000_000,
		TxHash:             []byte("txhash"),
		ChangeType:         changeType,
		EntryType:          entryType,
		KeyXDR:             []byte("raw-key-xdr"),
		KeyB64:             "cmF3LWtleS14ZHI=",
		ContractID:         "CABC123",
		Durability:         xdr.DurabilityPersistent,
		PostLiveUntil:      2_000_000,
		PreLiveUntil:       1_900_000,
		LastModifiedLedger: 999_990,
	}
}

func TestLedgerChange_LedgerKeyHash_deterministic(t *testing.T) {
	c := sampleChange("created", "contract_data")
	h1 := c.LedgerKeyHash()
	h2 := c.LedgerKeyHash()
	assert.Equal(t, h1, h2)
	assert.Len(t, h1, 32)
}

func TestLedgerChange_ToEntry_live(t *testing.T) {
	c := sampleChange("created", "contract_data")
	now := time.Now().UTC()
	e, err := c.ToEntry(c.LedgerSeq, now)
	require.NoError(t, err)

	assert.Equal(t, xdr.EntryTypeContractData, e.EntryType)
	assert.Equal(t, xdr.EntryStateLive, e.State)
	assert.NotNil(t, e.ContractID)
	assert.Equal(t, "CABC123", *e.ContractID)
	assert.NotNil(t, e.LiveUntilLedger)
	assert.Equal(t, int64(2_000_000), *e.LiveUntilLedger)
}

func TestLedgerChange_ToEntry_evicted(t *testing.T) {
	c := sampleChange("evicted", "contract_data")
	c.PostLiveUntil = 0
	e, err := c.ToEntry(c.LedgerSeq, time.Now())
	require.NoError(t, err)
	assert.Equal(t, xdr.EntryStateArchived, e.State)
	assert.Nil(t, e.LiveUntilLedger)
}

func TestLedgerChange_ToEntry_removed(t *testing.T) {
	c := sampleChange("removed", "contract_data")
	e, err := c.ToEntry(c.LedgerSeq, time.Now())
	require.NoError(t, err)
	assert.Equal(t, xdr.EntryStateDeleted, e.State)
}

func TestLedgerChange_ToEntry_code(t *testing.T) {
	c := sampleChange("created", "contract_code")
	c.ContractID = ""
	c.WasmHash = []byte("wasm-hash-bytes")
	e, err := c.ToEntry(c.LedgerSeq, time.Now())
	require.NoError(t, err)
	assert.Equal(t, xdr.EntryTypeContractCode, e.EntryType)
	assert.Nil(t, e.ContractID)
	assert.Equal(t, []byte("wasm-hash-bytes"), e.WasmHash)
}

func TestLedgerChange_ToEntry_ttlError(t *testing.T) {
	c := sampleChange("updated", "ttl")
	_, err := c.ToEntry(c.LedgerSeq, time.Now())
	assert.Error(t, err)
}

func TestLedgerChange_ToEvent_created(t *testing.T) {
	c := sampleChange("created", "contract_data")
	ev := c.ToEvent()
	assert.Equal(t, xdr.EventCreated, ev.Event)
	assert.Nil(t, ev.OldLiveUntil)
	assert.NotNil(t, ev.NewLiveUntil)
}

func TestLedgerChange_ToEvent_ttlExtended(t *testing.T) {
	c := sampleChange("updated", "contract_data")
	c.PreLiveUntil = 1_900_000
	c.PostLiveUntil = 2_100_000
	ev := c.ToEvent()
	assert.Equal(t, xdr.EventTTLExtended, ev.Event)
	assert.Equal(t, int64(1_900_000), *ev.OldLiveUntil)
	assert.Equal(t, int64(2_100_000), *ev.NewLiveUntil)
}

func TestLedgerChange_ToEvent_evicted(t *testing.T) {
	c := sampleChange("evicted", "contract_data")
	ev := c.ToEvent()
	assert.Equal(t, xdr.EventEvicted, ev.Event)
	assert.Nil(t, ev.TxHash) // evictions have no tx
}

func TestLedgerChange_ToEvent_restored(t *testing.T) {
	c := sampleChange("restored", "contract_data")
	ev := c.ToEvent()
	assert.Equal(t, xdr.EventRestored, ev.Event)
}
