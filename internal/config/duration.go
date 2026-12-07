package config

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// durationPattern matches strings like "14d", "2h", "30m", "45s".
var durationPattern = regexp.MustCompile(`^(\d+)(d|h|m|s)$`)

// ParseLedgerWindow converts a window string (ledger count or duration string)
// into a ledger count using the given close time in seconds.
//
// If the value is a plain integer, it is used directly and approximate is false.
// If it matches a duration pattern, it is converted and approximate is true —
// the caller must label the result as an estimate.
func ParseLedgerWindow(s string, closeSeconds int) (ledgers int64, approximate bool, err error) {
	if n, perr := strconv.ParseInt(s, 10, 64); perr == nil {
		return n, false, nil
	}

	m := durationPattern.FindStringSubmatch(s)
	if m == nil {
		return 0, false, fmt.Errorf("cannot parse window %q: use a ledger count or a duration like 14d, 7d, 2h", s)
	}

	n, _ := strconv.ParseInt(m[1], 10, 64)
	if n < 0 {
		return 0, false, fmt.Errorf("window cannot be negative: %q", s)
	}

	if closeSeconds <= 0 {
		closeSeconds = 5
	}

	var seconds int64
	switch m[2] {
	case "d":
		seconds = n * 86400
	case "h":
		seconds = n * 3600
	case "m":
		seconds = n * 60
	case "s":
		seconds = n
	}
	return seconds / int64(closeSeconds), true, nil
}

// LedgersToDuration converts a ledger count back to an approximate duration.
func LedgersToDuration(ledgers int64, closeSeconds int) time.Duration {
	if closeSeconds <= 0 {
		closeSeconds = 5
	}
	return time.Duration(ledgers*int64(closeSeconds)) * time.Second
}

// FormatLedgerWindow pretty-prints a ledger count with its approximate
// duration, for CLI output.
func FormatLedgerWindow(ledgers int64, closeSeconds int) string {
	dur := LedgersToDuration(ledgers, closeSeconds)
	if dur.Hours() >= 48 {
		return fmt.Sprintf("%d ledgers (~%.0f days)", ledgers, dur.Hours()/24)
	}
	if dur.Hours() >= 1 {
		return fmt.Sprintf("%d ledgers (~%.1f hours)", ledgers, dur.Hours())
	}
	return fmt.Sprintf("%d ledgers (~%.0f minutes)", ledgers, dur.Minutes())
}
