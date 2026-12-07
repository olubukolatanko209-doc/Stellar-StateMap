package processor

import (
	"encoding/base64"
	"fmt"
)

// ContractCodeFields holds the parsed fields from a CONTRACT_CODE ledger entry.
type ContractCodeFields struct {
	// WasmHash is the SHA-256 hash of the WASM bytecode (from the LedgerKey).
	WasmHash []byte
	// KeyXDR is the raw XDR bytes of the LedgerKey.
	KeyXDR []byte
}

// ParseContractCodeKey parses a base64-encoded XDR LedgerKey for a
// CONTRACT_CODE entry and returns the extracted fields.
//
// XDR layout (from stellar-xdr):
//   LedgerEntryType CONTRACT_CODE = 7  (4 bytes, big-endian)
//   ext               (4 bytes)
//   hash              (32 bytes SHA-256)
func ParseContractCodeKey(keyB64 string) (*ContractCodeFields, error) {
	raw, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return nil, fmt.Errorf("processor: base64 decode contract code key: %w", err)
	}

	// Minimum: 4 (discriminant) + 4 (ext) + 32 (hash) = 40 bytes.
	if len(raw) < 40 {
		return nil, fmt.Errorf("processor: contract code key too short (%d bytes)", len(raw))
	}

	discriminant := uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])
	if discriminant != 7 {
		return nil, fmt.Errorf("processor: not a CONTRACT_CODE key (discriminant=%d)", discriminant)
	}

	// The 32-byte WASM hash is at offset 8 (after 4-byte type + 4-byte ext).
	wasmHash := make([]byte, 32)
	copy(wasmHash, raw[8:40])

	return &ContractCodeFields{
		WasmHash: wasmHash,
		KeyXDR:   raw,
	}, nil
}
