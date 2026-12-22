package output

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"
	"github.com/mattn/go-runewidth"
)

func TestLiveAlerts(t *testing.T) {
	d := &workflow.Record{Kind: workflow.Task, ID: "F-abc/T-001", Extra: map[string]any{"Unit": "failed"}}
	conflict := &workflow.Record{Kind: workflow.Task, ID: "F-abc/T-002", BlockedBy: []string{"CONFLICT"}, Extra: d.Extra}
	v := Snapshot{Filtered: []*workflow.Record{d, conflict, {Kind: workflow.Task, ID: "safe", Name: "\x1b[2J\n"}}}
	screen := Screen{160, 10, true}
	now := time.Date(2026, 1, 1, 12, 30, 0, 0, time.UTC)
	frame := screen.Frame(v, now, nil)
	for _, want := range []string{"2 alerts", "12:30:00", "Ctrl+C", "CONFLICT, Unit tests failed", "\x1b[97;41mF-abc/T-002", "\x1b[30;43mF-abc/T-001"} {
		if !strings.Contains(frame, want) {
			t.Errorf("missing %q in %q", want, frame)
		}
	}
	if strings.Count(frame, "\x1b[0m") != 2 || strings.Contains(frame, "\x1b[2J") || !strings.Contains(frame, "\r\nsafe") {
		t.Fatalf("%q", frame)
	}
	screen.Color = false
	plain := screen.Frame(v, now, nil)
	if strings.Contains(plain, "\x1b[97;") || strings.Contains(plain, "\x1b[30;") || !strings.Contains(plain, "Unit tests failed") {
		t.Fatal(plain)
	}
	d.Extra["Unit"] = "passed"
	v.Filtered = v.Filtered[:1]
	next := screen.Frame(v, now, nil)
	if !strings.Contains(next, "0 alerts") || strings.Contains(next, "failed") || !strings.HasSuffix(next, "\x1b[J") {
		t.Fatal(next)
	}
}

func TestSmallScreen(t *testing.T) {
	v := Snapshot{Trees: []worktree.Tree{{State: "inaccessible"}}, Filtered: []*workflow.Record{{ID: strings.Repeat("界", 100), Kind: workflow.ADR, Status: workflow.Proposed}}}
	frame := (Screen{32, 4, false}).Frame(v, time.Time{}, errors.New("bad record"))
	for _, want := range []string{"2 alerts", "STALE", "inaccessible", "Approval needed"} {
		if !strings.Contains(frame, want) {
			t.Fatal(frame)
		}
	}
	for _, line := range strings.Split(frame, "\r\n") {
		if runewidth.StringWidth(safe(line)) > 40 {
			t.Fatal(line)
		}
	}
	if !strings.Contains((Screen{80, 10, false}).Frame(Snapshot{}, time.Time{}, nil), "No matching") {
		t.Fatal("missing empty view")
	}
}

func TestTaskTables(t *testing.T) {
	v := Snapshot{LegacyTimes: map[*workflow.Record]time.Time{}}
	for i := 1; i <= 12; i++ {
		d := &workflow.Record{ID: fmt.Sprintf("T-%02d", i), Kind: workflow.Task, Status: workflow.Done, Extra: map[string]any{"CompletedAt": time.Unix(int64(i), 0).Format(time.RFC3339Nano)}}
		v.Filtered = append(v.Filtered, d)
	}
	legacy := &workflow.Record{ID: "legacy", Kind: workflow.Task, Status: workflow.Done}
	v.LegacyTimes[legacy] = time.Unix(42, 0)
	v.Filtered = append(v.Filtered, legacy, &workflow.Record{Kind: workflow.Feature, ID: "parent", Status: workflow.Done}, &workflow.Record{Kind: workflow.Task, ID: "pending", Status: workflow.TODO})
	now := time.Date(2026, 1, 1, 12, 34, 56, 0, time.UTC)
	screen := Screen{120, 24, false}
	frame := screen.Frame(v, now, errors.New("temporary"))
	open, done, ok := strings.Cut(frame, "Done tasks")
	if !ok || strings.Count(frame, "Last updated at 12:34:56") != 2 || !strings.Contains(open, "Open tasks (1)") || !strings.Contains(open, "pending") || strings.Contains(frame, "parent") || strings.Contains(done, "pending") {
		t.Fatal(frame)
	}
	if strings.Count(done, "T-") != 9 || !strings.Contains(done, "T-04") || strings.Contains(done, "T-03") || strings.Index(done, "legacy") > strings.Index(done, "T-12") || !strings.Contains(done, "legacy") {
		t.Fatal(done)
	}
	legacy.Status = workflow.Working
	open, done, _ = strings.Cut(screen.Frame(v, now, nil), "Done tasks")
	if !strings.Contains(open, "legacy") || strings.Contains(done, "legacy") || !strings.Contains(done, "T-03") {
		t.Fatal("reopened task did not move")
	}
	small := (Screen{60, 5, false}).Frame(v, now, nil)
	if !strings.Contains(small, "Open tasks") || !strings.Contains(small, "Done tasks") || !strings.Contains(small, "T-12") {
		t.Fatal(small)
	}
}

func TestTableSpacing(t *testing.T) {
	tables := tables{done: make([]row, 10)}
	for i := range tables.done {
		tables.done[i].id = fmt.Sprintf("task-%d", i)
	}
	for _, tc := range []struct {
		height int
		blanks string
	}{
		{15, "[]"}, {16, "[3]"}, {17, "[0 4]"}, {19, "[0 3 5 8]"}, {23, "[0 3 5 8]"},
	} {
		var blank []int
		var lines []string
		tables.draw(135, tc.height, time.Time{}, func(text string, _ priority) {
			if text == "" {
				blank = append(blank, len(lines))
			}
			lines = append(lines, text)
		})
		if fmt.Sprint(blank) != tc.blanks || len(lines) > tc.height || !strings.HasPrefix(lines[len(lines)-1], "task-9") {
			t.Errorf("height %d: blanks %v, lines %v", tc.height, blank, lines)
		}
	}
}

func TestPlanningAlerts(t *testing.T) {
	v := Snapshot{Filtered: []*workflow.Record{
		{ID: "F-one", Kind: workflow.Feature, Status: workflow.WaitingDecision, BlockedBy: []string{"F-one/D-001"}},
		{ID: "I-two", Kind: workflow.Issue, Status: workflow.WaitingApproval},
	}}
	frame := (Screen{160, 24, true}).Frame(v, time.Now(), nil)
	for _, want := range []string{"Features & issues (2)", "2 alerts", "Pending questions (1)", "F-one/D-001", "Plan approval", "\x1b[97;41mF-one", "\x1b[97;41mI-two"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("missing %q in %q", want, frame)
		}
	}
}

func TestReviewAlerts(t *testing.T) {
	d := &workflow.Record{Kind: workflow.Feature, Status: workflow.PendingReview, ID: "F-fixture"}
	v := Snapshot{Filtered: []*workflow.Record{d}}
	for _, want := range []string{"Independent review needed", "Return findings to implementer", "human input required"} {
		frame := (Screen{160, 24, true}).Frame(v, time.Now(), nil)
		if !strings.Contains(frame, want) || !strings.Contains(frame, "\x1b[97;41mF-fixture") {
			t.Fatal(frame)
		}
		if d.Status == workflow.ChangesRequested {
			d.Extra = map[string]any{"ReviewEscalation": "required"}
		}
		d.Status = workflow.ChangesRequested
	}
}
