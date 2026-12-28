package cli

import (
	"context"
	"testing"
	"time"

	"ai-factory/internal/worktree"
)

func TestBranchOptions(t *testing.T) {
	app := App{opt: map[string]string{"pending": "yes", "merged": "yes"}}
	if !app.showBranch("branches", worktree.Branch{Pending: true}) || app.showBranch("branches", worktree.Branch{Integrated: true}) {
		t.Fatal("pending filter")
	}
	defer func() {
		if _, ok := recover().(problem); !ok {
			t.Fatal("accepted mutually exclusive filters")
		}
	}()
	app.branchOptions([]string{"branches"})
}

func TestFetchInterval(t *testing.T) {
	now := time.Unix(100, 0)
	f := fetchState{base: "origin/main", next: now.Add(5 * time.Minute), running: make(chan error, 1)}
	f.running <- context.DeadlineExceeded
	calls := make(chan string, 1)
	fetch := func(_ context.Context, b string) error { calls <- b; return nil }
	tick := func(at time.Time) string { return f.update(context.Background(), "origin/main", at, fetch) }
	if tick(now) == "" || f.running != nil {
		t.Fatal("failed fetch missing or retried early")
	}
	tick(now.Add(5 * time.Minute))
	if f.running == nil {
		t.Fatal("missing scheduled fetch")
	}
	if got := <-calls; got != "origin/main" {
		t.Fatal(got)
	}
	f.running <- <-f.running
	if tick(now.Add(6*time.Minute)) != "" || f.running != nil {
		t.Fatal("warning persisted or fetched twice")
	}
}
