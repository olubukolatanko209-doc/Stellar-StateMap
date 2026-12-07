package watchdog

import (
	"context"

	"github.com/rs/zerolog"
)

// LogNotifier writes alerts to the structured log. It is the default
// notifier and requires no configuration.
type LogNotifier struct {
	log zerolog.Logger
}

// NewLogNotifier creates a LogNotifier.
func NewLogNotifier(log zerolog.Logger) *LogNotifier {
	return &LogNotifier{log: log}
}

// NotifyExpiring logs the alert at warn level.
func (n *LogNotifier) NotifyExpiring(_ context.Context, alert *Alert) error {
	n.log.Warn().
		Int("count", alert.Count).
		Int64("within_ledgers", alert.WithinLedgers).
		Int64("current_ledger", alert.CurrentLedger).
		Str("contract", alert.ContractID).
		Msg("entries approaching expiry")
	return nil
}
