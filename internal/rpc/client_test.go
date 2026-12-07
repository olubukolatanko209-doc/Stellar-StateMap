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

func jsonResponse(t *testing.T, w http.ResponseWriter, result interface{}) {
	t.Helper()
	raw, err := json.Marshal(result)
	require.NoError(t, err)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + string(raw) + `}`))
}

func TestGetLatestLedger(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(t, w, LatestLedgerResult{
			ID:              "abc",
			Sequence:        1234567,
			ProtocolVersion: 23,
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	result, err := c.GetLatestLedger(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(1234567), result.Sequence)
	assert.Equal(t, 23, result.ProtocolVersion)
}

func TestGetLedgerEntries(t *testing.T) {
	liveUntil := int64(2000000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(t, w, GetLedgerEntriesResult{
			LatestLedger: 1234567,
			Entries: []LedgerEntry{
				{
					Key:                "AAAA",
					XDR:                "BBBB",
					LastModifiedLedger: 1230000,
					LiveUntilLedgerSeq: &liveUntil,
				},
			},
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	result, err := c.GetLedgerEntries(context.Background(), []string{"AAAA"})
	require.NoError(t, err)
	assert.Len(t, result.Entries, 1)
	assert.Equal(t, "AAAA", result.Entries[0].Key)
	assert.Equal(t, liveUntil, *result.Entries[0].LiveUntilLedgerSeq)
}

func TestGetLedgerEntries_batchLimitExceeded(t *testing.T) {
	c := NewClient("http://localhost")
	keys := make([]string, 201)
	_, err := c.GetLedgerEntries(context.Background(), keys)
	assert.ErrorContains(t, err, "200")
}

func TestGetLedgers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(t, w, GetLedgersResult{
			LatestLedger: 1234567,
			NextCursor:   "cursor123",
			Ledgers: []LedgerMeta{
				{Hash: "hash1", Sequence: 1234560, LedgerMetaXDR: "AAAA"},
				{Hash: "hash2", Sequence: 1234561, LedgerMetaXDR: "BBBB"},
			},
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	result, err := c.GetLedgers(context.Background(), GetLedgersParams{StartLedger: 1234560})
	require.NoError(t, err)
	assert.Len(t, result.Ledgers, 2)
	assert.Equal(t, "cursor123", result.NextCursor)
}

func TestRPCError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"method not found"}}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	_, err := c.GetLatestLedger(context.Background())
	assert.ErrorContains(t, err, "method not found")
}
