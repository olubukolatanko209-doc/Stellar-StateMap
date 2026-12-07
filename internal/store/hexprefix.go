package store

import "encoding/hex"

// hasHexPrefix reports whether the hex encoding of the hash starts with the
// given prefix (case-insensitive).
func hasHexPrefix(hash []byte, prefix string) bool {
	full := hex.EncodeToString(hash)
	if len(prefix) > len(full) {
		return false
	}
	return equalFold(full[:len(prefix)], prefix)
}

// equalFold compares two strings case-insensitively (ASCII only).
func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
