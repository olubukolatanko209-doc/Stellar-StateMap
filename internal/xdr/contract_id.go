package xdr

import (
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
)

// contractIDAlphabet is the base32 alphabet used by Stellar StrKey encoding.
// It is RFC 4648 base32 without padding.
const contractIDAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"

// strKeyVersionByte for contract IDs is 0x12 << 3 = 0x90.
const contractStrKeyVersionByte byte = 0x12 << 3

// ContractIDFromStrKey decodes a Stellar StrKey contract address (C... prefix)
// and returns the raw 32-byte contract ID.
func ContractIDFromStrKey(address string) ([32]byte, error) {
	if !strings.HasPrefix(address, "C") {
		return [32]byte{}, fmt.Errorf("xdr: contract address must start with 'C', got %q", address[:1])
	}

	enc := base32.NewEncoding(contractIDAlphabet).WithPadding(base32.NoPadding)
	raw, err := enc.DecodeString(address)
	if err != nil {
		return [32]byte{}, fmt.Errorf("xdr: decode contract strkey: %w", err)
	}

	// StrKey layout: 1 byte version + 32 bytes payload + 2 bytes checksum
	if len(raw) != 35 {
		return [32]byte{}, fmt.Errorf("xdr: contract strkey decoded to %d bytes, expected 35", len(raw))
	}

	// Verify version byte.
	if raw[0] != contractStrKeyVersionByte {
		return [32]byte{}, fmt.Errorf("xdr: wrong strkey version byte: got 0x%02x", raw[0])
	}

	// Verify CRC-16/XModem checksum over bytes 0..32.
	payload := raw[:33]
	expected := crc16(payload)
	got := binary.BigEndian.Uint16(raw[33:35])
	if got != expected {
		return [32]byte{}, fmt.Errorf("xdr: contract strkey checksum mismatch")
	}

	var id [32]byte
	copy(id[:], raw[1:33])
	return id, nil
}

// ContractIDToStrKey encodes a raw 32-byte contract ID as a Stellar StrKey
// contract address (C... prefix).
func ContractIDToStrKey(id [32]byte) string {
	payload := make([]byte, 35)
	payload[0] = contractStrKeyVersionByte
	copy(payload[1:33], id[:])
	csum := crc16(payload[:33])
	binary.BigEndian.PutUint16(payload[33:], csum)

	enc := base32.NewEncoding(contractIDAlphabet).WithPadding(base32.NoPadding)
	return enc.EncodeToString(payload)
}

// crc16 computes a CRC-16/XModem checksum, matching the Stellar StrKey spec.
func crc16(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
