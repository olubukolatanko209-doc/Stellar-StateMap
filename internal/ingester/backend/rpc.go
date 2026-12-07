package backend

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/statemap/statemap/internal/rpc"
)

// RPCBackend streams ledger close metadata from a Stellar RPC endpoint using
// the getLedgers method. It is used for the live-tail ingestion path.
type RPCBackend struct {
	client      *rpc.Client
	pollInterval time.Duration
}

// NewRPCBackend creates an RPCBackend that polls the given RPC client.
func NewRPCBackend(client *rpc.Client) *RPCBackend {
	return &RPCBackend{
		client:      client,
		pollInterval: 6 * time.Second, // slightly above average ledger close time
	}
}

// WithPollInterval overrides the polling interval (useful for tests).
func (b *RPCBackend) WithPollInterval(d time.Duration) *RPCBackend {
	b.pollInterval = d
	return b
}

// LatestLedger returns the network's current ledger sequence.
func (b *RPCBackend) LatestLedger(ctx context.Context) (int64, error) {
	result, err := b.client.GetLatestLedger(ctx)
	if err != nil {
		return 0, fmt.Errorf("rpc backend: latest ledger: %w", err)
	}
	return result.Sequence, nil
}

// GetLedger fetches the LedgerCloseMeta XDR for a single sequence via getLedgers.
func (b *RPCBackend) GetLedger(ctx context.Context, seq int64) ([]byte, error) {
	result, err := b.client.GetLedgers(ctx, rpc.GetLedgersParams{
		StartLedger: seq,
		Limit:       1,
	})
	if err != nil {
		return nil, fmt.Errorf("rpc backend: get ledger %d: %w", seq, err)
	}
	if len(result.Ledgers) == 0 {
		return nil, ErrLedgerNotFound
	}
	raw, err := base64.StdEncoding.DecodeString(result.Ledgers[0].LedgerMetaXDR)
	if err != nil {
		return nil, fmt.Errorf("rpc backend: decode ledger XDR: %w", err)
	}
	return raw, nil
}

// StreamLedgers streams ledgers starting from startSeq, following the tip of
// the chain in real time. It polls getLedgers and pages through results using
// the cursor returned by RPC, sleeping between polls when the chain is current.
// The returned channel is closed when ctx is cancelled.
func (b *RPCBackend) StreamLedgers(ctx context.Context, startSeq int64) (<-chan LedgerResult, error) {
	ch := make(chan LedgerResult, 100)

	go func() {
		defer close(ch)

		cursor := ""
		currentSeq := startSeq

		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			params := rpc.GetLedgersParams{
				StartLedger: currentSeq,
				Cursor:      cursor,
				Limit:       200,
			}

			result, err := b.client.GetLedgers(ctx, params)
			if err != nil {
				select {
				case ch <- LedgerResult{Err: fmt.Errorf("rpc backend: stream getLedgers: %w", err)}:
				case <-ctx.Done():
				}
				return
			}

			if len(result.Ledgers) == 0 {
				// We are at the tip; wait for the next ledger.
				select {
				case <-ctx.Done():
					return
				case <-time.After(b.pollInterval):
					continue
				}
			}

			for _, ledger := range result.Ledgers {
				raw, decErr := base64.StdEncoding.DecodeString(ledger.LedgerMetaXDR)
				if decErr != nil {
					select {
					case ch <- LedgerResult{Seq: ledger.Sequence, Err: fmt.Errorf("rpc backend: decode XDR seq=%d: %w", ledger.Sequence, decErr)}:
					case <-ctx.Done():
						return
					}
					continue
				}
				select {
				case ch <- LedgerResult{Seq: ledger.Sequence, XDR: raw}:
				case <-ctx.Done():
					return
				}
				currentSeq = ledger.Sequence + 1
			}

			cursor = result.NextCursor
		}
	}()

	return ch, nil
}

// Close is a no-op for the RPC backend (the HTTP client manages its own pool).
func (b *RPCBackend) Close() error {
	return nil
}
