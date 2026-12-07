package processor

import (
	"encoding/base64"
	"fmt"
)

// TTLFields holds the parsed fields from a TTL ledger entry.
// A TTLEntry contains the hash of the associated LedgerKey and the
// liveUntilLedgerSeq. StateMap joins TTL entries to data/code entries using
// the key hash.
type TTLFields struct {
	// KeyHash is the SHA-256 hash of the LedgerKey this TTL entry belongs to.
	// This matches the ledger_key_hash column in the entries table.
	KeyHash []byte
	// LiveUntilLedger is the last ledger at which the associated entry is live.
	LiveUntilLedger int64
}

// ParseTTLEntry parses a base64-encoded XDR LedgerEntry (not LedgerKey) for a
// TTL entry and returns the extracted fields.
//
// XDR layout (from stellar-xdr TTLEntry):
//   LedgerEntryType TTL = 8    (4 bytes, big-endian)
//   keyHash                    (32 bytes SHA-256)
//   liveUntilLedgerSeq         (4 bytes, big-endian uint32)
//
// Note: in XDR the type discriminant appears as part of the outer LedgerEntry
// union before the TTLEntry body. The function expects the full LedgerEntry XDR.
func ParseTTLEntry(entryB64 string) (*TTLFields, error) {
	raw, err := base64.StdEncoding.DecodeString(entryB64)
	if err != nil {
		return nil, fmt.Errorf("processor: base64 decode TTL entry: %w", err)
	}

	// Minimum: 4 (LedgerEntryType) + 32 (keyHash) + 4 (liveUntilLedgerSeq) = 40 bytes
	if len(raw) < 40 {
		return nil, fmt.Errorf("processor: TTL entry too short (%d bytes)", len(raw))
	}

	discriminant := uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])
	if discriminant != 8 {
		return nil, fmt.Errorf("processor: not a TTL entry (discriminant=%d)", discriminant)
	}

	keyHash := make([]byte, 32)
	copy(keyHash, raw[4:36])

	liveUntil := int64(uint32(raw[36])<<24 | uint32(raw[37])<<16 |
		uint32(raw[38])<<8 | uint32(raw[39]))

	return &TTLFields{
		KeyHash:         keyHash,
		LiveUntilLedger: liveUntil,
	}, nil
}

// ParseTTLKey parses a base64-encoded XDR LedgerKey for a TTL entry and
// returns the referenced key hash.
//
// XDR layout (LedgerKeyTTL):
//   LedgerEntryType TTL = 8  (4 bytes)
//   keyHash                  (32 bytes)
func ParseTTLKey(keyB64 string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return nil, fmt.Errorf("processor: base64 decode TTL key: %w", err)
	}
	if len(raw) < 36 {
		return nil, fmt.Errorf("processor: TTL key too short (%d bytes)", len(raw))
	}
	discriminant := uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])
	if discriminant != 8 {
		return nil, fmt.Errorf("processor: not a TTL key (discriminant=%d)", discriminant)
	}
	keyHash := make([]byte, 32)
	copy(keyHash, raw[4:36])
	return keyHash, nil
}
