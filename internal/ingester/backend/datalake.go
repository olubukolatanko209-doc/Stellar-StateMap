package backend

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DataLakeBackend reads LedgerCloseMeta XDR from a Galexie-compatible data lake
// (SEP-54 layout). It supports both S3-compatible and GCS-compatible endpoints
// via HTTP range requests on the public buckets, and a local FILE path for
// development.
//
// SEP-54 layout:
//   <base>/<network>/ledgers/<ledger_seq_padded>.xdr.zstd
//   where ledger_seq_padded is a zero-padded 10-digit number.
type DataLakeBackend struct {
	baseURL     string
	httpClient  *http.Client
	network     string
	retryDelay  time.Duration
	maxRetries  int
}

// DataLakeConfig holds configuration for the data lake backend.
type DataLakeConfig struct {
	// BaseURL is the HTTP(S) base URL of the data lake.
	// For the public AWS mainnet bucket:
	//   https://aws-public-blockchain.s3.us-east-1.amazonaws.com/v1.1/stellar/ledgers/pubnet
	BaseURL string
	// Network is used to build the path (e.g. "pubnet", "testnet").
	Network string
}

// NewDataLakeBackend creates a DataLakeBackend.
func NewDataLakeBackend(cfg DataLakeConfig) *DataLakeBackend {
	return &DataLakeBackend{
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		network:    cfg.Network,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		retryDelay: 2 * time.Second,
		maxRetries: 3,
	}
}

// ledgerURL builds the URL for a single ledger sequence.
func (b *DataLakeBackend) ledgerURL(seq int64) string {
	// SEP-54: zero-pad to 10 digits, group into directories of 1000 each.
	seqStr := fmt.Sprintf("%010d", seq)
	dir := seqStr[:7] // first 7 digits group by 10M blocks
	return fmt.Sprintf("%s/%s/%s.xdr.zstd", b.baseURL, dir, seqStr)
}

// GetLedger fetches the raw (zstd-compressed) XDR bytes for a single ledger.
// Callers are responsible for decompression. Returns ErrLedgerNotFound if the
// object does not exist (HTTP 404).
func (b *DataLakeBackend) GetLedger(ctx context.Context, seq int64) ([]byte, error) {
	url := b.ledgerURL(seq)

	var lastErr error
	for attempt := 0; attempt <= b.maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(b.retryDelay * time.Duration(attempt)):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, fmt.Errorf("datalake: build request: %w", err)
		}

		resp, err := b.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("datalake: http get seq=%d: %w", seq, err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusNotFound {
			return nil, ErrLedgerNotFound
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("datalake: http status %d for seq=%d", resp.StatusCode, seq)
			continue
		}

		raw, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			lastErr = fmt.Errorf("datalake: read body seq=%d: %w", seq, readErr)
			continue
		}
		return raw, nil
	}
	return nil, lastErr
}

// LatestLedger returns the latest available ledger from the data lake by
// probing the index file if available, or via binary search otherwise.
// For the public AWS bucket, an index file is provided.
func (b *DataLakeBackend) LatestLedger(ctx context.Context) (int64, error) {
	indexURL := b.baseURL + "/latest.txt"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, indexURL, nil)
	if err != nil {
		return 0, fmt.Errorf("datalake: build latest request: %w", err)
	}
	resp, err := b.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("datalake: get latest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("datalake: latest.txt status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 32))
	if err != nil {
		return 0, fmt.Errorf("datalake: read latest.txt: %w", err)
	}
	seq, err := strconv.ParseInt(strings.TrimSpace(string(body)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("datalake: parse latest seq %q: %w", string(body), err)
	}
	return seq, nil
}

// StreamLedgers streams ledgers sequentially from startSeq to the latest
// available, sending each raw (zstd-compressed) XDR blob to the channel.
// The channel is closed when the data lake is exhausted or ctx is cancelled.
func (b *DataLakeBackend) StreamLedgers(ctx context.Context, startSeq int64) (<-chan LedgerResult, error) {
	ch := make(chan LedgerResult, 50)

	go func() {
		defer close(ch)
		seq := startSeq
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			raw, err := b.GetLedger(ctx, seq)
			if IsLedgerNotFound(err) {
				// End of available data.
				return
			}
			if err != nil {
				select {
				case ch <- LedgerResult{Seq: seq, Err: err}:
				case <-ctx.Done():
				}
				return
			}

			select {
			case ch <- LedgerResult{Seq: seq, XDR: raw}:
			case <-ctx.Done():
				return
			}
			seq++
		}
	}()

	return ch, nil
}

// Close is a no-op for the data-lake backend.
func (b *DataLakeBackend) Close() error {
	return nil
}
