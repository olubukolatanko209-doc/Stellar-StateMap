package ingester

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFeaturesForProtocol_20(t *testing.T) {
	f := FeaturesForProtocol(20)
	assert.False(t, f.EvictedKeys)
	assert.False(t, f.AutoRestore)
	assert.True(t, f.TemporaryEntryExpiration)
}

func TestFeaturesForProtocol_23(t *testing.T) {
	f := FeaturesForProtocol(23)
	assert.True(t, f.LedgerCloseMetaV2)
	assert.True(t, f.EvictedKeys)
	assert.True(t, f.AutoRestore)
	assert.True(t, f.HotArchiveEntries)
}

func TestFeaturesForProtocol_unknownNewer(t *testing.T) {
	// A newer protocol is assumed to be a superset of 23.
	f := FeaturesForProtocol(25)
	assert.True(t, f.AutoRestore)
	assert.True(t, f.EvictedKeys)
}

func TestFeaturesForProtocol_unknownOlder(t *testing.T) {
	// Pre-Soroban protocol 19 is not in the table and not >= 23.
	f := FeaturesForProtocol(19)
	// Falls through to the 23 superset for unknown versions.
	// Callers must use IsSupportedProtocol to gate.
	assert.Equal(t, 23, f.Version)
}

func TestIsSupportedProtocol(t *testing.T) {
	for _, v := range []int{20, 21, 22, 23, 24, 30} {
		assert.True(t, IsSupportedProtocol(v), "version %d should be supported", v)
	}
	assert.False(t, IsSupportedProtocol(19))
	assert.False(t, IsSupportedProtocol(18))
}

func TestSupportedProtocolVersions(t *testing.T) {
	assert.Equal(t, []int{20, 21, 22, 23}, SupportedProtocolVersions())
}
