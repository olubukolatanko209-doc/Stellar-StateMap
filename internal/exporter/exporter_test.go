package exporter

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/statemap/statemap/internal/store"
	"github.com/statemap/statemap/internal/xdr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr64(v int64) *int64 { return &v }
func ptrStr(s string) *string { return &s }
func ptrDur(d xdr.Durability) *xdr.Durability { return &d }

func sampleEntries() []*store.Entry {
	return []*store.Entry{
		{
			KeyXDR:          []byte("key-bytes-1"),
			Durability:      ptrDur(xdr.DurabilityPersistent),
			LiveUntilLedger: ptr64(2_000_000),
			ContractID:      ptrStr("CABC"),
			State:           xdr.EntryStateLive,
		},
		{
			KeyXDR:          []byte("key-bytes-2"),
			Durability:      ptrDur(xdr.DurabilityTemporary),
			LiveUntilLedger: ptr64(1_500_000),
			ContractID:      ptrStr("CABC"),
			State:           xdr.EntryStateLive,
		},
	}
}

func TestExportJSON(t *testing.T) {
	var buf bytes.Buffer
	err := Export(&buf, sampleEntries(), FormatJSON)
	require.NoError(t, err)

	var out []JSONKeyEntry
	require.NoError(t, json.Unmarshal(buf.Bytes(), &out))
	assert.Len(t, out, 2)
	assert.Equal(t, "persistent", out[0].Durability)
	assert.Equal(t, int64(2_000_000), *out[0].LiveUntilLedger)
	assert.Equal(t, base64.StdEncoding.EncodeToString([]byte("key-bytes-1")), out[0].KeyXDR)
}

func TestExportXDR(t *testing.T) {
	var buf bytes.Buffer
	err := Export(&buf, sampleEntries(), FormatXDR)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	assert.Len(t, lines, 2)
	assert.Equal(t, base64.StdEncoding.EncodeToString([]byte("key-bytes-1")), lines[0])
	assert.Equal(t, base64.StdEncoding.EncodeToString([]byte("key-bytes-2")), lines[1])
}

func TestExportSorokeep(t *testing.T) {
	var buf bytes.Buffer
	err := Export(&buf, sampleEntries(), FormatSorokeep)
	require.NoError(t, err)

	var out []SorokeepEntry
	require.NoError(t, json.Unmarshal(buf.Bytes(), &out))
	assert.Len(t, out, 2)
	assert.Equal(t, "persistent", out[0].Durability)
}

func TestExportSentinel(t *testing.T) {
	var buf bytes.Buffer
	err := Export(&buf, sampleEntries(), FormatSentinel)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	assert.Len(t, lines, 2)
}

func TestExportSoroProbe(t *testing.T) {
	var buf bytes.Buffer
	err := Export(&buf, sampleEntries(), FormatSoroProbe)
	require.NoError(t, err)

	var out []SoroProbeEntry
	require.NoError(t, json.Unmarshal(buf.Bytes(), &out))
	assert.Len(t, out, 2)
	assert.Equal(t, int64(2_000_000), *out[0].TTL)
}

func TestExportUnknownFormat(t *testing.T) {
	var buf bytes.Buffer
	err := Export(&buf, sampleEntries(), "nope")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nope")
}

func TestParseFormat(t *testing.T) {
	for _, f := range KnownFormats {
		got, err := ParseFormat(string(f))
		require.NoError(t, err)
		assert.Equal(t, f, got)
	}

	_, err := ParseFormat("bad-format")
	assert.Error(t, err)
}

func TestFilterLiveEntries(t *testing.T) {
	entries := []*store.Entry{
		{State: xdr.EntryStateLive},
		{State: xdr.EntryStateArchived},
		{State: xdr.EntryStateLive},
		{State: xdr.EntryStateDeleted},
	}
	live := FilterLiveEntries(entries)
	assert.Len(t, live, 2)
}
