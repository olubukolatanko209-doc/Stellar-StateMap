package xdr

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnumValues(t *testing.T) {
	// Entry types.
	assert.Equal(t, "contract_data", string(EntryTypeContractData))
	assert.Equal(t, "contract_code", string(EntryTypeContractCode))

	// Durability — must match the store CHECK constraint and the
	// exporter's durability strings exactly.
	assert.Equal(t, "persistent", string(DurabilityPersistent))
	assert.Equal(t, "temporary", string(DurabilityTemporary))
	assert.Equal(t, "instance", string(DurabilityInstance))

	// Entry states — must match the entries.state CHECK constraint.
	assert.Equal(t, "live", string(EntryStateLive))
	assert.Equal(t, "archived", string(EntryStateArchived))
	assert.Equal(t, "deleted", string(EntryStateDeleted))
}

func TestEventValues(t *testing.T) {
	// Event names — must match the entry_events.event CHECK constraint.
	assert.Equal(t, "created", string(EventCreated))
	assert.Equal(t, "updated", string(EventUpdated))
	assert.Equal(t, "ttl_extended", string(EventTTLExtended))
	assert.Equal(t, "evicted", string(EventEvicted))
	assert.Equal(t, "restored", string(EventRestored))
	assert.Equal(t, "deleted", string(EventDeleted))
}

func TestRawToB64Roundtrip(t *testing.T) {
	raw := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	b64 := RawToB64(raw)

	back, err := B64ToRaw(b64)
	assert.NoError(t, err)
	assert.Equal(t, raw, back)
}
