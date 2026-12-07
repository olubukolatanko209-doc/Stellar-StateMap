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

func TestGetNetworkConfig(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := map[string]interface{}{
			"networkConfig": map[string]interface{}{
				"minPersistentTTL": 2_073_600,
				"minTemporaryTTL":  6_048,
				"maxEntryTTL":      5_030_400,
			},
			"latestLedger": 9_876_543,
		}
		raw, _ := json.Marshal(result)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + string(raw) + `}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	cfg, err := c.GetNetworkConfig(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(2_073_600), cfg.MinPersistentTTL)
	assert.Equal(t, int64(6_048), cfg.MinTemporaryTTL)
	assert.Equal(t, int64(5_030_400), cfg.MaxEntryTTL)
}

func TestEstimateRentFee_exactWords(t *testing.T) {
	// 32-byte entry → 1 word
	est := EstimateRentFee(&NetworkConfig{}, 32)
	assert.Equal(t, int64(1), est.EntrySizeWords)
	assert.Positive(t, est.EstimatedRentFeeStroops)
}

func TestEstimateRentFee_roundUp(t *testing.T) {
	// 33-byte entry → 2 words (rounded up)
	est := EstimateRentFee(&NetworkConfig{}, 33)
	assert.Equal(t, int64(2), est.EntrySizeWords)
}

func TestEstimateRentFee_zero(t *testing.T) {
	est := EstimateRentFee(&NetworkConfig{}, 0)
	assert.Equal(t, int64(0), est.EntrySizeWords)
	assert.Equal(t, int64(0), est.EstimatedRentFeeStroops)
}
