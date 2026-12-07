package processor

import (
	"encoding/base64"
	"fmt"

	xdrpkg "github.com/statemap/statemap/internal/xdr"
)

// RestoredEntryFields holds the fields extracted from a restored ledger entry
// change. From Protocol 23+ (CAP-66), restored entries appear in the ledger
// entry changes with change type LEDGER_ENTRY_RESTORE. They come back at the
// minimum TTL, so the new liveUntilLedger is typically current + minPersistentTTL.
type RestoredEntryFields struct {
	// KeyHash is the SHA-256 hash of the LedgerKey XDR.
	KeyHash []byte
	// KeyXDR is the raw XDR bytes of the restored LedgerKey.
	KeyXDR []byte
	// EntryType is "contract_data" or "contract_code".
	EntryType string
	// NewLiveUntil is the liveUntilLedger after restoration.
	NewLiveUntil int64
}

// ParseRestoredEntry decodes a base64-encoded restored entry from a ledger
// change and returns the extracted fields.
//
// A restored entry in XDR is a full LedgerEntry (not just a key), so we need
// to look at both the key and the associated TTL.
func ParseRestoredEntry(keyB64 string, newLiveUntil int64) (*RestoredEntryFields, error) {
	raw, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return nil, fmt.Errorf("processor: base64 decode restored key: %w", err)
	}
	if len(raw) < 4 {
		return nil, fmt.Errorf("processor: restored key too short (%d bytes)", len(raw))
	}

	discriminant := uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])
	var entryType string
	switch discriminant {
	case 2:
		entryType = "contract_data"
	case 7:
		entryType = "contract_code"
	default:
		return nil, fmt.Errorf("processor: restored entry is not contract_data or contract_code (discriminant=%d)", discriminant)
	}

	return &RestoredEntryFields{
		KeyHash:      xdrpkg.HashBytesSlice(raw),
		KeyXDR:       raw,
		EntryType:    entryType,
		NewLiveUntil: newLiveUntil,
	}, nil
}
