package xdr

import (
	"encoding/json"
	"fmt"
)

// ScValKind names the top-level kind of a Soroban ScVal.
type ScValKind string

const (
	ScValBool        ScValKind = "bool"
	ScValVoid        ScValKind = "void"
	ScValI32         ScValKind = "i32"
	ScValU32         ScValKind = "u32"
	ScValI64         ScValKind = "i64"
	ScValU64         ScValKind = "u64"
	ScValI128         ScValKind = "i128"
	ScValU128         ScValKind = "u128"
	ScValBytes       ScValKind = "bytes"
	ScValString      ScValKind = "string"
	ScValSymbol      ScValKind = "symbol"
	ScValAddress     ScValKind = "address"
	ScValVec         ScValKind = "vec"
	ScValMap         ScValKind = "map"
	ScValLedgerKeyContractInstance ScValKind = "ledger_key_contract_instance"
)

// DecodedScVal is a human-readable representation of a Soroban ScVal.
// It is stored as JSONB in the entries table (key_decoded column).
type DecodedScVal struct {
	Kind  ScValKind   `json:"kind"`
	Value interface{} `json:"value,omitempty"`
}

// DecodeScValJSON attempts to decode an XDR-encoded ScVal (provided as raw bytes)
// into a human-readable DecodedScVal. When the contract spec is unavailable,
// decoding is limited to generic ScVal structure recognition.
//
// This is a best-effort operation. If decoding fails, the raw XDR is preserved
// in the entries table and nil is returned without error.
func DecodeScValJSON(raw []byte) (*DecodedScVal, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("xdr: empty ScVal bytes")
	}

	// Minimal type-tag parsing: the first 4 bytes of an XDR discriminated union
	// encode the type tag as a big-endian uint32.
	if len(raw) < 4 {
		return &DecodedScVal{Kind: ScValBytes, Value: RawToB64(raw)}, nil
	}

	tag := uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])

	// XDR type tags for ScVal variants (from the Stellar XDR spec).
	// https://github.com/stellar/stellar-xdr/blob/curr/Stellar-contract.x
	switch tag {
	case 0: // SCV_BOOL
		if len(raw) >= 8 {
			v := raw[7] != 0
			return &DecodedScVal{Kind: ScValBool, Value: v}, nil
		}
	case 1: // SCV_VOID
		return &DecodedScVal{Kind: ScValVoid}, nil
	case 6: // SCV_U32
		if len(raw) >= 8 {
			v := uint32(raw[4])<<24 | uint32(raw[5])<<16 | uint32(raw[6])<<8 | uint32(raw[7])
			return &DecodedScVal{Kind: ScValU32, Value: v}, nil
		}
	case 7: // SCV_I32
		if len(raw) >= 8 {
			v := int32(raw[4])<<24 | int32(raw[5])<<16 | int32(raw[6])<<8 | int32(raw[7])
			return &DecodedScVal{Kind: ScValI32, Value: v}, nil
		}
	case 8: // SCV_U64
		if len(raw) >= 12 {
			v := uint64(raw[4])<<56 | uint64(raw[5])<<48 | uint64(raw[6])<<40 | uint64(raw[7])<<32 |
				uint64(raw[8])<<24 | uint64(raw[9])<<16 | uint64(raw[10])<<8 | uint64(raw[11])
			return &DecodedScVal{Kind: ScValU64, Value: v}, nil
		}
	case 9: // SCV_I64
		if len(raw) >= 12 {
			v := int64(raw[4])<<56 | int64(raw[5])<<48 | int64(raw[6])<<40 | int64(raw[7])<<32 |
				int64(raw[8])<<24 | int64(raw[9])<<16 | int64(raw[10])<<8 | int64(raw[11])
			return &DecodedScVal{Kind: ScValI64, Value: v}, nil
		}
	case 14: // SCV_SYMBOL
		return decodeXDRString(raw[4:], ScValSymbol)
	case 15: // SCV_STRING
		return decodeXDRString(raw[4:], ScValString)
	case 16: // SCV_BYTES
		if len(raw) >= 8 {
			length := int(uint32(raw[4])<<24 | uint32(raw[5])<<16 | uint32(raw[6])<<8 | uint32(raw[7]))
			end := 8 + length
			if end <= len(raw) {
				return &DecodedScVal{Kind: ScValBytes, Value: RawToB64(raw[8:end])}, nil
			}
		}
	case 255: // SCV_LEDGER_KEY_CONTRACT_INSTANCE
		return &DecodedScVal{Kind: ScValLedgerKeyContractInstance}, nil
	}

	// Unknown or complex type: return raw base64.
	return &DecodedScVal{Kind: ScValBytes, Value: RawToB64(raw)}, nil
}

func decodeXDRString(payload []byte, kind ScValKind) (*DecodedScVal, error) {
	if len(payload) < 4 {
		return &DecodedScVal{Kind: kind, Value: ""}, nil
	}
	length := int(uint32(payload[0])<<24 | uint32(payload[1])<<16 | uint32(payload[2])<<8 | uint32(payload[3]))
	end := 4 + length
	if end > len(payload) {
		return &DecodedScVal{Kind: kind, Value: ""}, nil
	}
	return &DecodedScVal{Kind: kind, Value: string(payload[4:end])}, nil
}

// DecodedScValToJSON serialises a DecodedScVal to a JSON byte slice for storage.
func DecodedScValToJSON(d *DecodedScVal) ([]byte, error) {
	if d == nil {
		return nil, nil
	}
	b, err := json.Marshal(d)
	if err != nil {
		return nil, fmt.Errorf("xdr: marshal decoded ScVal: %w", err)
	}
	return b, nil
}
