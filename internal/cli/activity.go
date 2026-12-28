package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"ai-factory/internal/rules"
	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"
)

func timing(id, phase, source, detail, outcome string, begin bool) error {
	c := worktree.LocalClock()
	h, err := c.Load(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if begin && (h.Started.IsZero() || !h.Finished.IsZero()) {
		h.Started = now
		h.Finished = time.Time{}
	}
	if source == "state" && h.Current.Phase == phase && outcome == "" {
		return nil
	}
	h.Set(now, phase, source, detail, outcome)
	return c.Save(h)
}

func state(id, phase string) {
	_ = timing(id, phase, "state", "", "", false)
}

func parentState(p *Doc) { state(p.ID, parentPhase(p)) }

func parentPhase(p *Doc) string {
	phase := string(p.Status)
	switch p.Status {
	case workflow.UnitTesting, workflow.Working:
		phase = "Working"
	case workflow.IntegrationTests:
		phase = "Await integration"
		if p.Evidence("Integration").Passed() {
			phase = "Integration passed"
		}
		if p.Metadata("ReviewOutcome") == "Accepted" && p.Evidence("Integration").Passed() {
			phase = "Review passed"
		}
	}
	return phase
}

func (app *App) activity(id, key string) {
	d := app.get(id)
	if (!d.Kind.Parent() && d.Kind != workflow.Task) || d.Status == workflow.Done || d.Kind == workflow.Task && d.Status == workflow.TODO {
		fail("expected an open parent or started task")
	}
	phases := map[string]string{"reviewing": "Reviewing", "implementing": "Implementing", "documenting": "Documenting", "planning": "Planning", "end": "Idle"}
	phase := phases[key]
	if phase == "" {
		fail("expected planning, implementing, documenting, reviewing or end")
	}
	detail := app.opt["detail"]
	if len([]rune(detail)) > 80 || strings.IndexFunc(detail, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control) }) >= 0 {
		fail("use a short single-line label")
	}
	src := "agent"
	if key == "end" {
		src = "state"
	}
	check(timing(id, phase, src, detail, "", false))
	if app.opt["json"] != "" {
		output(map[string]any{"id": id, "activity": phase, "detail": detail})
		return
	}
	fmt.Println(id, phase, detail)
}

func afterTransition(cmd string, d, p *Doc) {
	if cmd == "start" {
		_ = timing(d.ID, "Implementing", "agent", "", "", true)
	} else {
		state(d.ID, "Done")
	}
	parentState(p)
}

func onReopen(changed []*Doc) {
	for _, d := range changed {
		if d.Kind.Parent() {
			_ = timing(d.ID, parentPhase(d), "state", "", "", true)
		} else if d.Kind == workflow.Task && d.Status == workflow.Working {
			_ = timing(d.ID, "Implementing", "agent", "", "", true)
		}
	}
}

func (app *App) timedSuite(name string, d *Doc) error {
	phase := "Unit Testing"
	if name == "integration" {
		phase = "Integration Tests"
	}
	_ = timing(d.ID, phase, "command", "", "", false)
	err := app.suite(name, d)
	if err != nil {
		_ = timing(d.ID, "Fixing Tests", "state", "", "failed", false)
	} else {
		_ = timing(d.ID, "Tests Passed", "state", "", "passed", false)
	}
	return err
}

func (app *App) observeChecks(engine *rules.Engine, id, event string, n int, preview bool, w io.Writer) func(error) {
	noop := func(error) {}
	if preview || n == 0 || id == "" || app.command == "check" {
		return noop
	}
	start := time.Now()
	c := worktree.LocalClock()
	h, err := c.Load(id)
	if err != nil {
		return func(error) {
			if app.command == "finish" {
				slowResults(w, start, app.report.Results)
			}
		}
	}
	if event == "task_start" && app.get(id).Status == workflow.TODO {
		h.Started = time.Time{}
		h.Finished = time.Time{}
	}
	h.Set(start.UTC(), "Running Checks", "command", event, "")
	s := &h.Current
	s.Selected = n
	_ = c.Save(h)
	var mu sync.Mutex
	engine.Observe = func(name string, r *rules.Result) {
		mu.Lock()
		defer mu.Unlock()
		if r == nil {
			s.Active = append(s.Active, name)
		} else {
			s.Active = slices.DeleteFunc(s.Active, func(v string) bool { return v == name })
			s.Completed++
			s.Rules = append(s.Rules, worktree.Measurement{Name: name, Outcome: string(r.Status), Millis: r.DurationMS})
		}
		_ = c.Save(h)
	}
	return func(e error) {
		if app.command == "finish" {
			slowest(w, time.Since(start), s.Rules)
		}
		phase, outcome := "Checks passed", "passed"
		if e != nil {
			phase, outcome = "Fixing Checks", "failed"
		}
		h.Set(time.Now().UTC(), phase, "state", "", outcome)
		if event == "task_start" && e != nil {
			h.Current.Detail = event
		}
		_ = c.Save(h)
	}
}

func slowest(w io.Writer, total time.Duration, ms []worktree.Measurement) {
	slices.SortStableFunc(ms, func(a, b worktree.Measurement) int { return int(b.Millis - a.Millis) })
	fmt.Fprintf(w, "Checks wall time %s · slowest rules\n", total.Round(time.Millisecond))
	for _, r := range ms[:min(3, len(ms))] {
		fmt.Fprintf(w, "  %s  %dms\n", r.Name, r.Millis)
	}
}

func timingArgs(cmd string, args []string, opt map[string]string) {
	if _, ok := opt["detail"]; ok && cmd != "activity" {
		fail("--detail requires activity")
	}
	if cmd == "stats" && (len(args) > 2 || len(opt) > 0 && (len(opt) != 1 || opt["json"] == "")) {
		fail("expected stats [ID] [--json]")
	}
	if cmd == "activity" && len(args) != 3 {
		fail("expected activity ID PHASE [--detail LABEL]")
	}
}

func slowResults(w io.Writer, start time.Time, results []rules.Result) {
	var ms []worktree.Measurement
	for _, r := range results {
		ms = append(ms, worktree.Measurement{Name: r.Name, Millis: r.DurationMS})
	}
	slowest(w, time.Since(start), ms)
}
