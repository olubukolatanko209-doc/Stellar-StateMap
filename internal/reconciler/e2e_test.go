package reconciler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/statemap/statemap/internal/rpc"
	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRunOnce_endToEnd wires a MockStore to an httptest RPC server and
// verifies drift detection for the three scenarios: match, drift, missing.
func TestRunOnce_endToEnd(t *testing.T) {
	s := store.NewMockStore()
	ctx := context.Background()

	// Entry A: store and network agree (2_000_000).
	// Entry B: store says 2_000_000, network says 2_100_000 (drift).
	// Entry C: store has it, network does not (evicted).
	liveUntil := int64(2_000_000)
	entries := []*store.Entry{
		{LedgerKeyHash: []byte("a"), EntryType: "contract_data", KeyXDR: []byte("kA"), State: "live", LiveUntilLedger: &liveUntil, UpdatedAt: store.NowUTC()},
		{LedgerKeyHash: []byte("b"), EntryType: "contract_data", KeyXDR: []byte("kB"), State: "live", LiveUntilLedger: &liveUntil, UpdatedAt: store.NowUTC()},
		{LedgerKeyHash: []byte("c"), EntryType: "contract_data", KeyXDR: []byte("kC"), State: "live", LiveUntilLedger: &liveUntil, UpdatedAt: store.NowUTC()},
	}
	require.NoError(t, s.UpsertEntries(ctx, entries))

	networkTTL := int64(2_100_000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := rpc.GetLedgerEntriesResult{
			LatestLedger: 1_000_000,
			// Network returns entries A and B only; C is missing (evicted).
			Entries: []rpc.LedgerEntry{
				{Key: base64Of("kA"), LiveUntilLedgerSeq: &liveUntil},
				{Key: base64Of("kB"), LiveUntilLedgerSeq: &networkTTL},
			},
		}
		raw, _ := json.Marshal(result)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + string(raw) + `}`))
	}))
	defer srv.Close()

	client := rpc.NewClient(srv.URL)
	rec := New(Config{Network: "testnet", SampleSize: 10}, s, client, zerolog.Nop())

	drifts, err := rec.RunOnce(ctx)
	require.NoError(t, err)

	// B (TTL drift) and C (missing on network) are reported; A is clean.
	require.Len(t, drifts, 2)
}
	// Verify classifications via the key XDR hash.
	hashB := xdr.HashBytesSlice([]byte("kB"))
	hashC := xdr.HashBytesSlice([]byte("kC"))
	for _, d := range drifts {
		class := ClassifyDrift(d)
		switch {
		case string(d.LedgerKeyHash) == string(hashB):
			assert.Equal(t, "store stale (ingestion lag)", class)
		case string(d.LedgerKeyHash) == string(hashC):
			assert.Equal(t, "entry missing on network (evicted or deleted)", class)
		default:
			t.Fatalf("unexpected drift for hash %x", d.LedgerKeyHash)
		}
	}
}

func base64Of(s string) string {
	return xdr.RawToB64([]byte(s))
}
