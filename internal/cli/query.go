package cli

import (
	"os"
	"path/filepath"

	gitclient "ai-factory/internal/git"
	reporting "ai-factory/internal/output"
	"ai-factory/internal/worktree"
)

type tree = worktree.Tree

func trees() []tree {
	ws, err := worktree.List()
	if err != nil && gitclient.InRepo(".") {
		check(err)
	}
	return ws
}

func (app *App) query(cmd, id string) {
	if cmd == "context" {
		app.showContext(id)
		return
	}
	base := app.base()
	var ws []tree
	var ref string
	items := app.docs.Sorted()
	if app.opt["current"] == "" && (cmd == "status" || app.opt["all-worktrees"] != "") {
		ws = trees()
		if base != "" {
			ref, _ = git(".", "rev-parse", "--verify", "--end-of-options", base+"^{commit}")
		}
		if len(ws) > 0 {
			view := worktree.View{Base: base, Ref: ref, IncludeMerged: app.opt["include-merged"] != "", Handoffs: handoffs(ws)}
			var err error
			items, err = view.Aggregate(ws)
			check(err)
		}
	}
	filtered := []*Doc{}
	for _, d := range items {
		if app.matchesQuery(d, id) {
			filtered = append(filtered, d)
		}
	}
	if app.opt["json"] != "" {
		output(map[string]any{"version": 1, "base": base, "commit": ref, "worktrees": ws, "items": filtered})
		return
	}
	reporting.Dashboard(os.Stdout, ws, base, ref, app.opt["include-merged"] != "", items, filtered)
}

func (app *App) showContext(id string) {
	d := app.get(id)
	p := app.get(parent(id))
	var related []*Doc
	for _, x := range app.docs.Sorted() {
		if parent(x.ID) == p.ID || x.Work() == p.ID {
			related = append(related, x)
		}
	}
	paths := []string{"aif/overview.md", "aif/architecture.md", "aif/rules.md"}
	for _, c := range d.Components {
		for _, f := range []string{"architecture.md", "rules.md"} {
			path := filepath.Join("aif", "components", c, f)
			if exists(path) {
				paths = append(paths, path)
			}
		}
	}
	output(map[string]any{"item": d, "related": related, "documentation": paths, "config": "aif/config.yaml"})
}

func (app *App) matchesQuery(d *Doc, id string) bool {
	if id != "" && id != d.ID && parent(d.ID) != id {
		return false
	}
	if kind := app.opt["kind"]; kind != "" && kind != string(d.Kind) {
		return false
	}
	if status := app.opt["status"]; status != "" && status != string(d.Status) {
		return false
	}
	if app.opt["ready"] != "" && !d.Ready {
		return false
	}
	component := app.opt["component"]
	return component == "" || contains(d.Components, component)
}
