// Package backend defines the LedgerBackend interface and common types used by
// both the RPC live-tail backend and the data-lake backfill backend.
package backend

import (
	"context"
	"io"
)

// LedgerBackend is the source of LedgerCloseMeta XDR that the ingester
// consumes. The two implementations are:
//   - RPCBackend: streams from Stellar RPC using getLedgers (live tail).
//   - DataLakeBackend: reads from a Galexie-compatible S3/GCS data lake
//     (backfill).
type LedgerBackend interface {
	// GetLedger returns the raw XDR bytes for a single ledger sequence.
	// Returns io.EOF when the backend has reached its end (data-lake only;
	// the RPC backend streams indefinitely).
	GetLedger(ctx context.Context, seq int64) ([]byte, error)

	// StreamLedgers streams LedgerCloseMeta XDR starting from startSeq.
	// Each call to the returned channel delivers one ledger. The channel is
	// closed when the context is cancelled or the backend is exhausted.
	StreamLedgers(ctx context.Context, startSeq int64) (<-chan LedgerResult, error)

	// LatestLedger returns the most recent ledger sequence available from
	// this backend.
	LatestLedger(ctx context.Context) (int64, error)

	// Close releases any resources held by the backend.
	Close() error
}

// LedgerResult carries a single ledger's XDR bytes or an error.
type LedgerResult struct {
	Seq int64
	XDR []byte
	Err error
}

// ErrLedgerNotFound is returned when a ledger is not available from the backend.
var ErrLedgerNotFound = errLedgerNotFound("ledger not found")

type errLedgerNotFound string

func (e errLedgerNotFound) Error() string { return string(e) }

// IsLedgerNotFound reports whether err is ErrLedgerNotFound.
func IsLedgerNotFound(err error) bool {
	_, ok := err.(errLedgerNotFound)
	if ok {
		return true
	}
	return err == io.EOF
}
