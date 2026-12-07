package rpc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeKeys(n int) []string {
	keys := make([]string, n)
	for i := range keys {
		keys[i] = string(rune('A'+i%26)) + string(rune('a'+i%26)) + string(rune(i/26+'0'))
	}
	return keys
}

func TestBatchKeyGroups_exactBatches(t *testing.T) {
	groups, err := BatchKeyGroups(makeKeys(400), 200)
	require.NoError(t, err)
	assert.Len(t, groups, 2)
	assert.Len(t, groups[0], 200)
	assert.Len(t, groups[1], 200)
}

func TestBatchKeyGroups_partialBatch(t *testing.T) {
	groups, err := BatchKeyGroups(makeKeys(450), 200)
	require.NoError(t, err)
	assert.Len(t, groups, 3)
	assert.Len(t, groups[2], 50)
}

func TestBatchKeyGroups_empty(t *testing.T) {
	groups, err := BatchKeyGroups(nil, 200)
	require.NoError(t, err)
	assert.Empty(t, groups)
}

func TestBatchKeyGroups_sizeOverLimit(t *testing.T) {
	_, err := BatchKeyGroups(makeKeys(10), 201)
	assert.Error(t, err)
}

func TestBatchKeyGroups_sizeZero(t *testing.T) {
	_, err := BatchKeyGroups(makeKeys(10), 0)
	assert.Error(t, err)
}

func TestFetchAllLedgerEntries(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		result := GetLedgerEntriesResult{
			LatestLedger: 1000,
			Entries: []LedgerEntry{
				{Key: "KEY-A", XDR: "xdr-a"},
				{Key: "KEY-B", XDR: "xdr-b"},
			},
		}
		raw, _ := json.Marshal(result)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + string(raw) + `}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	entries, err := c.FetchAllLedgerEntries(context.Background(), makeKeys(300))
	require.NoError(t, err)
	// 2 batches of 2 entries each.
	assert.Len(t, entries, 4)
	assert.Equal(t, 2, callCount)
}

func TestDedupKeys(t *testing.T) {
	keys := []string{"A", "B", "A", "C", "B"}
	deduped := DedupKeys(keys)
	assert.Equal(t, []string{"A", "B", "C"}, deduped)
}

func TestBuildKeySet(t *testing.T) {
	set := BuildKeySet([]string{"A", "A", "B"})
	assert.Len(t, set, 2)
	_, ok := set["A"]
	assert.True(t, ok)
}
