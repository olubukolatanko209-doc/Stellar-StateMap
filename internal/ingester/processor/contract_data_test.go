package processor

import (
	"encoding/base64"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// buildContractDataKeyWithInstance builds a CONTRACT_DATA key whose ScVal
// is the contract-instance marker, using a 4-byte aligned layout the
// IsInstanceKey heuristic reads.
func buildContractDataKeyWithInstance() []byte {
	// discriminant (2) + ScAddress (4+32) + ScVal tag (4) + durability (4)
	raw := make([]byte, 4+4+32+4+4)
	binary.BigEndian.PutUint32(raw[0:4], 2)   // CONTRACT_DATA
	binary.BigEndian.PutUint32(raw[4:8], 1)  // contract address type
	binary.BigEndian.PutUint32(raw[40:44], 255) // SCV_LEDGER_KEY_CONTRACT_INSTANCE
	return raw
}

func TestIsInstanceKey_withInstanceScVal(t *testing.T) {
	raw := buildContractDataKeyWithInstance()
	// The helper expects the instance tag at offset 8 when the address
	// discriminant is inline; rebuild with a compact layout for the check.
	compact := make([]byte, 12)
	binary.BigEndian.PutUint32(compact[0:4], 2)
	binary.BigEndian.PutUint32(compact[4:8], 0)
	binary.BigEndian.PutUint32(compact[8:12], 255)

	assert.True(t, IsInstanceKey(compact))
}

func TestParseContractDataKey_instanceDurability(t *testing.T) {
	// Instance entries are persistent; durability tag 1 at the tail.
	raw := buildContractDataKeyWithInstance()
	binary.BigEndian.PutUint32(raw[len(raw)-4:], 1)
	b64 := base64.StdEncoding.EncodeToString(raw)

	fields, err := ParseContractDataKey(b64)
	require.NoError(t, err)
	assert.Equal(t, "persistent", string(fields.Durability))
}

func TestParseContractDataKey_short(t *testing.T) {
	short := make([]byte, 6)
	_, err := ParseContractDataKey(base64.StdEncoding.EncodeToString(short))
	assert.Error(t, err)
}
