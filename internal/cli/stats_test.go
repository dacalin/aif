package cli

import (
	"os"
	"testing"
	"time"

	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"
)

func TestActivityLegacy(t *testing.T) {
	d := &Doc{Kind: workflow.Task, Status: workflow.UnitTesting, Extra: map[string]any{"Unit": "passed", "Tested": "abc"}}
	a, ok := activityFor(d, worktree.History{}, time.Now())
	if !ok || a.Phase != "Tests Passed" || a.Total != -1 || a.Elapsed != -1 {
		t.Fatal(a)
	}
	d.Extra["Unit"] = "pending"
	if a, _ = activityFor(d, worktree.History{}, time.Now()); a.Phase == "Unit Testing" {
		t.Fatal("unobserved process")
	}
}

func TestStartCheckActivity(t *testing.T) {
	d := &Doc{Kind: workflow.Task, Status: workflow.TODO}
	now := time.Unix(100000, 0)
	h := worktree.History{Current: worktree.Span{Phase: "Done"}}
	if _, ok := activityFor(d, h, now); ok {
		t.Fatal("obsolete completion")
	}
	h.Set(now.Add(-3*time.Hour), "Running Checks", "command", "task_start", "")
	if a, ok := activityFor(d, h, now); !ok || a.Phase != "Interrupted" || a.Total != -1 {
		t.Fatal(a)
	}
}

func TestParentPhaseAfterUnit(t *testing.T) {
	p := &Doc{Kind: workflow.Feature, Status: workflow.UnitTesting}
	if parentPhase(p) != "Working" {
		t.Fatal(parentPhase(p))
	}
	p.Status = workflow.IntegrationTests
	if parentPhase(p) != "Await integration" {
		t.Fatal(parentPhase(p))
	}
}

func TestClockOwnership(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	ws := []tree{{Path: "source"}, {Path: root, Branch: "F-target"}}
	if !ownsHandoff(ws, "source", "F-target") || ownsHandoff(ws, "elsewhere", "F-target") || ownsHandoff(ws, "source", "F-other") || ownsHandoff(ws, root, "F-target") {
		t.Fatal("incorrect clock ownership")
	}
}
