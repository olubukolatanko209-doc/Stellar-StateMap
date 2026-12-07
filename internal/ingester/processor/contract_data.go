// Package processor contains per-entry-type change processors. Each processor
// knows how to extract the fields StateMap cares about from a raw LedgerChange
// and produce a normalised ingester.LedgerChange ready for storage.
package processor

import (
	"encoding/base64"
	"fmt"

	xdrpkg "github.com/statemap/statemap/internal/xdr"
)

// ContractDataFields holds the parsed fields from a CONTRACT_DATA ledger entry.
type ContractDataFields struct {
	// ContractID is the contract address (C... encoding).
	ContractID string
	// Durability is the storage durability class.
	Durability xdrpkg.Durability
	// KeyXDR is the raw XDR bytes of the ScVal key.
	KeyXDR []byte
	// KeyDecoded is the best-effort JSON representation of the ScVal key.
	KeyDecoded []byte
	// WasmHash is non-nil for CONTRACT_INSTANCE entries (they reference a WASM).
	WasmHash []byte
}

// ParseContractDataKey parses a base64-encoded XDR LedgerKey for a
// CONTRACT_DATA entry and returns the extracted fields.
//
// The function performs structural parsing only; it does not validate contract
// IDs or decode all ScVal types. See internal/xdr/decode.go for ScVal decoding.
func ParseContractDataKey(keyB64 string) (*ContractDataFields, error) {
	raw, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return nil, fmt.Errorf("processor: base64 decode contract data key: %w", err)
	}
	if len(raw) < 8 {
		return nil, fmt.Errorf("processor: contract data key too short (%d bytes)", len(raw))
	}

	// XDR LedgerKey discriminant is a 4-byte big-endian uint32.
	// LedgerEntryType CONTRACT_DATA = 2 (from stellar-xdr).
	discriminant := uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])
	if discriminant != 2 {
		return nil, fmt.Errorf("processor: not a CONTRACT_DATA key (discriminant=%d)", discriminant)
	}

	// After the discriminant, the CONTRACT_DATA key contains:
	//   contract (ScAddress, 4+N bytes)
	//   key      (ScVal, variable)
	//   durability (ContractDataDurability, 4 bytes) — TEMPORARY=0, PERSISTENT=1
	//
	// Because ScAddress and ScVal are variable-length XDR, we read durability
	// from the last 4 bytes of the key rather than fully parsing the struct.
	dur := xdrpkg.DurabilityPersistent
	if len(raw) >= 4 {
		durTag := uint32(raw[len(raw)-4])<<24 | uint32(raw[len(raw)-3])<<16 |
			uint32(raw[len(raw)-2])<<8 | uint32(raw[len(raw)-1])
		if durTag == 0 {
			dur = xdrpkg.DurabilityTemporary
		}
	}

	// Best-effort ScVal decode of the key portion (bytes 4..len-4 approximation).
	var keyDecoded []byte
	if len(raw) > 8 {
		keyPortion := raw[4 : len(raw)-4]
		decoded, decErr := xdrpkg.DecodeScValJSON(keyPortion)
		if decErr == nil {
			keyDecoded, _ = xdrpkg.DecodedScValToJSON(decoded)
		}
	}

	return &ContractDataFields{
		Durability: dur,
		KeyXDR:     raw,
		KeyDecoded: keyDecoded,
	}, nil
}

// IsInstanceKey reports whether the raw XDR key is an SCV_LEDGER_KEY_CONTRACT_INSTANCE
// ScVal, meaning this entry is the contract instance itself (not user data).
func IsInstanceKey(keyXDR []byte) bool {
	// The ScVal for a contract instance key has discriminant 255.
	// In the LedgerKey XDR, the ScVal starts after the 4-byte LedgerEntryType
	// discriminant (2 = CONTRACT_DATA) and the 4-byte ScAddress discriminant.
	// Position 8 (or later) holds the ScVal type tag.
	if len(keyXDR) < 12 {
		return false
	}
	scValTag := uint32(keyXDR[8])<<24 | uint32(keyXDR[9])<<16 |
		uint32(keyXDR[10])<<8 | uint32(keyXDR[11])
	return scValTag == 255 // SCV_LEDGER_KEY_CONTRACT_INSTANCE
}
