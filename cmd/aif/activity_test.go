package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"ai-factory/internal/config"
	"ai-factory/internal/output"
	"ai-factory/internal/worktree"
	"gopkg.in/yaml.v3"
	"os"
	"time"
)

func (p project) expectPhase(id, phase string) output.Activity {
	p.Helper()
	var v struct{ Activities []output.Activity }
	check(json.Unmarshal([]byte(p.cli("status", id, "--current", "--json")), &v))
	for _, a := range v.Activities {
		if a.ID == id && a.Phase == phase {
			return a
		}
	}
	p.Fatal(id, phase, v)
	return output.Activity{}
}

func checkFixture(t *testing.T, event config.Event) (project, string, string) {
	p := fixture(t)
	cfg, err := config.Parse(read(filepath.Join(p.dir, "aif/config.yaml")))
	check(err)
	cfg.Global = append(cfg.Global, "probe", "observe")
	cfg.Parallelism = 2
	cfg.Rules["probe"] = config.Rule{Type: config.Command, Required: true, Events: []config.Event{event}, Argv: []string{"git", "config", "--get", "demo.allowed"}}
	cfg.Rules["observe"] = config.Rule{Type: config.Command, Required: true, Events: []config.Event{event}, Argv: []string{"sh", "-c", `"$1" '-test.run=^TestEntry$' aif status --current --json > .git/progress`, "sh", os.Args[0]}}
	data, err := yaml.Marshal(cfg)
	check(err)
	p.put("aif/config.yaml", string(data))
	id := strings.Fields(p.cli("new", "feature", "Observe"))[0]
	p.cli("task", "add", id, "Implement")
	task := id + "/T-001"
	p.approvePlan(id, "None: local behavior")
	return p, id, task
}

func TestTimedStart(t *testing.T) {
	p, id, task := checkFixture(t, config.TaskStart)
	p.reject("Unmet required", "start", id)
	verifyObservedChecks(p, task)
	if a := p.expectPhase(task, "Fixing Checks"); a.Total != -1 {
		t.Fatal(a)
	}
	p.run(true, "git", "config", "demo.allowed", "yes")
	p.cli("start", id)
	if a := p.expectPhase(task, "Implementing"); a.Total < 0 {
		t.Fatal(a)
	}
}

func TestTimedFinish(t *testing.T) {
	p, id, task := checkFixture(t, config.TaskFinish)
	p.cli("start", id)
	p.cli("test", "unit", task)
	if a := p.expectPhase(task, "Tests Passed"); a.Total < 0 || a.Elapsed < 0 {
		t.Fatal(a)
	}
	p.cli("activity", task, "reviewing", "--detail", "Domain")
	if a := p.expectPhase(task, "Reviewing"); a.Detail != "Domain" || a.Source != "agent" {
		t.Fatal(a)
	}
	p.reject("single-line", "activity", task, "reviewing", "--detail", "bad\nlabel")
	p.reject("Unmet required", "finish", task)
	p.expectPhase(task, "Fixing Checks")
	verifyObservedChecks(p, task)
	p.run(true, "git", "config", "demo.allowed", "yes")
	if text := p.cli("finish", task); !strings.Contains(text, "slowest rules") {
		t.Fatal(text)
	}
	done := p.expectPhase(task, "Done")
	p.reject("started task", "activity", task, "reviewing")
	var s output.Stats
	check(json.Unmarshal([]byte(p.cli("stats", task, "--json")), &s))
	if len(s.Items) != 1 || s.Items[0].Total != done.Total || s.Rules["probe"].Attempts != 2 || s.Rules["probe"].Failures != 1 {
		t.Fatal(s)
	}
	p.cli("reopen", task, "--reason", "retry")
	p.expectPhase(task, "Implementing")
	if !strings.Contains(p.cli("stats", id), "probe") {
		t.Fatal("lost prior attempts")
	}
}

func TestCoordinatorActivity(t *testing.T) {
	p, id := reviewedProject(t)
	p.expectPhase(id, "Pending Review")
	report := p.report(id, "pass")
	p.cli("activity", id, "reviewing")
	p.expectPhase(id, "Reviewing")
	p.reject("pending review", "close", id)
	p.cli("review", id, "--report", report)
	p.expectPhase(id, "Review passed")
	p.cli("close", id)
	p.expectPhase(id, "Done")
}

func TestTimingAfterWorktreeRemoval(t *testing.T) {
	for _, mode := range []string{"initial", "retry-source", "retry-linked"} {
		t.Run(mode, func(t *testing.T) { exerciseHandoff(t, mode) })
	}
}

func exerciseHandoff(t *testing.T, mode string) {
	p := fixture(t)
	if mode != "initial" {
		cfg, err := config.Parse(read(filepath.Join(p.dir, "aif/config.yaml")))
		check(err)
		cfg.Global = append(cfg.Global, "probe")
		cfg.Rules["probe"] = config.Rule{Type: config.Command, Required: true, Events: []config.Event{config.TaskStart}, Argv: []string{"git", "config", "--get", "demo.allowed"}}
		data, err := yaml.Marshal(cfg)
		check(err)
		p.put("aif/config.yaml", string(data))
		p.commit()
	}
	id := strings.Fields(p.cli("new", "issue", "Delay"))[0]
	p.cli("task", "add", id, "fix")
	p.approvePlan(id, "None: local behavior")
	linked := project{t, filepath.Join(filepath.Dir(p.dir), id)}
	if mode != "initial" {
		p.reject("Unmet required", "start", id, "--worktree")
		if strings.Contains(p.cli("stats", id), "Handed off") {
			t.Fatal("premature handoff")
		}
		p.run(true, "git", "config", "demo.allowed", "yes")
	}
	if mode == "retry-linked" {
		linked.cli("start", id)
	} else {
		p.cli("start", id, "--worktree")
	}
	verifyTransfer(p, linked, id)
	linked.expectPhase(id+"/T-001", "Implementing")
	linked.cli("activity", id, "documenting", "--detail", "Summary")
	if got := p.cli("status", id, "--json"); !strings.Contains(got, "Summary") {
		t.Fatal(got)
	}
	linked.cli("test", "unit", id+"/T-001")
	linked.cli("finish", id+"/T-001")
	linked.cli("test", "integration", id)
	linked.edit("aif/issues/open/"+id+"/investigation.md", "[ ]", "[x]")
	linked.passReview(id)
	linked.cli("close", id)
	linked.commit()
	p.run(true, "git", "worktree", "remove", linked.dir)
	first := p.cli("stats", id, "--json")
	var stats output.Stats
	check(json.Unmarshal([]byte(first), &stats))
	if len(stats.Items) != 3 {
		t.Fatal(first)
	}
	for _, item := range stats.Items {
		if item.Total < 0 || item.Phase != "Done" && item.Phase != "Handed off" {
			t.Fatal(item)
		}
	}
	if next := p.cli("stats", id, "--json"); next != first {
		t.Fatal("unfrozen history", first, next)
	}
	if got := p.cli("stats", id); !strings.Contains(got, linked.dir) || !strings.Contains(got, "Documenting") {
		t.Fatal(got)
	}
}

func TestTimingUnavailable(t *testing.T) {
	p := fixture(t)
	p.put(".git/aif-timings", "unavailable")
	id := strings.Fields(p.cli("new", "feature", "No storage"))[0]
	p.cli("task", "add", id, "implement")
	p.approvePlan(id, "None: local behavior")
	p.cli("start", id)
	p.cli("test", "unit", id+"/T-001")
	p.expectPhase(id+"/T-001", "Tests Passed")
	p.cli("finish", id+"/T-001")
	p.run(false, "aif", "stats")
}

func verifyObservedChecks(p project, task string) {
	var v struct{ Activities []output.Activity }
	check(json.Unmarshal(read(filepath.Join(p.dir, ".git/progress")), &v))
	for _, a := range v.Activities {
		if a.ID == task && a.Phase == "Running Checks" && a.Selected == 2 && a.Completed < 2 && strings.Contains(strings.Join(a.Active, ","), "observe") {
			return
		}
	}
	p.Fatal(v)
}

func TestInterruptedActivity(t *testing.T) {
	for _, src := range []string{"agent", "command"} {
		t.Run(src, func(t *testing.T) {
			p := fixture(t)
			id := strings.Fields(p.cli("new", "feature", "Observe"))[0]
			c := worktree.Clock{Dir: filepath.Join(p.dir, ".git", "aif-timings"), Root: p.dir}
			h, err := c.Load(id)
			check(err)
			phase := "Reviewing"
			if src == "command" {
				phase = "Running Checks"
			}
			old := time.Unix(100, 0)
			h.Started = old
			h.Current = worktree.Span{Start: old, Source: src, Phase: phase, Active: []string{"probe"}, Rules: []worktree.Measurement{{Name: "probe", Millis: 500}}}
			check(c.Save(h))
			if a := p.expectPhase(id, "Interrupted"); len(a.Active) > 0 || a.Elapsed != -1 {
				t.Fatal(a)
			}
			assertInterrupted(p, id, phase)
			p.cli("activity", id, "documenting")
			p.expectPhase(id, "Documenting")
			assertInterrupted(p, id, phase)
		})
	}
}

func assertInterrupted(p project, id, phase string) {
	p.Helper()
	var s output.Stats
	check(json.Unmarshal([]byte(p.cli("stats", id, "--json")), &s))
	if len(s.Items) != 1 || s.Items[0].Incomplete != 1 || s.Items[0].Phases[phase].Attempts != 0 || len(s.Rules) > 0 {
		p.Fatal(s)
	}
}

func TestReopenParentAfterUnit(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "Observe"))[0]
	p.cli("task", "add", id, "Implement")
	p.approvePlan(id, "None: local behavior")
	p.cli("start", id)
	task := id + "/T-001"
	p.cli("test", "unit", task)
	p.cli("reopen", id, "--reason", "retry")
	p.expectPhase(task, "Tests Passed")
	p.expectPhase(id, "Working")
	p.cli("activity", id, "documenting")
	var s output.Stats
	check(json.Unmarshal([]byte(p.cli("stats", id, "--json")), &s))
	if len(s.Items) != 2 || s.Items[0].ID != id || s.Items[0].Phases["Unit Testing"].Attempts != 0 || s.Items[1].Phases["Unit Testing"].Attempts != 1 {
		t.Fatal(s)
	}
}

func verifyTransfer(p, linked project, id string) {
	c := worktree.Clock{Dir: filepath.Join(p.dir, ".git", "aif-timings"), Root: p.dir}
	src, err := c.Load(id)
	check(err)
	c.Root = linked.dir
	dst, err := c.Load(id)
	check(err)
	if src.Current.Phase != "Handed off" || src.Started.IsZero() || !src.Started.Equal(dst.Started) {
		p.Fatal(src, dst)
	}
}
