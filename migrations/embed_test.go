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

func TestFollowUpGuide(t *testing.T) {
	guides, err := Pending("0.0.5")
	if err != nil || len(guides) == 0 || guides[0].To != "0.0.6" || guides[0].Breaking {
		t.Fatal(guides, err)
	}
	for _, token := range []string{"AGENTS.md", "CLAUDE.md", "aif-learn", "aif-implement", "aif reopen TASK", "factoryVersion: \"0.0.6\"", "Roll back"} {
		if !strings.Contains(guides[0].Content, token) {
			t.Errorf("missing %s", token)
		}
	}
}

func TestAssignmentMigration(t *testing.T) {
	guides, err := Pending("v0.0.6")
	if err != nil || len(guides) == 0 || guides[0].To != "0.0.7" || !guides[0].Breaking {
		t.Fatal(guides, err)
	}
	for _, part := range []string{"AGENTS.md", "CLAUDE.md", "aif-audit-docs", "aif adr supersede", "aif review PARENT --prepare", "documentation-consistency", "Roll back"} {
		if !strings.Contains(guides[0].Content, part) {
			t.Error(part)
		}
	}
}

func TestBranchGuide(t *testing.T) {
	guides, err := Pending("0.0.7")
	if err != nil || len(guides) == 0 || guides[0].To != "0.0.8" || guides[0].Breaking {
		t.Fatal(err, guides)
	}
	for _, part := range []string{"aif branches --pending", "aif status --fetch", "Roll back"} {
		if !strings.Contains(guides[0].Content, part) {
			t.Error(part)
		}
	}
}
