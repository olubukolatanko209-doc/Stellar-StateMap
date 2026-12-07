package rpc

import (
	"context"
	"fmt"
)

// BatchKeyGroups splits a list of ledger entry keys into batches of at most
// `size` keys, respecting the RPC getLedgerEntries batch limit of 200.
//
// The RPC getLedgerEntries method accepts up to 200 keys per request.
// StateMap batches keys in groups of 200 or fewer to respect this limit.
func BatchKeyGroups(keys []string, size int) ([][]string, error) {
	if size <= 0 {
		return nil, fmt.Errorf("rpc: batch size must be positive, got %d", size)
	}
	if size > 200 {
		return nil, fmt.Errorf("rpc: batch size cannot exceed 200, got %d", size)
	}

	var groups [][]string
	for i := 0; i < len(keys); i += size {
		end := i + size
		if end > len(keys) {
			end = len(keys)
		}
		groups = append(groups, keys[i:end])
	}
	return groups, nil
}

// FetchAllLedgerEntries fetches all entries for the given keys, transparently
// batching requests in groups of 200 (the RPC batch limit).
func (c *Client) FetchAllLedgerEntries(ctx context.Context, keys []string) ([]LedgerEntry, error) {
	groups, err := BatchKeyGroups(keys, 200)
	if err != nil {
		return nil, fmt.Errorf("rpc: batch keys: %w", err)
	}

	var all []LedgerEntry
	for i, group := range groups {
		result, err := c.GetLedgerEntries(ctx, group)
		if err != nil {
			return nil, fmt.Errorf("rpc: fetch group %d of %d: %w", i+1, len(groups), err)
		}
		all = append(all, result.Entries...)
	}
	return all, nil
}

// BuildKeySet converts a slice of base64 keys to a set for deduplication.
func BuildKeySet(keys []string) map[string]struct{} {
	s := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		s[k] = struct{}{}
	}
	return s
}

// DedupKeys removes duplicate keys while preserving order.
func DedupKeys(keys []string) []string {
	seen := make(map[string]struct{}, len(keys))
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			out = append(out, k)
		}
	}
	return out
}
