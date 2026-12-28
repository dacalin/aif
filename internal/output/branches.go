package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"ai-factory/internal/worktree"
)

const (
	branchReady priority = active + 1 + iota
	branchPending
	branchDiverged
	branchMerged
)

func branchColor(status string) priority {
	switch status {
	case worktree.Ready:
		return branchReady
	case worktree.Pending:
		return branchPending
	case worktree.Diverged, worktree.Possible:
		return branchDiverged
	case worktree.Merged, worktree.Cleanup:
		return branchMerged
	case worktree.Unknown, worktree.Conflicts:
		return urgent
	case worktree.Dirty:
		return failed
	default:
		return active
	}
}

func distance(n int) string {
	if n < 0 {
		return "?"
	}
	return fmt.Sprint(n)
}

func Branches(out io.Writer, v Snapshot) {
	base := safe(v.Base)
	if v.Ref == "" {
		base += " (unknown)"
	}
	fmt.Fprintf(out, "Branches & worktrees  %d pending merge  Base %s\n", v.Pending, base)
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "BRANCH\tSTATUS\tAHEAD\tBEHIND\tLOCAL\tWORKTREE")
	for _, b := range v.Branches {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", safe(b.Name), b.Status, distance(b.Ahead), distance(b.Behind), b.Local, safe(b.Path))
	}
	w.Flush()
}

func branchLine(width int, name, status, ahead, behind, local, path string) string {
	if width < 72 {
		return fmt.Sprintf("%s %s +%s/-%s %s", shortID(name, max(6, width/3)), status, ahead, behind, local)
	}
	n := min(36, width/4)
	return cell(shortID(name, n), n) + "  " + cell(status, 16) + "  " + cell(ahead, 5) + "  " + cell(behind, 6) + "  " + cell(local, 7) + "  " + path
}

func (v Snapshot) drawBranches(width, height int, updated time.Time, line func(string, priority)) {
	if v.FetchWarning != "" {
		line(v.FetchWarning, urgent)
		height--
	}
	if len(v.Branches) == 0 || height < 8 {
		return
	}
	slots := min(height/3, height-6)
	headings := width >= 72 && slots >= 3
	if headings {
		slots--
	}
	n := min(len(v.Branches), slots-1)
	title := fmt.Sprintf("Branches & worktrees (%d)", n)
	if n < len(v.Branches) {
		title = fmt.Sprintf("Branches & worktrees (%d of %d)", n, len(v.Branches))
	}
	title += "  Last updated at " + updated.Format("15:04:05")
	line(title+"  "+strings.Repeat("─", max(0, width-len(title)-2)), active)
	if headings {
		line(branchLine(width, "BRANCH", "STATUS", "AHEAD", "BEHIND", "LOCAL", "WORKTREE"), active)
	}
	for _, b := range v.Branches[:n] {
		line(branchLine(width, b.Name, b.Status, distance(b.Ahead), distance(b.Behind), b.Local, b.Path), branchColor(b.Status))
	}
	if height >= 16 {
		line("", active)
	}
}

func (v Snapshot) branchSummary() string {
	if v.Branches == nil {
		return ""
	}
	return fmt.Sprintf("  %d pending merge", v.Pending)
}
