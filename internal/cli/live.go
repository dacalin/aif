package cli

import (
	"context"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	reporting "ai-factory/internal/output"
	"ai-factory/internal/workflow"

	"golang.org/x/term"
)

const integrationMarker = "aif/.lock/integration"

const refreshInterval = 5 * time.Second

func liveStatus(cmd string, json, terminal bool, termName string) bool {
	return cmd == "status" && !json && terminal && termName != "dumb"
}

func terminalScreen() reporting.Screen {
	w, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 || h <= 0 {
		w, h = 80, 24
	}
	return reporting.Screen{Width: w, Height: h, Color: os.Getenv("NO_COLOR") == ""}
}

func (app *App) watchStatus(id string, initial reporting.Snapshot) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()
	var fetch fetchState
	app.fetchUpdate(ctx, &fetch, &initial)
	return watch(ctx, os.Stdout, withLiveDetails(initial), ticker.C, terminalScreen, func() (reporting.Snapshot, error) {
		view, err := app.refreshStatus(id)
		if err == nil {
			app.fetchUpdate(ctx, &fetch, &view)
		}
		return withLiveDetails(view), err
	})
}

func watch(ctx context.Context, w io.Writer, view reporting.Snapshot, ticks <-chan time.Time, screen func() reporting.Screen, refresh func() (reporting.Snapshot, error)) error {
	// Use the alternate screen so exit restores the user's scrollback.
	defer io.WriteString(w, "\x1b[0m\x1b[?25h\x1b[?1049l")
	if _, err := io.WriteString(w, "\x1b[?1049h\x1b[?25l"); err != nil {
		return err
	}
	updated := time.Now()
	var readErr error
	for {
		if _, err := io.WriteString(w, screen().Frame(view, updated, readErr)); err != nil {
			return err
		}
		// A slow collection can leave an old tick queued. Wait for a future tick.
		completed := time.Now()
		if !nextRefresh(ctx, ticks, completed) {
			return nil
		}
		next, err := refresh()
		readErr = err
		if err == nil {
			view, updated = next, time.Now()
		}
	}
}

func nextRefresh(ctx context.Context, ticks <-chan time.Time, completed time.Time) bool {
	for {
		select {
		case <-ctx.Done():
			return false
		case tick, ok := <-ticks:
			if !ok {
				return false
			}
			if tick.After(completed) {
				return ctx.Err() == nil
			}
		}
	}
}

// A pending integration can outlive a failed pre-check. Only report activity
// for the parent marked by the writer. Never persist dashboard estimates.
func withLiveDetails(view reporting.Snapshot) reporting.Snapshot {
	view.LegacyTimes = make(map[*workflow.Record]time.Time)
	view.IntegrationActive = make(map[*workflow.Record]bool)
	for _, d := range view.Filtered {
		if d.Kind.Parent() && d.Evidence("Integration").Outcome == "pending" {
			id, err := os.ReadFile(filepath.Join(d.Worktree, integrationMarker))
			view.IntegrationActive[d] = err == nil && string(id) == d.ID
		}
		if d.Kind != workflow.Task || d.Status != workflow.Done || !d.CompletedAt().IsZero() {
			continue
		}
		if info, err := os.Stat(filepath.Join(d.Worktree, d.Path)); err == nil {
			view.LegacyTimes[d] = info.ModTime()
		}
	}
	return view
}
