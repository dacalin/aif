package migrations

import (
	"strings"
	"testing"
)

func TestMigrationChain(t *testing.T) {
	for _, v := range []string{"", "0.0.1", "v0.0.1"} {
		guides, err := Pending(v)
		if err != nil || len(guides) == 0 || guides[0].From != "0.0.1" || guides[len(guides)-1].To != Current || !strings.Contains(guides[0].Content, "RULE.md") {
			t.Fatalf("%v %v", guides, err)
		}
	}
	if guides, err := Pending(Current); err != nil || len(guides) != 0 {
		t.Fatal(guides, err)
	}
	if _, err := Pending("99.0.0"); err == nil {
		t.Fatal("unsupported version")
	}
}

func TestReviewerMigrationEntryPoints(t *testing.T) {
	for _, start := range []string{"0.0.3", "v0.0.4"} {
		guides, err := Pending(start)
		if err != nil {
			t.Fatal(err)
		}
		expected := Version(start)
		for _, g := range guides {
			if g.From != expected {
				t.Fatalf("expected guide from %s, got %s", expected, g.From)
			}
			expected = g.To
			if g.To != "0.0.4" && g.To != "0.0.5" {
				continue
			}
			if g.Breaking != (g.To == "0.0.4") {
				t.Fatalf("incorrect breaking flag for %s", g.To)
			}
			for _, token := range []string{"AGENTS.md", "CLAUDE.md", "aif update --agent both --dry-run", "aif review PARENT --prepare", "aif review PARENT --report", "Pending Review", "Changes Requested", "reviews/review-001.md", "aif check --event before_close --explain", "aif check --rule unit-test-quality", "Roll back"} {
				if !strings.Contains(g.Content, token) {
					t.Errorf("%s missing %s", g.To, token)
				}
			}
			if g.To == "0.0.5" {
				break
			}
		}
		if expected != "0.0.5" {
			t.Errorf("incomplete guide chain from %s", start)
		}
	}
}
