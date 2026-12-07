package processor

import (
	"encoding/base64"
	"fmt"

	xdrpkg "github.com/statemap/statemap/internal/xdr"
)

// EvictedKeyFields holds the fields extracted from an evicted ledger key.
// From Protocol 23+ (LedgerCloseMetaV2), evicted entries carry only the key —
// not the full entry value. StateMap keeps the last-known value from earlier
// changes and marks the entry as 'archived'.
type EvictedKeyFields struct {
	// KeyHash is the SHA-256 hash of the LedgerKey XDR.
	KeyHash []byte
	// KeyXDR is the raw XDR bytes of the evicted LedgerKey.
	KeyXDR []byte
	// EntryType is "contract_data" or "contract_code".
	EntryType string
}

// ParseEvictedKey decodes a base64-encoded XDR LedgerKey from the
// evictedKeys list in LedgerCloseMetaV2.evictedLedgerKeys and returns the
// key hash and entry type.
func ParseEvictedKey(keyB64 string) (*EvictedKeyFields, error) {
	raw, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return nil, fmt.Errorf("processor: base64 decode evicted key: %w", err)
	}
	if len(raw) < 4 {
		return nil, fmt.Errorf("processor: evicted key too short (%d bytes)", len(raw))
	}

	discriminant := uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])
	var entryType string
	switch discriminant {
	case 2:
		entryType = "contract_data"
	case 7:
		entryType = "contract_code"
	default:
		// Not a Soroban entry — skip.
		return nil, nil
	}

	return &EvictedKeyFields{
		KeyHash:   xdrpkg.HashBytesSlice(raw),
		KeyXDR:    raw,
		EntryType: entryType,
	}, nil
}

// IsTemporaryKey returns true if this contract_data key belongs to a temporary
// entry. Temporary entries are permanently deleted on eviction; persistent
// entries are archived and can be restored.
//
// The heuristic: read the durability tag from the last 4 bytes. 0 = temporary.
func IsTemporaryKey(keyXDR []byte) bool {
	if len(keyXDR) < 8 {
		return false
	}
	tag := uint32(keyXDR[len(keyXDR)-4])<<24 | uint32(keyXDR[len(keyXDR)-3])<<16 |
		uint32(keyXDR[len(keyXDR)-2])<<8 | uint32(keyXDR[len(keyXDR)-1])
	return tag == 0
}
