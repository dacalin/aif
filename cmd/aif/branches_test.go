package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"ai-factory/internal/worktree"
)

func (p project) branches(args ...string) map[string]worktree.Branch {
	p.Helper()
	raw := p.cli(append([]string{"branches", "--json"}, args...)...)
	var v struct{ Branches []worktree.Branch }
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		p.Fatal(raw, err)
	}
	out := map[string]worktree.Branch{}
	for _, b := range v.Branches {
		out[b.Name] = b
	}
	return out
}

func TestBranchInventory(t *testing.T) {
	p := fixture(t)
	p.run(true, "git", "worktree", "add", "-b", "linked", "../linked")
	p.run(true, "git", "worktree", "add", "--detach", "../other")
	p.run(true, "git", "update-ref", "refs/remotes/origin/ghost", "HEAD")
	p.run(true, "git", "switch", "-c", "topic")
	p.put("change", "topic")
	p.commit()
	p.run(true, "git", "switch", "dev")
	all := p.branches()
	if len(all) != 4 || all["(detached)"].Path == "" || all["dev"].Status != "Merged" {
		t.Fatal(all)
	}
	pending := p.branches("--pending")
	if b := pending["topic"]; len(pending) != 1 || b.Path != "" || b.Ahead != 1 || b.Status != "Pending merge" {
		t.Fatal(pending)
	}
	if clean := p.branches("--cleanup"); len(clean) != 1 || clean["linked"].Status != "Cleanup needed" {
		t.Fatal(clean)
	}
	p.run(true, "git", "config", "status.showUntrackedFiles", "no")
	p.put(filepath.Join("..", "linked", "loose"), "dirty")
	if len(p.branches("--cleanup")) != 0 || p.branches("--merged")["linked"].Local != "Dirty" {
		t.Fatal(p.branches())
	}
	if p.branches("--base", "missing")["topic"].Status != "Unknown" {
		t.Fatal("missing base")
	}
	if strings.Contains(p.cli("status", "--current", "--json"), "branches") || !strings.Contains(p.cli("status", "--json"), `"topic"`) {
		t.Fatal("wrong inventory scope")
	}
	p.reject("choose one", "branches", "--merged", "--pending")
	p.reject("interactive", "status", "--fetch")
}

func TestMergePreview(t *testing.T) {
	p := fixture(t)
	for _, name := range []string{"squashed", "conflict", "different"} {
		p.run(true, "git", "switch", "-c", name)
		p.put(name, "change")
		p.commit()
		p.run(true, "git", "switch", "dev")
	}
	p.run(true, "git", "merge", "--squash", "squashed")
	p.put("conflict", "base")
	p.commit()
	head := p.run(true, "git", "rev-parse", "HEAD")
	all := p.branches()
	if all["conflict"].Status != "Conflicts" || all["different"].Status != "Diverged" || all["squashed"].Status != "Possibly merged" {
		t.Fatal(all)
	}
	if len(p.branches("--pending")) != 2 || len(p.branches("--merged")) != 1 {
		t.Fatal(all)
	}
	if head != p.run(true, "git", "rev-parse", "HEAD") || p.run(true, "git", "status", "--porcelain") != "" {
		t.Fatal("preview changed checkout")
	}
	p.run(false, "git", "merge", "conflict")
	if p.branches()["dev"].Status != "Conflicts" {
		t.Fatal("missed unmerged index")
	}
}
