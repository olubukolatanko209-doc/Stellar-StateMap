package ingester

import (
	"encoding/binary"
)

// keyScanResult is one hit from the XDR discriminant scanner.
type keyScanResult struct {
	// Offset is the byte position of the hit.
	Offset int
	// Discriminant is the XDR entry type tag: 2 = CONTRACT_DATA,
	// 7 = CONTRACT_CODE, 8 = TTL.
	Discriminant uint32
}

// scanForKeyDiscriminants returns all 4-byte-aligned positions in the blob
// whose big-endian value is one of the Soroban entry discriminants.
//
// The scanner is a candidate finder only: raw ledger XDR contains many
// 4-byte words, and a word that happens to equal 2, 7, or 8 is not
// necessarily a key. Downstream validators (per-type processors) confirm
// candidates by checking full key structure and minimum length.
func scanForKeyDiscriminants(raw []byte) []keyScanResult {
	var results []keyScanResult
	for i := 0; i+4 <= len(raw); i += 4 {
		v := binary.BigEndian.Uint32(raw[i : i+4])
		switch v {
		case 2, 7, 8:
			results = append(results, keyScanResult{Offset: i, Discriminant: v})
		}
	}
	return results
}

// classifyDiscriminant maps an XDR discriminant to a change entry type.
func classifyDiscriminant(d uint32) (entryType string, ok bool) {
	switch d {
	case 2:
		return "contract_data", true
	case 7:
		return "contract_code", true
	case 8:
		return "ttl", true
	default:
		return "", false
	}
}

// minKeyLength returns the minimum plausible XDR length for each entry type,
// used to skip scan hits that are too short to be real keys.
func minKeyLength(entryType string) int {
	switch entryType {
	case "contract_data":
		return 16
	case "contract_code":
		return 40
	case "ttl":
		return 36
	default:
		return 0
	}
}
