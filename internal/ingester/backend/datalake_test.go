package backend

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDataLakeBackend_ledgerURL(t *testing.T) {
	b := NewDataLakeBackend(DataLakeConfig{
		BaseURL: "https://bucket.example.com",
		Network: "pubnet",
	})

	url := b.ledgerURL(1234567890)
	// seq 1234567890 → padded to 1234567890 (10 digits), dir = 1234567
	assert.Equal(t, "https://bucket.example.com/1234567/1234567890.xdr.zstd", url)
}

func TestDataLakeBackend_ledgerURL_shortSeq(t *testing.T) {
	b := NewDataLakeBackend(DataLakeConfig{BaseURL: "https://base", Network: "testnet"})
	url := b.ledgerURL(1)
	// seq 1 → padded 0000000001, dir = 0000000
	assert.Equal(t, "https://base/0000000/0000000001.xdr.zstd", url)
}

func TestDataLakeBackend_GetLedger_notFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	b := NewDataLakeBackend(DataLakeConfig{BaseURL: srv.URL, Network: "pubnet"})
	_, err := b.GetLedger(context.Background(), 12345)
	assert.True(t, IsLedgerNotFound(err))
}

func TestDataLakeBackend_GetLedger_success(t *testing.T) {
	payload := []byte("fake-xdr-data")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	b := NewDataLakeBackend(DataLakeConfig{BaseURL: srv.URL, Network: "pubnet"})
	raw, err := b.GetLedger(context.Background(), 12345)
	require.NoError(t, err)
	assert.Equal(t, payload, raw)
}

func TestDataLakeBackend_LatestLedger(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest.txt" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("9999999\n"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	b := NewDataLakeBackend(DataLakeConfig{BaseURL: srv.URL, Network: "pubnet"})
	seq, err := b.LatestLedger(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(9999999), seq)
}

func TestDataLakeBackend_StreamLedgers_cancel(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusNotFound) // simulates end of data
	}))
	defer srv.Close()

	b := NewDataLakeBackend(DataLakeConfig{BaseURL: srv.URL, Network: "pubnet"})
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // immediate cancel

	ch, err := b.StreamLedgers(ctx, 1)
	require.NoError(t, err)
	for range ch {
	}
	// No panics, channel drained cleanly.
}
