package output

import (
	"strings"
	"testing"
	"time"

	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"
)

func TestParallelStatistics(t *testing.T) {
	start := time.Unix(100, 0)
	h := worktree.History{ID: "F-orders/T-001", Started: start}
	h.Set(start, "Running Checks", "command", "", "")
	h.Current.Rules = []worktree.Measurement{{Name: "one", Millis: 800, Outcome: "fail"}, {Name: "two", Millis: 700}}
	h.Set(start.Add(time.Second), "Running Checks", "command", "", "failed")
	h.Current.Rules = []worktree.Measurement{{Name: "one", Millis: 300}}
	h.Set(start.Add(2*time.Second), "Done", "state", "", "passed")
	s := Statistics([]worktree.History{h, {ID: "F-other"}}, "F-orders", start.Add(time.Hour))
	if len(s.Items) != 1 || s.Items[0].Total != 2000 || s.Items[0].Phases["Running Checks"].Total != 2000 {
		t.Fatal(s)
	}
	if got := s.Rules["one"]; got.Attempts != 2 || got.Mean != 550 || got.Max != 800 || got.Failures != 1 {
		t.Fatal(got)
	}
}

func TestActivityDisplay(t *testing.T) {
	d := &workflow.Record{ID: "F-track-live-activity-and-historical-timings-across-worktrees-iah/T-001", Kind: workflow.Task, Status: workflow.UnitTesting}
	a := Activity{Phase: "Running Checks", Completed: 23, Selected: 35, Active: []string{"mypy", "vet"}, Elapsed: 103000, Total: 600000}
	v := Snapshot{Filtered: []*workflow.Record{d}, Activity: map[*workflow.Record]Activity{d: a}}
	for _, width := range []int{70, 140} {
		frame := Screen{width, 18, false}.Frame(v, time.Now(), nil)
		for _, want := range []string{"T-001", "Running Checks", "23/35", "mypy", "1m43s / 10m0s"} {
			if !strings.Contains(frame, want) {
				t.Fatalf("missing %s in %q", want, frame)
			}
		}
	}
}
