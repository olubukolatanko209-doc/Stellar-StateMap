package exporter

import (
	"fmt"
	"strings"
)

// CodeEntrySet tracks the WASM code entries referenced by a contract's
// inventory, so exports can include code keys alongside data keys.
// Code entries also have TTLs and need extension just like data entries.
type CodeEntrySet struct {
	// ByHash maps wasm hash → key XDR (base64).
	ByHash map[string]string
	// Keys lists all code entry keys in insertion order.
	Keys []string
}

// NewCodeEntrySet creates an empty set.
func NewCodeEntrySet() *CodeEntrySet {
	return &CodeEntrySet{ByHash: make(map[string]string)}
}

// Add records a code entry key with its WASM hash.
func (s *CodeEntrySet) Add(wasmHashB64, keyB64 string) {
	if wasmHashB64 == "" {
		return
	}
	if _, exists := s.ByHash[wasmHashB64]; !exists {
		s.Keys = append(s.Keys, keyB64)
	}
	s.ByHash[wasmHashB64] = keyB64
}

// Count returns the number of distinct code entries.
func (s *CodeEntrySet) Count() int { return len(s.ByHash) }

// Has reports whether the given WASM hash is tracked.
func (s *CodeEntrySet) Has(wasmHashB64 string) bool {
	_, ok := s.ByHash[wasmHashB64]
	return ok
}

// FormatAsXDRList renders the code keys as newline-separated base64 XDR,
// appendable to a keys-xdr export.
func (s *CodeEntrySet) FormatAsXDRList() string {
	var b strings.Builder
	for _, k := range s.Keys {
		fmt.Fprintln(&b, k)
	}
	return b.String()
}
