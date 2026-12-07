package ingester

import (
	"fmt"

	"github.com/statemap/statemap/internal/xdr"
)

// MergeTTLIntoChanges takes a slice of LedgerChanges and a map of
// ledger-key-hash → liveUntilLedger (from TTL changes in the same ledger),
// and updates each change's PostLiveUntil accordingly.
//
// This implements the "hash join" that pairs each ContractData/ContractCode
// entry with its TTL entry. The join is done via the SHA-256 hash of the
// LedgerKey XDR, exactly as Stellar core computes it.
//
// A TTL value of 0 (or absence) means the entry's TTL was deleted, which for
// temporary entries means permanent deletion, and for persistent entries means
// archival.
func MergeTTLIntoChanges(changes []*LedgerChange, ttlMap map[string]int64) error {
	for _, c := range changes {
		if c.EntryType == "ttl" {
			continue // TTL changes are the input, not the target
		}
		key := fmt.Sprintf("%x", xdr.HashBytesSlice(c.KeyXDR))
		if v, ok := ttlMap[key]; ok {
			c.PostLiveUntil = v
		}
	}
	return nil
}

// ExtractTTLMap takes the TTL-type changes from a slice and returns a
// hash → liveUntilLedger map. A liveUntilLedger of 0 means the TTL entry
// was removed (eviction or deletion).
func ExtractTTLMap(changes []*LedgerChange) map[string]int64 {
	out := make(map[string]int64)
	for _, c := range changes {
		if c.EntryType != "ttl" {
			continue
		}
		key := fmt.Sprintf("%x", xdr.HashBytesSlice(c.KeyXDR))
		out[key] = c.PostLiveUntil
	}
	return out
}

// SplitChangesByType partitions changes into (data/code, ttl) slices.
func SplitChangesByType(changes []*LedgerChange) (entryChanges, ttlChanges []*LedgerChange) {
	for _, c := range changes {
		if c.EntryType == "ttl" {
			ttlChanges = append(ttlChanges, c)
		} else {
			entryChanges = append(entryChanges, c)
		}
	}
	return entryChanges, ttlChanges
}
