package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseWithin_plainInteger(t *testing.T) {
	ledgers, approx, err := parseWithin("17280", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(17280), ledgers)
	assert.False(t, approx)
}

func TestParseWithin_days(t *testing.T) {
	// 14 days at 5s/ledger = 14 * 86400 / 5 = 241920
	ledgers, approx, err := parseWithin("14d", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(241920), ledgers)
	assert.True(t, approx)
}

func TestParseWithin_hours(t *testing.T) {
	// 2 hours at 5s/ledger = 7200 / 5 = 1440
	ledgers, approx, err := parseWithin("2h", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(1440), ledgers)
	assert.True(t, approx)
}

func TestParseWithin_minutes(t *testing.T) {
	// 30 minutes at 5s/ledger = 1800 / 5 = 360
	ledgers, approx, err := parseWithin("30m", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(360), ledgers)
	assert.True(t, approx)
}

func TestParseWithin_seconds(t *testing.T) {
	// 100 seconds at 5s/ledger = 20
	ledgers, approx, err := parseWithin("100s", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(20), ledgers)
	assert.True(t, approx)
}

func TestParseWithin_invalidString(t *testing.T) {
	_, _, err := parseWithin("bad-input", 5)
	assert.Error(t, err)
}

func TestParseWithin_zeroCloseTime_defaultFive(t *testing.T) {
	// Should fall back to 5s/ledger when ledgerCloseSeconds is 0.
	ledgers, _, err := parseWithin("1d", 0)
	require.NoError(t, err)
	expected := int64(86400 / 5) // 17280
	assert.Equal(t, expected, ledgers)
}
