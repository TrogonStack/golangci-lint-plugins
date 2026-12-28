package plugin

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestRuleSettings(t *testing.T) {
	for name, settings := range map[string]map[string]any{
		"logonly": {
			"sibling-packages": []string{"log/slog"},
			"saved-calls":      false,
			"background":       false,
			"zero-context":     false,
			"context-sources":  false,
		},
		"savedonly": {
			"sibling-packages": []string{"log/slog"},
			"sibling-calls":    false,
			"todo":             false,
			"nil-context":      false,
		},
		"spans":    {"discarded-span": true},
		"spansoff": nil,
	} {
		t.Run(name, func(t *testing.T) {
			plugin, err := newPlugin(settings)
			if err != nil {
				t.Fatal(err)
			}
			analyzers, err := plugin.BuildAnalyzers()
			if err != nil {
				t.Fatal(err)
			}
			path, err := filepath.Abs("../testdata")
			if err != nil {
				t.Fatal(err)
			}
			analysistest.Run(t, path, analyzers[0], name)
		})
	}
}

func TestRejectInvalidSettings(t *testing.T) {
	for _, invalid := range []map[string]any{{"saved-calls": "off"}, {"unknown-rule": true}} {
		if _, err := newPlugin(invalid); err == nil {
			t.Errorf("accepted invalid settings %v", invalid)
		}
	}
}
