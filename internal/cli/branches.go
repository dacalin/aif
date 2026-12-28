package cli

import (
	"context"
	"os"
	"time"

	gitclient "ai-factory/internal/git"
	reporting "ai-factory/internal/output"
	"ai-factory/internal/worktree"
)

func (app *App) branchOptions(args []string) {
	if args[0] != "branches" {
		if app.opt["merged"] != "" || app.opt["cleanup"] != "" {
			fail("--merged and --cleanup require branches")
		}
		return
	}
	if len(args) != 1 {
		fail("expected branches [--pending | --merged | --cleanup] [--json]")
	}
	count := 0
	for key := range app.opt {
		switch key {
		case "pending", "merged", "cleanup":
			count++
		case "json", "base":
		default:
			fail("unsupported branches option --%s", key)
		}
	}
	if count > 1 {
		fail("choose one of --pending, --merged or --cleanup")
	}
}

func (app *App) branchView(cmd string, v *reporting.Snapshot) {
	if app.inventory == nil || len(v.Trees) == 0 {
		return
	}
	branches, err := app.inventory.Branches(v.Base, v.Ref, v.Trees, v.Items)
	check(err)
	v.Branches = []worktree.Branch{}
	for _, b := range branches {
		if !app.showBranch(cmd, b) {
			continue
		}
		v.Branches = append(v.Branches, b)
		if b.Pending {
			v.Pending++
		}
	}
}

func (app *App) showBranch(cmd string, b worktree.Branch) bool {
	switch {
	case cmd == "status":
		return b.Status != worktree.Merged || app.opt["include-merged"] != ""
	case app.opt["pending"] != "":
		return b.Pending
	case app.opt["merged"] != "":
		return b.Integrated
	case app.opt["cleanup"] != "":
		return b.Status == worktree.Cleanup
	default:
		return true
	}
}

func (app *App) showBranches(view reporting.Snapshot) {
	if len(view.Trees) == 0 {
		fail("branches requires a Git checkout")
	}
	if app.opt["json"] != "" {
		output(map[string]any{"version": 1, "base": view.Base, "commit": view.Ref, "branches": view.Branches, "pending": view.Pending})
		return
	}
	reporting.Branches(os.Stdout, view)
}

const fetchInterval = 5 * time.Minute

// Owned by a single dashboard. A slow fetch never holds up a screen refresh.
type fetchState struct {
	next          time.Time
	running       chan error
	base, warning string
}

func (f *fetchState) update(ctx context.Context, base string, now time.Time, fetch func(context.Context, string) error) string {
	if f.running != nil {
		select {
		case err := <-f.running:
			f.running = nil
			f.warning = ""
			if err != nil {
				f.warning = "Fetch failed for " + f.base + "; using local refs"
			}
		default:
			return f.warning
		}
	}
	if f.base != base || !now.Before(f.next) {
		f.base = base
		f.next = now.Add(fetchInterval)
		result := make(chan error, 1)
		f.running = result
		go func() { result <- fetch(ctx, base) }()
	}
	return f.warning
}

func (app *App) fetchUpdate(ctx context.Context, f *fetchState, view *reporting.Snapshot) {
	if app.opt["fetch"] != "" {
		view.FetchWarning = f.update(ctx, view.Base, time.Now(), gitclient.FetchBase)
	}
}
