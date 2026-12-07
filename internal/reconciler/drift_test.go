package reconciler

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func p64(v int64) *int64 { return &v }
func ps(s string) *string { return &s }

func TestClassifyDrift_missingOnNetwork(t *testing.T) {
	d := &DriftRecord{StoredLiveUntil: p64(100), NetworkLiveUntil: nil}
	assert.Equal(t, "entry missing on network (evicted or deleted)", ClassifyDrift(d))
}

func TestClassifyDrift_storeStaleMissing(t *testing.T) {
	d := &DriftRecord{StoredLiveUntil: nil, NetworkLiveUntil: p64(100)}
	assert.Equal(t, "store stale (missing TTL record)", ClassifyDrift(d))
}

func TestClassifyDrift_ingestionLag(t *testing.T) {
	d := &DriftRecord{StoredLiveUntil: p64(100), NetworkLiveUntil: p64(200)}
	assert.Equal(t, "store stale (ingestion lag)", ClassifyDrift(d))
}

func TestClassifyDrift_storeAhead(t *testing.T) {
	d := &DriftRecord{StoredLiveUntil: p64(300), NetworkLiveUntil: p64(200)}
	assert.Equal(t, "store ahead (possible ingestion bug)", ClassifyDrift(d))
}

func TestClassifyDrift_unknown(t *testing.T) {
	d := &DriftRecord{}
	assert.Equal(t, "unknown", ClassifyDrift(d))
}

func TestFormatDriftReport_noDrift(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, FormatDriftReport(&buf, nil))
	assert.Contains(t, buf.String(), "OK — no drift detected")
}

func TestFormatDriftReport_withDrifts(t *testing.T) {
	drifts := []*DriftRecord{
		{LedgerKeyHash: []byte("hash1"), StoredLiveUntil: p64(100), NetworkLiveUntil: p64(200), ContractID: ps("CABC")},
		{LedgerKeyHash: []byte("hash2"), StoredLiveUntil: nil, NetworkLiveUntil: p64(300), ContractID: nil},
	}
	var buf bytes.Buffer
	require.NoError(t, FormatDriftReport(&buf, drifts))
	out := buf.String()
	assert.Contains(t, out, "2 discrepancies")
	assert.Contains(t, out, "CABC")
}

func TestSortDriftsByContract(t *testing.T) {
	drifts := []*DriftRecord{
		{ContractID: ps("CZZZ")},
		{ContractID: nil},
		{ContractID: ps("CAAA")},
	}
	SortDriftsByContract(drifts)
	assert.Nil(t, drifts[0].ContractID)
	assert.Equal(t, "CAAA", *drifts[1].ContractID)
	assert.Equal(t, "CZZZ", *drifts[2].ContractID)
}
