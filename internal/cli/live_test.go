package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	reporting "ai-factory/internal/output"
	"ai-factory/internal/workflow"
)

func TestLiveMode(t *testing.T) {
	if !liveStatus("status", false, true, "xterm") || liveStatus("status", true, true, "xterm") || liveStatus("list", false, true, "xterm") || liveStatus("status", false, false, "xterm") || liveStatus("status", false, true, "dumb") {
		t.Fatal("incorrect terminal selection")
	}
	if refreshInterval != 5*time.Second {
		t.Fatal(refreshInterval)
	}
}

func TestWatchRefresh(t *testing.T) {
	ticks := make(chan time.Time, 3)
	ticks <- time.Now().Add(-time.Minute)
	ticks <- time.Now().Add(time.Hour)
	ticks <- time.Now().Add(2 * time.Hour)
	close(ticks)
	var buf strings.Builder
	screen := func() reporting.Screen { return reporting.Screen{Width: 110, Height: 10} }
	view := func(id string) reporting.Snapshot {
		return reporting.Snapshot{Filtered: []*workflow.Record{{ID: id, Kind: workflow.Task}}}
	}
	calls := 0
	err := watch(context.Background(), &buf, view("old"), ticks, screen, func() (reporting.Snapshot, error) {
		calls++
		if calls == 1 {
			return reporting.Snapshot{}, errors.New("temporary")
		}
		return view("new"), nil
	})
	frames := strings.Split(buf.String(), "\x1b[H")
	if err != nil || calls != 2 || len(frames) != 4 || !strings.Contains(frames[1], "old") || !strings.Contains(frames[2], "old") || !strings.Contains(frames[2], "STALE") || !strings.Contains(frames[3], "new") || strings.Contains(frames[3], "STALE") || !strings.HasSuffix(frames[3], "\x1b[?25h\x1b[?1049l") {
		t.Fatalf("%v %q", err, frames)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWatchExit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if nextRefresh(ctx, nil, time.Now()) {
		t.Fatal("ignored cancellation")
	}
	if !errors.Is(watch(ctx, brokenWriter{}, reporting.Snapshot{}, nil, nil, nil), io.ErrClosedPipe) {
		t.Fatal("lost write failure")
	}
}

func TestLiveIntegrationMarker(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, integrationMarker)
	if err := os.MkdirAll(filepath.Dir(marker), 0700); err != nil {
		t.Fatal(err)
	}
	a := &workflow.Record{ID: "F-a", Kind: workflow.Feature, Worktree: dir, Extra: map[string]any{"Integration": "pending"}}
	b := &workflow.Record{ID: "I-b", Kind: workflow.Issue, Worktree: dir, Extra: map[string]any{"Integration": "pending"}}
	v := reporting.Snapshot{Filtered: []*workflow.Record{a, b}}
	if withLiveDetails(v).IntegrationActive[a] {
		t.Fatal("unrelated writer")
	}
	if err := os.WriteFile(marker, []byte(b.ID), 0600); err != nil {
		t.Fatal(err)
	}
	got := withLiveDetails(v).IntegrationActive
	if got[a] || !got[b] {
		t.Fatal("wrong parent")
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if withLiveDetails(v).IntegrationActive[b] {
		t.Fatal("stale marker")
	}
}
