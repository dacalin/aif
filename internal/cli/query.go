package cli

import (
	"fmt"
	"os"

	"ai-factory/internal/documents"
	gitclient "ai-factory/internal/git"
	reporting "ai-factory/internal/output"
	"ai-factory/internal/worktree"

	"golang.org/x/term"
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
	if cmd == "status" || cmd == "branches" {
		app.inventory = &worktree.Inventory{}
	}
	view := app.snapshot(cmd, id)
	if cmd == "branches" {
		app.showBranches(view)
		return
	}
	jsonMode := app.opt["json"] != ""
	if liveStatus(cmd, jsonMode, term.IsTerminal(int(os.Stdout.Fd())), os.Getenv("TERM")) {
		if restore, ok := enableTerminal(); ok {
			defer restore()
			check(app.watchStatus(id, view))
			return
		}
	}
	if app.opt["fetch"] != "" {
		fail("--fetch requires an interactive terminal")
	}
	if jsonMode {
		data := map[string]any{"version": 1, "base": view.Base, "commit": view.Ref, "worktrees": view.Trees, "items": view.Filtered}
		if cmd == "status" {
			data["activities"] = activities(view)
		}
		if view.Branches != nil {
			data["branches"] = view.Branches
			data["pending"] = view.Pending
		}
		output(data)
		return
	}
	if len(view.Branches) > 0 {
		reporting.Branches(os.Stdout, view)
	}
	reporting.Dashboard(os.Stdout, view.Trees, view.Base, view.Ref, view.IncludeMerged, view.Items, view.Filtered, view.Activity)
}

// Reload into a fresh invocation so failed reads cannot change the last good view.
func (app App) refreshStatus(id string) (view reporting.Snapshot, err error) {
	defer func() {
		if r := recover(); r != nil {
			p, ok := r.(problem)
			if !ok {
				panic(r)
			}
			err = fmt.Errorf("%s", p)
		}
	}()
	if exists(documents.Journal) {
		return view, fmt.Errorf("workflow update pending")
	}
	app.loadConfig()
	app.loadRecords("status")
	return app.snapshot("status", id), nil
}

func (app *App) snapshot(cmd, id string) reporting.Snapshot {
	base := app.base()
	var ws []tree
	var ref string
	items := app.docs.Sorted()
	if app.opt["current"] == "" && (cmd == "status" || cmd == "branches" || app.opt["all-worktrees"] != "") {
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
	result := reporting.Snapshot{ReviewMaxRounds: app.cfg.ReviewMaxRounds, Base: base, Ref: ref, Trees: ws, Items: items, Filtered: filtered, IncludeMerged: app.opt["include-merged"] != ""}
	if cmd == "status" {
		annotate(&result)
	}
	app.branchView(cmd, &result)
	return result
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
