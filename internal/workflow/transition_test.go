package workflow

import (
	"errors"
	"testing"
	"time"
)

func TestLifecycle(t *testing.T) {
	p := &Record{ID: "F-1", Kind: Feature, Status: TODO, Extra: map[string]any{}}
	task := &Record{ID: "F-1/T-001", Kind: Task, Status: Working, Extra: map[string]any{}}
	m := Records{p.ID: p, task.ID: task}
	if m.BeginIntegration(p) == nil || task.Finish("v1", time.Unix(123, 0)) == nil {
		t.Fatal("premature transition")
	}
	if e := task.BeginUnit(); e != nil {
		t.Fatal(e)
	}
	task.RecordTest("Unit", errors.New("failure"), "")
	if m.Phase(p.ID) != FixingTests {
		t.Fatal("missing failed phase")
	}
	if e := task.BeginUnit(); e != nil {
		t.Fatal(e)
	}
	task.RecordTest("Unit", nil, "v1")
	if task.Finish("v2", time.Unix(123, 0)) == nil {
		t.Fatal("accepted stale test")
	}
	if e := task.Finish("v1", time.Unix(123, 0)); e != nil {
		t.Fatal(e)
	}
	if e := m.BeginIntegration(p); e != nil {
		t.Fatal(e)
	}
	p.RecordTest("Integration", nil, "v1")
	if m.CanClose(p, "v2") == nil || m.CanClose(p, "v1") != nil {
		t.Fatal("wrong integration decision")
	}
}

func TestReopenClearsCompletion(t *testing.T) {
	task := &Record{ID: "T-1", Extra: map[string]any{"CompletedAt": time.Unix(100, 0)}}
	dep := &Record{ID: "T-2", DependsOn: []string{task.ID}, Extra: map[string]any{"CompletedAt": time.Unix(200, 0)}}
	reopenTasks(task, []*Record{task, dep})
	if !task.CompletedAt().IsZero() || !dep.CompletedAt().IsZero() {
		t.Fatal("stale completion time")
	}
}
