package processor

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFixturesLoad walks the fixtures directory and verifies every .b64
// file contains a single decodable base64 line. This guards against
// accidentally committing malformed fixtures.
func TestFixturesLoad(t *testing.T) {
	if _, err := os.Stat("../../../fixtures"); err != nil {
		t.Skip("fixtures directory not found (run from package dir)")
	}

	entries, err := os.ReadDir("../../../fixtures")
	require.NoError(t, err)

	found := false
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".b64") {
			continue
		}
		found = true

		raw, err := os.ReadFile("../../../fixtures/" + e.Name())
		require.NoError(t, err, e.Name())

		content := strings.TrimSpace(string(raw))
		require.NotEmpty(t, content, "fixture %s is empty", e.Name())

		decoded, err := base64.StdEncoding.DecodeString(content)
		require.NoError(t, err, "fixture %s is not valid base64", e.Name())
		assert.NotEmpty(t, decoded, "fixture %s decodes to empty bytes", e.Name())
	}
	if !found {
		t.Log("no fixtures recorded yet — see fixtures/README.md")
	}
}
