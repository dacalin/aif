package output

import (
	"strings"
	"testing"
	"time"

	"ai-factory/internal/workflow"
)

func TestLiveParentLifecycle(t *testing.T) {
	p := &workflow.Record{ID: "F-live", Kind: workflow.Feature, Extra: map[string]any{}}
	task := &workflow.Record{ID: "F-live/T-001", Kind: workflow.Task, Status: workflow.Done}
	v := Snapshot{ReviewMaxRounds: 7, Items: []*workflow.Record{p, task}, Filtered: []*workflow.Record{p}, IntegrationActive: map[*workflow.Record]bool{}}
	frame := func() string { return (Screen{140, 18, true}).Frame(v, time.Time{}, nil) }
	expect := func(status workflow.Status, want string) {
		t.Helper()
		p.Status = status
		got := frame()
		if !strings.Contains(got, want) || !strings.Contains(got, string(status)) || !strings.Contains(got, "1/1") || strings.Count(got, p.ID) != 1 {
			t.Fatal(got)
		}
	}
	expect(workflow.IntegrationTests, "Ready for integration")
	p.Extra["Integration"] = "pending"
	expect(workflow.IntegrationTests, "No integration result")
	v.IntegrationActive[p] = true
	expect(workflow.IntegrationTests, "Integration in progress")
	p.Extra["Integration"] = "failed"
	expect(workflow.FixingTests, "Integration tests failed")
	if !strings.Contains(frame(), "\x1b[30;43mF-live") {
		t.Fatal(frame())
	}
	p.Extra["Integration"] = "passed"
	expect(workflow.IntegrationTests, "Recheck integration")
	p.Extra["Tested"] = "code"
	expect(workflow.IntegrationTests, "Integration passed")
	expect(workflow.PendingReview, "Round 1/7")
	p.Extra["ReviewRound"] = 1
	p.Extra["ReviewOutcome"] = "Proposed"
	expect(workflow.PendingReview, "Round 2/7")
	p.Extra["ReviewEscalation"] = "human review required"
	expect(workflow.PendingReview, "human input required")
	if strings.Contains(frame(), "Round 2/7") {
		t.Fatal(frame())
	}
	delete(p.Extra, "ReviewEscalation")
	p.Extra["ReviewOutcome"] = "Rejected"
	expect(workflow.ChangesRequested, "Round 1/7")
	delete(p.Extra, "ReviewOutcome")
	expect(workflow.PendingReview, "Round 2/7")
	p.Extra["ReviewOutcome"] = "Accepted"
	expect(workflow.IntegrationTests, "Review passed")
	p.Status = workflow.Done
	if strings.Contains(frame(), "Features & issues") || strings.Contains(frame(), p.ID) {
		t.Fatal(frame())
	}
	task.Status = workflow.Working
	p.Status = workflow.Working
	if !strings.Contains(frame(), "0/1") || strings.Contains(frame(), "Review passed") {
		t.Fatal(frame())
	}
}

func TestParentTables(t *testing.T) {
	rows := []*workflow.Record{
		{ID: "F-start", Kind: workflow.Feature, Status: workflow.Planning},
		{ID: "I-check", Kind: workflow.Issue, Status: workflow.PendingReview},
		{ID: "I-check/T-001", Kind: workflow.Task, Status: workflow.Done},
		{ID: "F-work", Kind: workflow.Feature, Status: workflow.Working},
		{ID: "F-work/T-001", Kind: workflow.Task, Status: workflow.Working},
	}
	v := Snapshot{Items: rows, Filtered: rows, ReviewMaxRounds: 4}
	frame := (Screen{120, 24, true}).Frame(v, time.Time{}, nil)
	parents, tasks, ok := strings.Cut(frame, "Open tasks")
	if !ok || !strings.Contains(parents, "Features & issues (3)") || !strings.Contains(parents, "1 alerts  1/2 done") || strings.Count(frame, "Last updated at") != 3 {
		t.Fatal(frame)
	}
	for _, part := range []string{"Planning", "Working", "Round 1/4", "0/0", "1/1", "0/1"} {
		if !strings.Contains(parents, part) {
			t.Fatal(frame)
		}
	}
	if strings.Contains(parents, "T-001") || strings.Count(tasks, "T-001") != 2 {
		t.Fatal(frame)
	}
	small := (Screen{55, 7, false}).Frame(v, time.Time{}, nil)
	for _, want := range []string{"Features & issues (1 of 3)", "I-check", "Open tasks", "Done tasks"} {
		if !strings.Contains(small, want) {
			t.Fatal(small)
		}
	}
	v.Filtered = rows[2:3]
	if strings.Contains((Screen{120, 24, false}).Frame(v, time.Time{}, nil), "Features & issues") {
		t.Fatal("task-only filter leaked a parent")
	}
}

func TestCompactParentIdentity(t *testing.T) {
	p := &workflow.Record{ID: "F-" + strings.Repeat("long-", 14) + "abc", Kind: workflow.Feature, Status: workflow.PendingReview}
	v := Snapshot{Filtered: []*workflow.Record{p}, ReviewMaxRounds: 7}
	frame := func() string { return (Screen{55, 9, false}).Frame(v, time.Time{}, nil) }
	for _, part := range []string{"F-", "abc", "Pending Review", "Round 1/7", "0/0"} {
		if !strings.Contains(frame(), part) {
			t.Fatal(frame())
		}
	}
	p.Status = workflow.IntegrationTests
	p.Extra = map[string]any{"Integration": "pending"}
	v.IntegrationActive = map[*workflow.Record]bool{p: true}
	if !strings.Contains(frame(), "Integration in progress") {
		t.Fatal(frame())
	}
}
