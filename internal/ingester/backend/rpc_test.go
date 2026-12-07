package backend

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/statemap/statemap/internal/rpc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeRPCServer(t *testing.T, sequence int64, xdrBlob string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := rpc.GetLedgersResult{
			LatestLedger: sequence,
			NextCursor:   "",
			Ledgers: []rpc.LedgerMeta{
				{Sequence: sequence, Hash: "hash1", LedgerMetaXDR: base64.StdEncoding.EncodeToString([]byte(xdrBlob))},
			},
		}
		raw, _ := json.Marshal(result)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + string(raw) + `}`))
	}))
}

func TestRPCBackend_LatestLedger(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := rpc.LatestLedgerResult{Sequence: 9876543, ProtocolVersion: 23}
		raw, _ := json.Marshal(result)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + string(raw) + `}`))
	}))
	defer srv.Close()

	b := NewRPCBackend(rpc.NewClient(srv.URL))
	seq, err := b.LatestLedger(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(9876543), seq)
}

func TestRPCBackend_GetLedger(t *testing.T) {
	xdrData := "fake-xdr-bytes"
	srv := makeRPCServer(t, 12345, xdrData)
	defer srv.Close()

	b := NewRPCBackend(rpc.NewClient(srv.URL))
	raw, err := b.GetLedger(context.Background(), 12345)
	require.NoError(t, err)
	assert.Equal(t, []byte(xdrData), raw)
}

func TestRPCBackend_StreamLedgers_cancel(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		// Return empty ledgers to simulate being at tip.
		result := rpc.GetLedgersResult{LatestLedger: 1000, Ledgers: nil}
		raw, _ := json.Marshal(result)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + string(raw) + `}`))
	}))
	defer srv.Close()

	b := NewRPCBackend(rpc.NewClient(srv.URL)).WithPollInterval(10 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	ch, err := b.StreamLedgers(ctx, 1000)
	require.NoError(t, err)

	// Drain and wait for cancellation.
	for range ch {
	}
	// Should have polled at least once and stopped cleanly.
	assert.GreaterOrEqual(t, callCount, 1)
}
