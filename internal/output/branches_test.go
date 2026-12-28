package output

import (
	"strings"
	"testing"
	"time"

	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"
)

func TestBranchTable(t *testing.T) {
	v := Snapshot{Pending: 1, Filtered: []*workflow.Record{{Kind: workflow.Task, ID: "TASK"}}, Branches: []worktree.Branch{{Name: "topic", Status: worktree.Pending, Ahead: 1, Path: "/demo"}}}
	for _, s := range []Screen{{120, 24, true}, {50, 10, false}} {
		frame := s.Frame(v, time.Time{}, nil)
		for _, want := range []string{"Branches & worktrees", "topic", "TASK"} {
			if !strings.Contains(frame, want) {
				t.Fatalf("missing %s in %q", want, frame)
			}
		}
		if strings.Contains(frame, "\x1b[94m") != s.Color {
			t.Fatal(frame)
		}
		if s.Color && !strings.Contains(frame, "/demo") {
			t.Fatal(frame)
		}
	}
}
