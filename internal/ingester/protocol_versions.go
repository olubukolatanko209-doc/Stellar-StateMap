package ingester

// protocolFeatures documents the ledger metadata capabilities per protocol
// version. Backfill across protocol boundaries needs version-aware parsing;
// this table is the reference for which features each version's
// LedgerCloseMeta supports.
type protocolFeatures struct {
	// Version is the protocol version.
	Version int
	// LedgerCloseMetaV2 reports whether the protocol emits
	// LedgerCloseMetaV2 (evictions, hot archive).
	LedgerCloseMetaV2 bool
	// EvictedKeys reports whether evictedKeys is populated.
	EvictedKeys bool
	// AutoRestore reports CAP-66 automatic restoration.
	AutoRestore bool
	// HotArchiveEntries reports whether the Hot Archive Artifact
	// is written for archived persistent entries.
	HotArchiveEntries bool
	// TemporaryEntryExpiration reports whether temporary entries
	// can have per-entry TTLs extended.
	TemporaryEntryExpiration bool
}

// protocolFeatureTable maps protocol version → features.
// Values reflect the Stellar protocol changelogs:
//   - Protocol 20 (Soroban launch): contract data, TTL entries
//   - Protocol 22: hot archive bucket
//   - Protocol 23 (CAP-66): auto-restore, evictedKeys in close meta
var protocolFeatureTable = map[int]protocolFeatures{
	20: {Version: 20, LedgerCloseMetaV2: false, EvictedKeys: false, AutoRestore: false, HotArchiveEntries: false, TemporaryEntryExpiration: true},
	21: {Version: 21, LedgerCloseMetaV2: false, EvictedKeys: false, AutoRestore: false, HotArchiveEntries: false, TemporaryEntryExpiration: true},
	22: {Version: 22, LedgerCloseMetaV2: true, EvictedKeys: true, AutoRestore: false, HotArchiveEntries: true, TemporaryEntryExpiration: true},
	23: {Version: 23, LedgerCloseMetaV2: true, EvictedKeys: true, AutoRestore: true, HotArchiveEntries: true, TemporaryEntryExpiration: true},
}

// FeaturesForProtocol returns the feature set for a protocol version.
// Unknown (newer) versions are assumed to be a superset of the latest known.
func FeaturesForProtocol(version int) protocolFeatures {
	if f, ok := protocolFeatureTable[version]; ok {
		return f
	}
	// Newer protocol: assume superset of 23.
	return protocolFeatureTable[23]
}

// SupportedProtocolVersions lists the versions StateMap can parse.
func SupportedProtocolVersions() []int {
	return []int{20, 21, 22, 23}
}

// IsSupportedProtocol reports whether the version is in the supported set
// or newer than the latest known version (assumed compatible).
func IsSupportedProtocol(version int) bool {
	if version >= 23 {
		return true
	}
	_, ok := protocolFeatureTable[version]
	return ok
}
