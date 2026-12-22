package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ai-factory/internal/workflow"
	"gopkg.in/yaml.v3"
)

func TestADRReplacement(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "Old scope"))[0]
	old := strings.Fields(p.cli("adr", "add", id, "Original design"))[0]
	p.cli("approve", old, "--by", "Tester", "--ref", "PR1")
	p.cli("task", "add", id, "Work")
	p.approvePlan(id, old)
	p.cli("start", id)
	p.cli("test", "unit", id+"/T-001")
	p.cli("finish", id+"/T-001")
	p.edit("aif/features/open/"+id+"/plan.md", "[ ]", "[x]")
	p.edit("aif/architecture.md", "# Architecture", "# Architecture\n[Original](adr/"+old+".md)")
	p.cli("test", "integration", id)
	p.passReview(id)
	p.cli("close", id)
	nextID := strings.Fields(p.cli("new", "feature", "New scope"))[0]
	next := strings.Fields(p.cli("adr", "add", nextID, "New design"))[0]
	p.reject("accepted ADRs", "adr", "supersede", old, "--by", next)
	p.cli("approve", next, "--by", "Tester", "--ref", "PR2")
	p.reject("itself", "adr", "supersede", next, "--by", next)
	p.cli("adr", "supersede", old, "--by", next)
	p.cli("validate")
	p.reject("superseded", "approve", old, "--by", "Tester", "--ref", "PR3")
	if current := p.cli("context"); strings.Contains(current, "### "+old) || !strings.Contains(current, "Supersedes "+old) {
		t.Fatal(current)
	}
	if historical := p.cli("context", old); !strings.Contains(historical, "Superseded by "+next) || !strings.Contains(historical, "## Alternatives") {
		t.Fatal(historical)
	}
	p.edit("aif/adr/"+old+".md", "SupersededBy: "+next, "SupersededBy: missing")
	p.reject("invalid", "validate")
}

func TestAssignedReviewScope(t *testing.T) {
	p, id := reviewedProject(t)
	const config = "aif/config.yaml"
	p.edit(config, "components: {}", `components:
    billing: {paths: ["billing/**"], rules: [privacy, privacy, local]}
    other: {paths: ["other/**"], rules: [unused]}`)
	for _, name := range []string{"billing", "other"} {
		p.put("aif/components/"+name+"/architecture.md", "---\nname: "+name+"\ndescription: guide\n---\nComponent\n")
	}
	for _, name := range []string{"privacy", "unused", "local"} {
		role := "independent"
		if name == "local" {
			role = "implementer"
		}
		p.edit(config, "\nrules:\n", "\nrules:\n    "+name+": {type: skill, reviewer: "+role+", source: "+name+".md, required: false, events: [before_close]}\n")
		p.put(name+".md", "---\nname: "+name+"\ndescription: review\n---\nCheck\n")
	}
	p.edit("aif/features/open/"+id+"/task-001.md", "Components: []", "Components: [billing]")
	p.put("billing/handler.go", "package billing")
	p.cli("validate")
	p.cli("test", "integration", id)
	var prep struct{ Rules []string }
	if err := json.Unmarshal([]byte(p.cli("review", id, "--prepare")), &prep); err != nil || !slices.Equal(prep.Rules, append(workflow.DefaultReviews(), "privacy")) {
		t.Fatal(prep, err)
	}
	p.reject("independent review", "review", id, "privacy", "--verdict", "pass", "--evidence", "self")
	p.cli("review", id, "local", "--verdict", "pass", "--evidence", "local test")
	file := p.report(id, "pass")
	var report workflow.ReviewReport
	check(json.Unmarshal(read(file), &report))
	last := len(report.Results) - 1
	full := report.Results
	report.Results = full[:last]
	write(file, encodeReport(t, report))
	p.reject("expected 5", "review", id, "--report", file)
	report.Results = full
	report.Results[last].Verdict = "pending"
	write(file, encodeReport(t, report))
	p.cli("review", id, "--report", file)
	p.cli("close", id)
}

func encodeReport(t *testing.T, r workflow.ReviewReport) []byte {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDocumentationFreshness(t *testing.T) {
	p, id := reviewedProject(t)
	report := p.report(id, "pass")
	p.put("aif/overview.md", "Updated overview")
	p.reject("stale review", "review", id, "--report", report)
	p.passReview(id)
	path := "aif/components/billing/architecture.md"
	p.put(path, "New component")
	p.reject("stale review", "close", id)
	p.reject("pending review", "check", "--event", "before_close", "--task", id)
	p.cli("test", "integration", id)
	p.passReview(id)
	p.cli("close", id)
}

func TestLegacyThreeCheckReview(t *testing.T) {
	p, id := reviewedProject(t)
	const config = "aif/config.yaml"
	var legacy map[string]any
	check(yaml.Unmarshal(read(filepath.Join(p.dir, config)), &legacy))
	legacy["factoryVersion"] = "0.0.6"
	legacy["global"] = workflow.ReviewRules()
	rules := legacy["rules"].(map[string]any)
	delete(rules, "documentation-consistency")
	for _, rule := range rules {
		delete(rule.(map[string]any), "reviewer")
	}
	p.put(config, string(yamlBytes(legacy)))
	p.cli("validate")
	p.cli("test", "integration", id)
	var prep struct{ Rules []string }
	if err := json.Unmarshal([]byte(p.cli("review", id, "--prepare")), &prep); err != nil || !slices.Equal(prep.Rules, workflow.ReviewRules()) {
		t.Fatal(prep, err)
	}
	p.passReview(id)
	p.cli("close", id)
}

func TestADRUsage(t *testing.T) {
	p := fixture(t)
	p.reject("expected adr", "adr")
	if raw := p.run(false, "aif", "adr", "--json"); !json.Valid([]byte(raw)) || !strings.Contains(raw, "expected adr") {
		t.Fatal(raw)
	}
	p.reject("expected adr supersede", "adr", "supersede", "ADR-old")
}

func TestClosureRechecksDocumentation(t *testing.T) {
	p, id := reviewedProject(t)
	// A successful external check may still modify a file outside the source snapshot.
	p.put("aif/overview.md", "")
	p.edit("aif/config.yaml", "\nglobal:\n", "\nglobal:\n    - rewrite\n")
	p.edit("aif/config.yaml", "\nrules:\n", "\nrules:\n    rewrite: {type: command, argv: [git, config, --file, aif/overview.md, demo.changed, yes], required: true, events: [before_close]}\n")
	p.put("aif/rules/rewrite/RULE.md", "---\nname: rewrite\ndescription: test command\n---\n")
	p.cli("test", "integration", id)
	p.passReview(id)
	p.reject("stale review", "close", id)
	if !exists(filepath.Join(p.dir, "aif/features/open", id, "plan.md")) || !strings.Contains(string(read(filepath.Join(p.dir, "aif/overview.md"))), "changed") {
		t.Fatal("expected updated overview and open parent")
	}
}
