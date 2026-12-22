package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestSkillsUpgrade(t *testing.T) {
	names := []string{
		"aif-create-feature", "aif-investigate", "aif-implement", "aif-integrate", "aif-review",
		"aif-create-rule", "aif-create-review", "aif-suggest-rules", "aif-learn", "aif-audit-docs", "aif-migrate", "aif-reviewer",
	}
	p := fixture(t)
	const manifest = "aif/.skills.yaml"
	managed := map[string]string{}
	if err := yaml.Unmarshal(read(filepath.Join(p.dir, manifest)), &managed); err != nil {
		t.Fatal(err)
	}
	// Model a pre-upgrade project with one user customization.
	for _, client := range []string{".agents", ".claude"} {
		for _, skill := range names {
			path := client + "/skills/" + skill + "/SKILL.md"
			data := read(filepath.Join(p.dir, path))
			if managed[path] != hash(data) {
				t.Fatalf("unmanaged template %s", path)
			}
			switch skill {
			case "aif-suggest-rules", "aif-learn":
				if err := os.Remove(filepath.Join(p.dir, path)); err != nil {
					t.Fatal(err)
				}
				delete(managed, path)
			default:
				old := "legacy " + skill
				managed[path] = hash([]byte(old))
				if client == ".claude" && skill == "aif-create-review" {
					old = "local customization"
				}
				p.put(path, old)
			}
		}
	}
	p.put(manifest, string(yamlBytes(managed)))
	p.commit()
	p.cli("update", "--agent", "both", "--dry-run")
	if s := p.run(true, "git", "status", "--porcelain"); s != "" {
		t.Fatal(s)
	}
	p.cli("update", "--agent", "both")
	const custom = ".claude/skills/aif-create-review/SKILL.md"
	if string(read(filepath.Join(p.dir, custom))) != "local customization" {
		t.Fatal("overwrote a local edit")
	}
	for _, client := range []string{".agents", ".claude"} {
		for _, name := range names {
			path := client + "/skills/" + name + "/SKILL.md"
			if path == custom {
				continue
			}
			expected, err := os.ReadFile(filepath.Join("..", "..", "skills", name, "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			got := string(read(filepath.Join(p.dir, path)))
			if got != string(expected) {
				t.Fatalf("wrong content at %s", path)
			}
			parts := strings.SplitN(got, "---\n", 3)
			var header struct{ Name, Description string }
			if len(parts) != 3 || yaml.Unmarshal([]byte(parts[1]), &header) != nil || header.Name != name || header.Description == "" || strings.TrimSpace(parts[2]) == "" {
				t.Fatalf("invalid skill %s", path)
			}
		}
	}
	p.commit()
	p.cli("update", "--agent", "both")
	if s := p.run(true, "git", "status", "--porcelain"); s != "" {
		t.Fatalf("repeat update changed files: %s", s)
	}
}

func TestSkillsUpgradeRename(t *testing.T) {
	p := fixture(t)
	const manifest = "aif/.skills.yaml"
	managed := map[string]string{}
	check(yaml.Unmarshal(read(filepath.Join(p.dir, manifest)), &managed))
	for _, client := range []string{".agents", ".claude"} {
		old := client + "/skills/aif-start/SKILL.md"
		next := client + "/skills/aif-implement/SKILL.md"
		check(os.Remove(filepath.Join(p.dir, next)))
		delete(managed, next)
		managed[old] = hash([]byte("original"))
		if client == ".agents" {
			p.put(old, "original")
		} else {
			p.put(old, "edited")
		}
	}
	p.put(manifest, string(yamlBytes(managed)))
	p.commit()
	if s := p.cli("update", "--agent", "both", "--dry-run"); !strings.Contains(s, "remove .agents/skills/aif-start/SKILL.md") || p.run(true, "git", "status", "--porcelain") != "" {
		t.Fatal(s)
	}
	p.cli("update", "--agent", "both")
	if exists(filepath.Join(p.dir, ".agents/skills/aif-start/SKILL.md")) || string(read(filepath.Join(p.dir, ".claude/skills/aif-start/SKILL.md"))) != "edited" {
		t.Fatal("incorrect migration")
	}
	for _, client := range []string{".agents", ".claude"} {
		body := string(read(filepath.Join(p.dir, client, "skills/aif-implement/SKILL.md")))
		for _, step := range []string{"aif start ID", "aif test unit TASK", "aif finish TASK", "aif test integration PARENT", "aif close PARENT"} {
			_, after, found := strings.Cut(body, step)
			if !found {
				t.Fatalf("missing or out-of-order step %s", step)
			}
			body = after
		}
	}
}

func TestSkillsUpgradeFollowUp(t *testing.T) {
	p, id := reviewedProject(t)
	for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
		body := string(read(filepath.Join(p.dir, name)))
		if !strings.Contains(body, "aif-implement") || !strings.Contains(body, "aif-learn") {
			t.Fatalf("missing follow-up instructions in %s", name)
		}
	}
	p.passReview(id)
	p.cli("close", id)
	task := id + "/T-001"
	p.cli("reopen", task, "--reason", "Missed lint violation")
	p.reject("unit tests", "finish", task)
	path := "aif/features/open/" + id + "/task-001.md"
	p.edit(path, "## Follow-up and prevention", "## Follow-up and prevention\nFixed default. Lint coverage proposed.")
	p.put("example.py", "def example(value=None): pass\n")
	p.cli("test", "unit", task)
	p.cli("finish", task)
	p.reject("integration", "close", id)
	p.cli("test", "integration", id)
	p.passReview(id)
	p.cli("close", id)
	if body := p.cli("context", id, "--full"); !strings.Contains(body, "Lint coverage proposed.") {
		t.Fatal(body)
	}
}
