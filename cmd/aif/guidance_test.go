package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuidance(t *testing.T) {
	p := fixture(t)
	p.put("aif/config.yaml", `version: 1
factoryVersion: 0.0.2
global: [lint]
rules:
  lint: {type: command, argv: [missing-linter, --max=15], required: true, events: [ci]}
  review: {type: skill, source: rubric.md, required: true, events: [task_finish]}
  imports: {type: go, package: ./aif/rules/imports, events: [task_finish]}
components:
  ui: {rules: [lint, review]}
  api: {rules: [imports]}
`)
	p.reject("architecture.md", "validate")
	guide := func(name string) string {
		return "---\nname: " + name + "\ndescription: Summary of " + name + "\n---\nFull content for " + name + "\n"
	}
	for _, name := range []string{"ui", "api"} {
		p.put("aif/components/"+name+"/architecture.md", guide(name))
	}
	p.put("rubric.md", guide("review"))
	p.put("aif/rules/imports/RULE.md", guide("imports"))
	p.reject("lint/RULE.md", "validate")
	p.put("aif/rules/lint/RULE.md", guide("wrong"))
	p.reject("expected name", "validate")
	p.put("aif/rules/lint/RULE.md", guide("lint"))
	p.cli("validate")
	summary := p.cli("context")
	checkDocuments(t, summary, `path="aif/overview.md" type="overview" mode="full"`, `type="architecture" mode="summary"`, `type="rule" mode="summary"`, `type="skill" mode="summary"`, "</document>\n\n- Required:")
	for _, s := range []string{"# Project context", "Summary of ui", "Summary of api", "Summary of lint", "--max=15", "Summary of review", "Summary of imports"} {
		if !strings.Contains(summary, s) {
			t.Fatalf("missing %s: %s", s, summary)
		}
	}
	if strings.Contains(summary, "Full content") {
		t.Fatal(summary)
	}
	scoped := p.cli("context", "--component", "ui", "--full")
	checkDocuments(t, scoped, `type="skill" mode="full"`, `type="architecture" mode="full"`)
	checkDocuments(t, p.cli("context", "--rule", "imports"), `type="rule" mode="full"`)
	if !strings.Contains(scoped, "Full content for review") || strings.Contains(scoped, "Full content for api") || strings.Count(scoped, "Full content for lint") != 1 {
		t.Fatal(scoped)
	}
	if detail := p.cli("context", "--rule", "imports"); !strings.Contains(detail, "Full content for imports") || strings.Contains(detail, "Summary of lint") {
		t.Fatal(detail)
	}
	p.reject("undefined component", "context", "--component", "missing")
	id := strings.Fields(p.cli("new", "feature", "View", "--components", "ui"))[0]
	p.cli("task", "add", id, "Draw")
	var ctx struct {
		Item  Doc
		Rules []struct {
			Name string
			Argv []string
		}
		Documentation []string
		Bodies        map[string]string
	}
	checkDocuments(t, p.cli("context", id), `type="feature" mode="full"`, `type="task" mode="summary"`)
	checkDocuments(t, p.cli("context", id+"/T-001"), `type="task" mode="full"`)
	raw := p.cli("context", id+"/T-001", "--json")
	if strings.Contains(raw, "document path=") {
		t.Fatal(raw)
	}
	if err := json.Unmarshal([]byte(raw), &ctx); err != nil || ctx.Item.ID != id+"/T-001" || len(ctx.Rules) != 2 || len(ctx.Documentation) == 0 || !strings.Contains(ctx.Bodies[id], "## Goal") || !strings.Contains(ctx.Bodies[ctx.Item.ID], "## Unit tests") {
		t.Fatal(raw)
	}
	p.put("rubric.md", "---\nname: review\ndescription: check\n---\n")
	p.reject("empty skill rubric", "validate")
}

func TestMigrateLegacy(t *testing.T) {
	p := fixture(t)
	p.put("aif/config.yaml", "version: 1\n")
	p.put("aif/rules.md", "Local convention")
	p.put("aif/architecture.md", "Old architecture")
	if err := os.Remove(filepath.Join(p.dir, "aif/components/TEMPLATE.md")); err != nil {
		t.Fatal(err)
	}
	p.put(".agents/skills/aif-implement/SKILL.md", "custom implementation")
	p.cli("update")
	legacy := p.cli("context")
	if !strings.Contains(legacy, "Local convention") || !strings.Contains(legacy, "Old architecture") {
		t.Fatal(legacy)
	}
	var result struct{ Pending []struct{ Content string } }
	if err := json.Unmarshal([]byte(p.cli("migrations", "--json")), &result); err != nil || len(result.Pending) != 6 || !strings.Contains(result.Pending[0].Content, "RULE.md") {
		t.Fatal(result, err)
	}
	if string(read(filepath.Join(p.dir, ".agents/skills/aif-implement/SKILL.md"))) != "custom implementation" || !exists(filepath.Join(p.dir, "aif/components/TEMPLATE.md")) {
		t.Fatal("unsafe update")
	}
	p.put("aif/architecture.md", "---\nname: architecture\ndescription: local\n---\nOld architecture")
	p.put("aif/config.yaml", "version: 1\nfactoryVersion: 0.0.3\n")
	p.cli("validate")
	if s := p.cli("migrations"); !strings.Contains(s, "4 pending") {
		t.Fatal(s)
	}
}

func TestPlanGate(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "Guidance"))[0]
	task := id + "/T-001"
	p.cli("task", "add", id, "Render")
	p.reject("architecture impact", "approve", id, "--by", "Tester", "--ref", "PR")
	adr := strings.Fields(p.cli("adr", "add", id, "Choice"))[0]
	p.reject("human approval", "approve", id, "--by", "Tester", "--ref", "PR")
	p.cli("approve", adr, "--by", "Tester", "--ref", "ADR-PR")
	accepted := p.cli("context")
	checkDocuments(t, accepted, `type="adr" mode="summary"`)
	if strings.Contains(accepted, "Human approval missing or stale") {
		t.Fatal(accepted)
	}
	path := "aif/features/open/" + id + "/plan.md"
	p.edit(path, "## Architecture impact", "## Architecture impact\n"+adr)
	p.reject("plan approval", "start", id, "--worktree")
	p.cli("plan", "submit", id)
	p.cli("approve", id, "--by", "Tester", "--ref", "PR")
	p.cli("start", id)
	p.edit(path, "## Goal", "## Goal\nScope change")
	p.reject("stale plan", "test", "unit", task)
	p.reject("stale plan", "validate")
	p.cli("plan", "submit", id)
	p.cli("approve", id, "--by", "Tester", "--ref", "PR-2")
	p.cli("test", "unit", task)
	p.cli("finish", task)
	p.cli("test", "integration", id)
	p.edit(path, "[ ]", "[x]")
	p.edit("aif/architecture.md", "# Architecture", "# Architecture\n"+adr)
	p.reject("link", "close", id)
	p.edit("aif/architecture.md", "\n"+adr+"\n", "\n[Decision](adr/"+adr+".md)\n")
	p.passReview(id)
	p.cli("close", id)
	p.cli("validate")
}

func checkDocuments(t *testing.T, output string, fragments ...string) {
	t.Helper()
	if strings.Count(output, "<document path=") != strings.Count(output, "</document>") {
		t.Fatal(output)
	}
	for _, fragment := range fragments {
		if !strings.Contains(output, fragment) {
			t.Fatalf("missing %q in %s", fragment, output)
		}
	}
}
