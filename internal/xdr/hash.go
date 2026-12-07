package xdr

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// HashBytes returns the SHA-256 hash of raw bytes as a 32-byte array.
// This is the same hash function Stellar core uses for TTL entry key hashes.
func HashBytes(data []byte) [32]byte {
	return sha256.Sum256(data)
}

// HashBytesSlice returns the SHA-256 hash of raw bytes as a byte slice.
func HashBytesSlice(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}

// HashEqual reports whether two 32-byte hashes are equal.
func HashEqual(a, b [32]byte) bool {
	return a == b
}

// HashToHex converts a 32-byte hash to its lowercase hex representation.
func HashToHex(h [32]byte) string {
	return hex.EncodeToString(h[:])
}

// HashFromHex parses a 64-character hex string into a 32-byte hash.
func HashFromHex(s string) ([32]byte, error) {
	b, err := hex.DecodeString(s)
	if err != nil {
		return [32]byte{}, fmt.Errorf("xdr: decode hex hash: %w", err)
	}
	if len(b) != 32 {
		return [32]byte{}, fmt.Errorf("xdr: hex hash must be 32 bytes, got %d", len(b))
	}
	var out [32]byte
	copy(out[:], b)
	return out, nil
}

// HashFromSlice converts a byte slice to a 32-byte array, returning an error
// if the slice is not exactly 32 bytes.
func HashFromSlice(b []byte) ([32]byte, error) {
	if len(b) != 32 {
		return [32]byte{}, fmt.Errorf("xdr: hash slice must be 32 bytes, got %d", len(b))
	}
	var out [32]byte
	copy(out[:], b)
	return out, nil
}
