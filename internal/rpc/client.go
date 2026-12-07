// Package rpc provides a minimal Stellar RPC client for the methods StateMap
// needs: getLedgers (live tail), getLedgerEntries (reconciliation), and
// getLatestLedger (health / lag).
package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is a JSON-RPC 2.0 client for Stellar RPC.
type Client struct {
	endpoint   string
	httpClient *http.Client
}

// NewClient creates an RPC client pointing at the given endpoint URL.
func NewClient(endpoint string) *Client {
	return &Client{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// LatestLedger calls getLatestLedger and returns the current ledger sequence.
type LatestLedgerResult struct {
	ID               string `json:"id"`
	Sequence         int64  `json:"sequence"`
	ProtocolVersion  int    `json:"protocolVersion"`
}

// GetLatestLedger returns the network's current ledger sequence and protocol version.
func (c *Client) GetLatestLedger(ctx context.Context) (*LatestLedgerResult, error) {
	var result LatestLedgerResult
	if err := c.call(ctx, "getLatestLedger", nil, &result); err != nil {
		return nil, fmt.Errorf("rpc: getLatestLedger: %w", err)
	}
	return &result, nil
}

// LedgerEntry is one entry returned by getLedgerEntries.
type LedgerEntry struct {
	Key                 string `json:"key"`                 // base64 XDR LedgerKey
	XDR                 string `json:"xdr"`                 // base64 XDR LedgerEntry
	LastModifiedLedger  int64  `json:"lastModifiedLedgerSeq"`
	LiveUntilLedgerSeq  *int64 `json:"liveUntilLedgerSeq"`
}

// GetLedgerEntriesResult is the response from getLedgerEntries.
type GetLedgerEntriesResult struct {
	Entries     []LedgerEntry `json:"entries"`
	LatestLedger int64        `json:"latestLedger"`
}

// GetLedgerEntries fetches up to 200 ledger entries by their base64 XDR keys.
// If a key does not exist on the network, it is omitted from the result.
func (c *Client) GetLedgerEntries(ctx context.Context, keys []string) (*GetLedgerEntriesResult, error) {
	if len(keys) > 200 {
		return nil, fmt.Errorf("rpc: getLedgerEntries: batch limit is 200, got %d", len(keys))
	}
	params := map[string]interface{}{"keys": keys}
	var result GetLedgerEntriesResult
	if err := c.call(ctx, "getLedgerEntries", params, &result); err != nil {
		return nil, fmt.Errorf("rpc: getLedgerEntries: %w", err)
	}
	return &result, nil
}

// LedgerMeta is one ledger returned by getLedgers.
type LedgerMeta struct {
	Hash     string `json:"hash"`
	Sequence int64  `json:"sequence"`
	// LedgerMetaXDR is the base64-encoded XDR LedgerCloseMeta.
	LedgerMetaXDR string `json:"ledgerMetaXDR"`
}

// GetLedgersParams are the parameters for getLedgers.
type GetLedgersParams struct {
	StartLedger int64  `json:"startLedger"`
	// Pagination cursor (opaque string from a previous response).
	Cursor      string `json:"cursor,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

// GetLedgersResult is the response from getLedgers.
type GetLedgersResult struct {
	Ledgers    []LedgerMeta `json:"ledgers"`
	NextCursor string        `json:"cursor"`
	LatestLedger int64       `json:"latestLedger"`
}

// GetLedgers fetches a page of ledger close metadata starting from startLedger.
func (c *Client) GetLedgers(ctx context.Context, params GetLedgersParams) (*GetLedgersResult, error) {
	if params.Limit == 0 {
		params.Limit = 200
	}
	var result GetLedgersResult
	if err := c.call(ctx, "getLedgers", params, &result); err != nil {
		return nil, fmt.Errorf("rpc: getLedgers: %w", err)
	}
	return &result, nil
}

// NetworkConfig holds the Soroban network configuration parameters needed for
// fee/rent calculations. StateMap reads these live and never hard-codes them.
type NetworkConfig struct {
	MinPersistentTTL  int64 `json:"minPersistentTTL"`
	MinTemporaryTTL   int64 `json:"minTemporaryTTL"`
	MaxEntryTTL       int64 `json:"maxEntryTTL"`
}

// rpcRequest is a JSON-RPC 2.0 request.
type rpcRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
	ID      int         `json:"id"`
}

// rpcResponse is a JSON-RPC 2.0 response.
type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string {
	return fmt.Sprintf("rpc error %d: %s", e.Code, e.Message)
}

// call sends a JSON-RPC 2.0 request and unmarshals the result into out.
func (c *Client) call(ctx context.Context, method string, params interface{}, out interface{}) error {
	body, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      1,
	})
	if err != nil {
		return fmt.Errorf("rpc: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("rpc: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("rpc: http post: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("rpc: read response body: %w", err)
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(raw, &rpcResp); err != nil {
		return fmt.Errorf("rpc: unmarshal response: %w", err)
	}
	if rpcResp.Error != nil {
		return rpcResp.Error
	}
	if out != nil {
		if err := json.Unmarshal(rpcResp.Result, out); err != nil {
			return fmt.Errorf("rpc: unmarshal result: %w", err)
		}
	}
	return nil
}
