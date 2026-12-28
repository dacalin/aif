package cli

import (
	"os"
	"time"

	reporting "ai-factory/internal/output"
	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"
)

func (app *App) stats(id string) {
	histories, err := worktree.LocalClock().All()
	check(err)
	s := reporting.Statistics(histories, id, time.Now())
	if app.opt["json"] != "" {
		output(s)
		return
	}
	s.Print(os.Stdout)
}

func annotate(v *reporting.Snapshot) {
	c := worktree.LocalClock()
	root := c.Root
	v.Activity = map[*Doc]reporting.Activity{}
	now := time.Now()
	for _, d := range v.Filtered {
		if d.Kind != workflow.Task && !d.Kind.Parent() {
			continue
		}
		c.Root = root
		if d.Worktree != "" {
			c.Root = d.Worktree
		}
		h, err := c.Load(d.ID)
		if err != nil {
			h = worktree.History{}
		}
		if a, ok := activityFor(d, h, now); ok {
			v.Activity[d] = a
		}
	}
}
func activityFor(d *Doc, h worktree.History, now time.Time) (reporting.Activity, bool) {
	if d.Status == workflow.TODO && d.Kind == workflow.Task {
		s := h.Current
		if s.Detail != "task_start" || (s.Phase != "Running Checks" && s.Phase != "Fixing Checks") {
			return reporting.Activity{}, false
		}
		a := reporting.Current(h, now)
		a.Total = -1
		return a, true
	}
	if h.Current.Phase != "" && (d.Status == workflow.Done) == (h.Current.Phase == "Done") {
		return reporting.Current(h, now), true
	}
	a := reporting.Activity{ID: d.ID, Checkout: d.Worktree, Phase: string(d.Status), Source: "workflow", Total: -1, Elapsed: -1}
	if d.Status == workflow.UnitTesting {
		a.Phase = "Working"
		if d.Evidence("Unit").Passed() {
			a.Phase = "Tests Passed"
		}
		if d.Kind == workflow.Task && !d.Evidence("Unit").Passed() {
			a.Phase = "No test result"
		}
	}
	return a, true
}
func activities(v reporting.Snapshot) []reporting.Activity {
	out := []reporting.Activity{}
	for _, d := range v.Filtered {
		if a, ok := v.Activity[d]; ok {
			out = append(out, a)
		}
	}
	return out
}
