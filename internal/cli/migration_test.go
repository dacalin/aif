package cli

import (
	"testing"

	"ai-factory/internal/config"
	"ai-factory/migrations"
	"ai-factory/templates"
)

func TestUpgradePreservesGates(t *testing.T) {
	for _, tc := range []struct {
		version          string
		planning, review bool
	}{
		{"", false, false}, {"0.0.2", false, false}, {"0.0.3", true, false}, {"0.0.4", true, true}, {"v0.0.4", true, true}, {migrations.Current, true, true},
	} {
		app := App{cfg: config.Config{FactoryVersion: tc.version}}
		if app.planning() != tc.planning || app.independentReview() != tc.review {
			t.Errorf("wrong gates for %q", tc.version)
		}
	}
}

func TestScaffoldVersionMatchesEmbeddedTarget(t *testing.T) {
	cfg, err := config.Parse([]byte(templates.Text("config.yaml")))
	if err != nil || cfg.FactoryVersion != migrations.Current {
		t.Fatalf("version %s, want %s: %v", cfg.FactoryVersion, migrations.Current, err)
	}
}
