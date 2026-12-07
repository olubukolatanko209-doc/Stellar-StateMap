package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLedgerWindow_plainInteger(t *testing.T) {
	ledgers, approx, err := ParseLedgerWindow("17280", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(17280), ledgers)
	assert.False(t, approx)
}

func TestParseLedgerWindow_days(t *testing.T) {
	ledgers, approx, err := ParseLedgerWindow("14d", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(241920), ledgers)
	assert.True(t, approx)
}

func TestParseLedgerWindow_invalid(t *testing.T) {
	_, _, err := ParseLedgerWindow("nonsense", 5)
	assert.Error(t, err)
}

func TestLedgersToDuration(t *testing.T) {
	// 241920 ledgers at 5s = 1209600s = 14 days
	dur := LedgersToDuration(241920, 5)
	assert.Equal(t, 14*24*time.Hour, dur)
}

func TestFormatLedgerWindow_days(t *testing.T) {
	s := FormatLedgerWindow(241920, 5)
	assert.Contains(t, s, "14 days")
}

func TestFormatLedgerWindow_hours(t *testing.T) {
	s := FormatLedgerWindow(720, 5)
	assert.Contains(t, s, "hours")
}

func TestFormatLedgerWindow_minutes(t *testing.T) {
	s := FormatLedgerWindow(60, 5)
	assert.Contains(t, s, "minutes")
}
