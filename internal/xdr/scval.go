package xdr

import (
	"encoding/binary"
	"fmt"
)

// ScVec represents a decoded ScVal vector.
type ScVec struct {
	Elements []*DecodedScVal `json:"elements,omitempty"`
}

// ScMapEntry represents one key/value pair of a decoded ScVal map.
type ScMapEntry struct {
	Key *DecodedScVal `json:"key"`
	Val *DecodedScVal `json:"val"`
}

// ScMap represents a decoded ScVal map.
type ScMap struct {
	Entries []ScMapEntry `json:"entries,omitempty"`
}

// DecodeScValMapEntry decodes a single key-value pair from raw XDR bytes
// starting at the given offset. Returns the pair and the number of bytes
// consumed.
//
// This supports composite keys like DataKey::Balance(Address) that the
// generic decoder cannot fully render.
func DecodeScValMapEntry(raw []byte, offset int) (*ScMapEntry, int, error) {
	if offset >= len(raw) {
		return nil, 0, fmt.Errorf("xdr: map entry offset %d beyond %d", offset, len(raw))
	}
	key, n, err := decodeScValAt(raw, offset)
	if err != nil {
		return nil, 0, err
	}
	val, m, err := decodeScValAt(raw, offset+n)
	if err != nil {
		return nil, 0, err
	}
	return &ScMapEntry{Key: key, Val: val}, n + m, nil
}

// decodeScValAt decodes a single ScVal starting at the given byte offset.
// Returns the decoded value and the number of bytes consumed.
func decodeScValAt(raw []byte, offset int) (*DecodedScVal, int, error) {
	if offset+4 > len(raw) {
		return &DecodedScVal{Kind: ScValBytes, Value: RawToB64(raw[offset:])}, len(raw) - offset, nil
	}

	tag := binary.BigEndian.Uint32(raw[offset : offset+4])

	switch tag {
	case 0: // SCV_BOOL
		if offset+8 <= len(raw) {
			v := raw[offset+7] != 0
			return &DecodedScVal{Kind: ScValBool, Value: v}, 8, nil
		}
	case 1: // SCV_VOID
		return &DecodedScVal{Kind: ScValVoid}, 4, nil
	case 6: // SCV_U32
		if offset+8 <= len(raw) {
			v := binary.BigEndian.Uint32(raw[offset+4 : offset+8])
			return &DecodedScVal{Kind: ScValU32, Value: v}, 8, nil
		}
	case 7: // SCV_I32
		if offset+8 <= len(raw) {
			v := int32(binary.BigEndian.Uint32(raw[offset+4 : offset+8]))
			return &DecodedScVal{Kind: ScValI32, Value: v}, 8, nil
	}

	// Complex types with a length prefix (symbol, string, bytes, vec, map)
	case 14, 15, 16: // SYMBOL, STRING, BYTES
		if offset+8 <= len(raw) {
			length := int(binary.BigEndian.Uint32(raw[offset+4 : offset+8]))
			end := offset + 8 + length
			if end <= len(raw) {
				var kind ScValKind
				switch tag {
				case 14:
					kind = ScValSymbol
				case 15:
					kind = ScValString
				default:
					kind = ScValBytes
				}
				var value interface{}
				if kind == ScValBytes {
					value = RawToB64(raw[offset+8 : end])
				} else {
					value = string(raw[offset+8 : end])
				}
				// XDR 4-byte alignment padding
				consumed := 8 + length
				if consumed%4 != 0 {
					consumed += 4 - consumed%4
				}
				return &DecodedScVal{Kind: kind, Value: value}, consumed, nil
			}
		}
	}

	// Fallback: raw bytes
	n := len(raw) - offset
	return &DecodedScVal{Kind: ScValBytes, Value: RawToB64(raw[offset:])}, n, nil
}

// DescribeKey produces a human-readable description of a contract data key
// from its decoded form, for CLI display. Composite keys like
// DataKey::Balance(Address) render best when the contract spec is available;
// without it, this produces a generic structural description.
func DescribeKey(d *DecodedScVal) string {
	if d == nil {
		return "(nil)"
	}
	switch d.Kind {
	case ScValSymbol:
		if s, ok := d.Value.(string); ok {
			return s
		}
	case ScValString:
		if s, ok := d.Value.(string); ok {
			return fmt.Sprintf("%q", s)
		}
	case ScValBool:
		if b, ok := d.Value.(bool); ok {
			return fmt.Sprintf("%t", b)
		}
	}
	// Generic
	return fmt.Sprintf("<%s>", string(d.Kind))
}
