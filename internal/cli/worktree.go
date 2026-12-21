package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"ai-factory/internal/documents"
	"ai-factory/internal/worktree"
)

func (app *App) addTree(id, ref string, carryPlan bool) string {
	root, e := git(".", "rev-parse", "--show-toplevel")
	check(e)
	dir := filepath.Join(filepath.Dir(root), id)
	if exists(dir) {
		fail("path exists: %s", dir)
	}
	commit, e := git(".", "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if e != nil {
		fail("cannot resolve base %s", ref)
	}
	if _, e := git(".", "show", commit+":aif/config.yaml"); e != nil {
		fail("base %s must include committed aif/config.yaml", ref)
	}
	if carryPlan {
		app.checkPlanBase(id, commit)
	}
	c := exec.Command("git", "worktree", "add", "--quiet", "-b", id, dir, commit)
	if out, e := c.CombinedOutput(); e != nil {
		fail("git worktree add: %s", strings.TrimSpace(string(out)))
	}
	return dir
}

// Keep the initial document fingerprints outside the checkout. The dashboard can
// then recognize an unchanged planning copy without hiding subsequent edits.
type handoff struct {
	Source string
	Hashes map[string]string
}

func handoffPath(dir string) string {
	gd, e := git(dir, "rev-parse", "--absolute-git-dir")
	check(e)
	return filepath.Join(gd, "aif-handoff.json")
}

func (app *App) startWorktree(id string) {
	key := parent(id)
	if !regexp.MustCompile("^[FI]-[a-z0-9-]+$").MatchString(key) {
		fail("expected a feature, issue or task ID")
	}
	src, e := git(".", "rev-parse", "--show-toplevel")
	check(e)
	dir := ""
	for _, w := range trees() {
		if w.Branch == key {
			dir = w.Path
			break
		}
	}
	fresh := dir == ""
	if fresh {
		dir = app.createPlanTree(id, key)
	} else if app.planning() && app.docs[key] != nil {
		app.requireApprovals(app.docs[key])
	}
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(problem); ok {
				fail("worktree %s: %s", dir, msg)
			}
			panic(r)
		}
	}()
	if dir != src {
		lock := filepath.Join(dir, "aif", ".lock")
		if e := os.Mkdir(lock, 0700); e != nil {
			fail("cannot lock worktree %s: %v", dir, e)
		}
		defer os.Remove(lock)
		if exists(filepath.Join(dir, documents.Journal)) {
			fail("run aif recover inside the target worktree first")
		}
		if fresh {
			app.copyPlan(src, dir, key)
		}
		check(os.Chdir(dir))
		app.loadConfig()
		app.loadRecords("start")
	}
	if app.docs[id] == nil {
		fail("%s is missing from existing worktree %s; no files overwritten", id, dir)
	}
	app.workflow("start", id, "", "")
}

func (app *App) copyPlan(src, dir, key string) {
	h := handoff{Source: src, Hashes: map[string]string{}}
	target := load(dir)
	for id, d := range app.docs {
		if parent(id) != key && d.Work() != key {
			continue
		}
		path := filepath.Join(dir, d.Path)
		if exists(path) && target[id] == nil {
			fail("refusing to overwrite %s", path)
		}
		write(path, read(d.Path))
		h.Hashes[id] = worktree.Digest(d)
	}
	b, e := json.Marshal(h)
	check(e)
	write(handoffPath(dir), b)
}

func handoffs(ws []tree) map[string]map[string]string {
	sources := map[string]map[string]string{}
	for _, w := range ws {
		if !(strings.HasPrefix(w.Branch, "F-") || strings.HasPrefix(w.Branch, "I-")) || !exists(filepath.Join(w.Path, ".git")) {
			continue
		}
		path := handoffPath(w.Path)
		if !exists(path) {
			continue
		}
		var h handoff
		if e := json.Unmarshal(read(path), &h); e != nil {
			fail("%s: %v", path, e)
		}
		if sources[h.Source] == nil {
			sources[h.Source] = map[string]string{}
		}
		for id, sum := range h.Hashes {
			if parent(id) == w.Branch || strings.HasPrefix(id, "ADR-") {
				sources[h.Source][id] = sum
			}
		}
	}
	return sources
}

func (app *App) checkPlanBase(id, commit string) {
	ancestor, e := git(".", "merge-base", "HEAD", commit)
	check(e)
	original, e := worktree.Committed(ancestor)
	check(e)
	target, e := worktree.Committed(commit)
	check(e)
	for key, d := range target {
		if parent(key) != id && d.Work() != id {
			continue
		}
		src := app.docs[key]
		if src == nil || d.Path != src.Path || worktree.Digest(d) != worktree.Digest(src) && worktree.Digest(d) != worktree.Digest(original[key]) {
			fail("base has divergent %s; reconcile before starting", key)
		}
	}
}

func (app *App) createPlanTree(id, key string) string {
	p := app.get(key)
	if (p.Kind != "feature" && p.Kind != "issue") || p.Status == "Done" {
		fail("expected an open feature or issue")
	}
	app.requireApprovals(p)
	target(app.docs, app.get(id), p)
	ref := app.base()
	if ref == "" {
		ref = "HEAD"
	}
	return app.addTree(key, ref, true)
}
