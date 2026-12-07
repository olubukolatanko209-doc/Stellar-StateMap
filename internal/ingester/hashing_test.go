package ingester

import (
	"fmt"
	"testing"

	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeDataChange(keyRaw string) *LedgerChange {
	return &LedgerChange{
		LedgerSeq:  1,
		EntryType:  "contract_data",
		KeyXDR:     []byte(keyRaw),
		ChangeType: "created",
	}
}

func makeTTLChange(keyRaw string, liveUntil int64) *LedgerChange {
	return &LedgerChange{
		LedgerSeq:     1,
		EntryType:     "ttl",
		KeyXDR:        []byte(keyRaw),
		PostLiveUntil: liveUntil,
	}
}

func TestExtractTTLMap(t *testing.T) {
	changes := []*LedgerChange{
		makeDataChange("key-a"),
		makeTTLChange("key-a", 2_000_000),
		makeDataChange("key-b"),
		makeTTLChange("key-b", 1_500_000),
		makeTTLChange("key-c", 0), // TTL deleted
	}

	m := ExtractTTLMap(changes)
	assert.Len(t, m, 3)
	assert.Equal(t, int64(2_000_000), m[hashOf("key-a")])
	assert.Equal(t, int64(1_500_000), m[hashOf("key-b")])
	assert.Equal(t, int64(0), m[hashOf("key-c")])
}

func TestMergeTTLIntoChanges(t *testing.T) {
	dataA := makeDataChange("key-a")
	dataB := makeDataChange("key-b")
	changes := []*LedgerChange{dataA, dataB}

	ttlMap := map[string]int64{
		hashOf("key-a"): 2_000_000,
		hashOf("key-b"): 1_500_000,
	}

	err := MergeTTLIntoChanges(changes, ttlMap)
	require.NoError(t, err)
	assert.Equal(t, int64(2_000_000), dataA.PostLiveUntil)
	assert.Equal(t, int64(1_500_000), dataB.PostLiveUntil)
}

func TestMergeTTLIntoChanges_missingTTL(t *testing.T) {
	dataA := makeDataChange("key-unknown")
	changes := []*LedgerChange{dataA}
	ttlMap := map[string]int64{} // no TTL for this key

	err := MergeTTLIntoChanges(changes, ttlMap)
	require.NoError(t, err)
	// PostLiveUntil remains zero — no TTL seen in this ledger.
	assert.Equal(t, int64(0), dataA.PostLiveUntil)
}

func TestSplitChangesByType(t *testing.T) {
	changes := []*LedgerChange{
		makeDataChange("key-a"),
		makeTTLChange("key-a", 100),
		makeDataChange("key-b"),
	}

	entryChanges, ttlChanges := SplitChangesByType(changes)
	assert.Len(t, entryChanges, 2)
	assert.Len(t, ttlChanges, 1)
}

func hashOf(s string) string {
	return fmt.Sprintf("%x", xdr.HashBytesSlice([]byte(s)))
}
