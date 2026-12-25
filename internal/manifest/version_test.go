package manifest

import (
	"encoding/json"
	"strings"
	"testing"
)

// A version that never changes makes Claude Code report "already at the latest version" for ever.
func TestGeneratedManifestsHaveNoVersion(t *testing.T) {
	for name, v := range map[string]any{
		"marketplace.json": BuildMarketplace(testMeta, sampleSkills()),
		"plugin.json":      BuildPluginManifest(sampleSkills()[0]),
	} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), `"version"`) {
			t.Errorf("%s contains a version: %s", name, b)
		}
	}
}
