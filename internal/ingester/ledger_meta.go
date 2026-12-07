package ingester

import (
	"encoding/binary"
	"fmt"
)

// ledgerCloseMetaVersion detects the LedgerCloseMeta version from raw XDR.
// Version 0/1 uses LedgerCloseMeta framing; version 2 (introduced with
// Protocol 23 / CAP-66) adds eviction and hot-archive fields.
func ledgerCloseMetaVersion(raw []byte) (int, error) {
	if len(raw) < 4 {
		return 0, fmt.Errorf("ingester: ledger meta too short (%d bytes)", len(raw))
	}
	version := int(binary.BigEndian.Uint32(raw[0:4]))
	if version < 0 || version > 2 {
		return 0, fmt.Errorf("ingester: unknown ledger meta version %d", version)
	}
	return version, nil
}

// SupportsEvictions reports whether the given ledger meta version includes
// the evictedKeys list (version 2+, introduced with Protocol 23 / CAP-66).
func SupportsEvictions(version int) bool {
	return version >= 2
}

// SupportsRestores reports whether the given ledger meta version records
// LEDGER_ENTRY_RESTORE changes (version 2+, CAP-66).
func SupportsRestores(version int) bool {
	return version >= 2
}

// ledgerHeaderInfo extracts basic ledger header info from the raw meta XDR.
// The LedgerHeader starts at a fixed offset after the version discriminant.
type ledgerHeaderInfo struct {
	// LedgerSeq is the ledger sequence number.
	LedgerSeq uint32
	// ProtocolVersion is the protocol version of the ledger.
	ProtocolVersion uint32
}

// parseLedgerHeader extracts the ledger sequence and protocol version from
// the LedgerHeader embedded in the LedgerCloseMeta XDR.
//
// XDR layout of LedgerCloseMeta (v0/v1):
//   version (4 bytes)
//   LedgerHeader header — which starts with:
//     LedgerSeq (4 bytes at a fixed offset, via the inner ext+scp fields)
//
// Because the full LedgerHeader is deeply nested, we scan for the ledger
// sequence heuristically: it follows the SCP value hash and is the first
// uint32 in the header body. A full SDK-based parser replaces this in M1.
func parseLedgerHeader(raw []byte) (*ledgerHeaderInfo, error) {
	if len(raw) < 100 {
		return nil, fmt.Errorf("ingester: ledger header too short (%d bytes)", len(raw))
	}

	// Heuristic: the ledger sequence appears near the start of the header
	// body. We use a placeholder scan here; the SDK-based parser (planned)
	// provides exact offsets.
	seq := binary.BigEndian.Uint32(raw[96:100])
	return &ledgerHeaderInfo{
		LedgerSeq:       seq,
		ProtocolVersion: 0, // filled by SDK parser
	}, nil
}

// IsProtocol23Plus reports whether the protocol version supports
// automatic restoration (CAP-66) and evictedKeys.
func IsProtocol23Plus(protocolVersion uint32) bool {
	return protocolVersion >= 23
}
