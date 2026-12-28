package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ai-factory/internal/workflow"
	"ai-factory/migrations"
)

func TestReviewerMigration(t *testing.T) {
	p := fixture(t)
	p.put("aif/config.yaml", "version: 1\nfactoryVersion: 0.0.3\ngit: {base: dev}\n")
	const rubric = "aif/rules/plan-compliance/SKILL.md"
	if err := os.Remove(filepath.Join(p.dir, rubric)); err != nil {
		t.Fatal(err)
	}
	const custom = ".agents/skills/aif-reviewer/SKILL.md"
	p.put(custom, "custom host policy")
	for _, file := range []string{"AGENTS.md", "CLAUDE.md"} {
		p.put(file, "local instructions")
	}
	p.cli("update", "--agent", "both", "--dry-run")
	if exists(filepath.Join(p.dir, rubric)) {
		t.Fatal("preview modified project")
	}
	p.cli("update", "--agent", "both")
	for file, want := range map[string]string{custom: "custom host policy", "AGENTS.md": "local instructions", "CLAUDE.md": "local instructions"} {
		if string(read(filepath.Join(p.dir, file))) != want {
			t.Fatalf("overwrote %s", file)
		}
	}
	if !exists(filepath.Join(p.dir, rubric)) {
		t.Fatal("missing reviewer rubric")
	}
	for _, version := range []string{"0.0.4", "0.0.5"} {
		var result struct{ Pending []migrations.Guide }
		if err := json.Unmarshal([]byte(p.cli("migrations", "--json")), &result); err != nil || len(result.Pending) == 0 || result.Pending[0].To != version {
			t.Fatal(result, err)
		}
		_, block, ok := strings.Cut(result.Pending[0].Content, "```yaml\n")
		config, _, closed := strings.Cut(block, "```")
		if !ok || !closed {
			t.Fatal("missing copyable configuration")
		}
		p.put("aif/config.yaml", "version: 1\ngit: {base: dev}\n"+config)
		p.cli("validate")
		selected := p.cli("check", "--event", "before_close", "--explain")
		for _, rule := range workflow.ReviewRules() {
			if !strings.Contains(selected, rule) {
				t.Fatal(selected)
			}
		}
		p.reject("PENDING", "check", "--rule", "unit-test-quality")
		p.edit("aif/config.yaml", "reviewMaxRounds: 7", "reviewMaxRounds: 0")
		p.reject("reviewMaxRounds", "validate")
		p.edit("aif/config.yaml", "reviewMaxRounds: 0", "reviewMaxRounds: 7")
	}
	if guide := p.cli("migrations"); !strings.Contains(guide, "aif-learn") {
		t.Fatal(guide)
	}
	p.edit("aif/config.yaml", "0.0.5", "0.0.6")
	var last struct{ Pending []migrations.Guide }
	if err := json.Unmarshal([]byte(p.cli("migrations", "--json")), &last); err != nil || len(last.Pending) != 2 || last.Pending[0].To != "0.0.7" {
		t.Fatal(last, err)
	}
	_, block, ok := strings.Cut(last.Pending[0].Content, "```yaml\n")
	cfg, _, end := strings.Cut(block, "```")
	if !ok || !end {
		t.Fatal("missing reviewer configuration")
	}
	p.put("aif/config.yaml", "version: 1\ngit: {base: dev}\n"+cfg)
	p.cli("validate")
	p.edit("aif/config.yaml", "0.0.7", "0.0.8")
	if got := p.cli("migrations"); !strings.Contains(got, "0 pending migrations") {
		t.Fatal(got)
	}
}
