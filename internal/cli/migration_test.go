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

func TestLegacyReviewAssignments(t *testing.T) {
	for _, v := range []string{"0.0.3", "v0.0.4", "0.0.5", "0.0.6", "0.0.7"} {
		app := App{cfg: config.Config{FactoryVersion: v, Rules: map[string]config.Rule{"plan-compliance": {Type: config.Skill}, "ordinary": {Type: config.Skill}}}}
		want := "independent"
		if v == "0.0.3" || v == "0.0.7" {
			want = "implementer"
		}
		if got := app.reviewer("plan-compliance"); got != want || app.reviewer("ordinary") != "implementer" {
			t.Fatal(v, got)
		}
	}
}
