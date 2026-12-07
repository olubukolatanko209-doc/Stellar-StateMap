// Package xdr provides helpers for working with Stellar XDR types relevant to
// Soroban contract storage: LedgerKey hashing, entry-type classification, and
// durability extraction.
package xdr

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"

	xdr "github.com/stellar/go-xdr/xdr3"
)

// EntryType classifies a ledger entry as contract data or contract code.
type EntryType string

const (
	EntryTypeContractData EntryType = "contract_data"
	EntryTypeContractCode EntryType = "contract_code"
)

// Durability mirrors the Soroban storage durability enum.
type Durability string

const (
	DurabilityPersistent Durability = "persistent"
	DurabilityTemporary  Durability = "temporary"
	DurabilityInstance   Durability = "instance"
)

// EntryState tracks the lifecycle state of a storage entry.
type EntryState string

const (
	EntryStateLive     EntryState = "live"
	EntryStateArchived EntryState = "archived"
	EntryStateDeleted  EntryState = "deleted"
)

// EventType names the lifecycle events recorded in entry_events.
type EventType string

const (
	EventCreated     EventType = "created"
	EventUpdated     EventType = "updated"
	EventTTLExtended EventType = "ttl_extended"
	EventEvicted     EventType = "evicted"
	EventRestored    EventType = "restored"
	EventDeleted     EventType = "deleted"
)

// LedgerKeyHash computes the SHA-256 hash of a base64-encoded XDR LedgerKey,
// matching the hash Stellar core uses to index TTL entries.
//
// The input is a base64-encoded XDR-serialised LedgerKey (as returned by RPC).
// The output is the raw 32-byte hash.
func LedgerKeyHash(keyB64 string) ([32]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return [32]byte{}, fmt.Errorf("xdr: base64 decode ledger key: %w", err)
	}
	return sha256.Sum256(raw), nil
}

// LedgerKeyHashHex returns the hex-encoded SHA-256 hash of the base64 XDR key.
func LedgerKeyHashHex(keyB64 string) (string, error) {
	h, err := LedgerKeyHash(keyB64)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h), nil
}

// LedgerKeyHashFromBytes computes the SHA-256 hash of raw XDR bytes.
func LedgerKeyHashFromBytes(raw []byte) [32]byte {
	return sha256.Sum256(raw)
}

// MarshalLedgerKey serialises a LedgerKey to XDR bytes.
// It wraps xdr.Marshal so callers don't need to import go-xdr directly.
func MarshalLedgerKey(v interface{}) ([]byte, error) {
	out, err := xdr.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("xdr: marshal ledger key: %w", err)
	}
	return out, nil
}

// B64ToRaw decodes a base64-encoded XDR blob.
func B64ToRaw(b64 string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("xdr: base64 decode: %w", err)
	}
	return raw, nil
}

// RawToB64 base64-encodes raw XDR bytes.
func RawToB64(raw []byte) string {
	return base64.StdEncoding.EncodeToString(raw)
}
