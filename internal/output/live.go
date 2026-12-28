package output

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"

	"github.com/mattn/go-runewidth"
)

// Screen describes the current terminal, which can resize between frames.
type Screen struct {
	Width, Height int
	Color         bool
}

type priority int

const (
	urgent priority = iota
	failed
	active
)

type row struct {
	timers                                   string
	completed                                time.Time
	level                                    priority
	id, status, progress, branch, name, note string
}

func itemRow(d *workflow.Record, c counts) row {
	r := row{level: active, id: d.ID, status: string(d.Status), branch: d.Branch, name: d.Name}
	if c.total > 0 {
		r.progress = fmt.Sprintf("%d/%d", c.done, c.total)
	}
	var reasons []string
	if notice := planningNotice(d); notice != "" {
		r.level = urgent
		reasons = append(reasons, notice)
	}
	for _, note := range d.BlockedBy {
		if worktree.IsConflictNote(note) {
			r.level = urgent
			reasons = append(reasons, note)
		}
	}
	if failure := d.TestFailure(); failure != "" {
		r.level = min(r.level, failed)
		reasons = append(reasons, failure)
	}
	for _, note := range d.BlockedBy {
		if !worktree.IsConflictNote(note) {
			reasons = append(reasons, note)
		}
	}
	if d.Ready && len(reasons) == 0 {
		reasons = append(reasons, "ready")
	}
	r.note = strings.Join(reasons, ", ")
	return r
}

const recentLimit = 10

type tables struct {
	parents, open, done, notices []row
	alerts, totalDone            int
}

func (v Snapshot) tables() tables {
	var t tables
	progress := taskProgress(v.Items)
	for _, d := range v.Filtered {
		r := itemRow(d, progress[workflow.Parent(d.ID)])
		if d.Kind.Parent() && d.Status != workflow.Done {
			t.parents = append(t.parents, v.timedRow(d, v.parentRow(d, r)))
			continue
		}
		if d.Kind != workflow.Task {
			if r.level <= failed {
				t.notices = append(t.notices, r)
			}
			continue
		}
		r = v.timedRow(d, r)
		if d.Status == workflow.Done {
			r.completed = d.CompletedAt()
			if r.completed.IsZero() {
				r.completed = v.LegacyTimes[d]
			}
			t.done = append(t.done, r)
		} else {
			t.open = append(t.open, r)
		}
	}
	t.totalDone = len(t.done)
	sort.SliceStable(t.done, func(i, j int) bool {
		a, b := t.done[i], t.done[j]
		if a.completed.Equal(b.completed) {
			return a.id < b.id
		}
		return a.completed.After(b.completed)
	})
	t.done = t.done[:min(len(t.done), recentLimit)]
	sort.SliceStable(t.parents, func(i, j int) bool { return t.parents[i].level < t.parents[j].level })
	sort.SliceStable(t.open, func(i, j int) bool { return t.open[i].level < t.open[j].level })
	t.addNotices(v.Trees)
	return t
}

func (t *tables) addNotices(trees []worktree.Tree) {
	for _, w := range trees {
		if w.NeedsAttention() {
			t.notices = append(t.notices, row{level: urgent, id: "worktree", branch: w.Branch, status: w.State, name: w.Path, note: w.State})
		}
	}
	for _, group := range [][]row{t.parents, t.open, t.done, t.notices} {
		for _, r := range group {
			if r.level <= failed {
				t.alerts++
			}
		}
	}
}

func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control) {
			return ' '
		}
		return r
	}, s)
}

func cell(s string, width int) string {
	s = runewidth.Truncate(safe(s), width, "…")
	return s + strings.Repeat(" ", max(0, width-runewidth.StringWidth(s)))
}

func shortID(raw string, width int) string {
	label := safe(raw)
	size := runewidth.StringWidth(label)
	if size <= width {
		return label
	}
	tail := min(9, width/2)
	return runewidth.Truncate(label, width-tail, "…") + runewidth.TruncateLeft(label, size-tail, "")
}

func (r row) line(width int) string {
	if width < 72 && r.timers != "" {
		return strings.Join([]string{shortID(r.id, min(18, max(9, width/4))), r.status, r.timers, r.note, r.name}, " ")
	}
	if r.timers != "" {
		r.note = strings.TrimSpace(r.timers + "  " + r.note)
	}
	// Put actionable text first on compact displays.
	if width < 72 {
		return strings.TrimSpace(strings.Join([]string{r.note, r.id, r.status, r.progress, r.branch, r.name}, " "))
	}
	id := min(42, width/4)
	label := shortID(r.id, id)
	left := cell(label, id) + "  " + cell(r.status, 18) + "  " + cell(r.progress, 5) + "  "
	if width >= 105 {
		left += cell(r.branch, 14) + "  "
	}
	detail := r.name
	if width < 105 && r.branch != "" {
		detail = "[" + r.branch + "]  " + detail
	}
	if r.note != "" {
		detail = r.note + "  " + detail
	}

	return left + detail
}

func (s Screen) style(level priority) string {
	if !s.Color {
		return ""
	}
	switch level {
	case branchReady:
		return "\x1b[92m"
	case branchPending:
		return "\x1b[94m"
	case branchDiverged:
		return "\x1b[38;5;208m"
	case branchMerged:
		return "\x1b[90m"
	case urgent:
		return "\x1b[97;41m"
	case failed:
		return "\x1b[30;43m"
	}
	return ""
}

// Frame replaces the previous view, including rows that disappeared.
func (s Screen) Frame(v Snapshot, updated time.Time, refreshErr error) string {
	t := v.tables()
	var b strings.Builder
	b.WriteString("\x1b[H")
	width := max(1, s.Width-1)
	height := max(1, s.Height)
	line := func(text string, level priority) {
		if height <= 0 {
			return
		}
		style := s.style(level)
		b.WriteString(style)
		b.WriteString(cell(text, width))
		if style != "" {
			b.WriteString("\x1b[0m")
		}
		b.WriteString("\x1b[K")
		height--
		if height > 0 {
			b.WriteString("\r\n")
		}
	}
	base := ""
	if len(v.Trees) > 0 {
		base = "  Base unknown"
		if v.Ref != "" {
			base = fmt.Sprintf("  %s @ %.10s", v.Base, v.Ref)
		}
	}
	line(fmt.Sprintf("AIF  %d alerts  %d/%d done%s  Ctrl+C exit  5s%s", t.alerts, t.totalDone, t.totalDone+len(t.open), v.branchSummary(), base), active)
	if refreshErr != nil {
		line("STALE  "+refreshErr.Error(), urgent)
	}
	if len(t.notices) > 0 && height >= 10 {
		line(fmt.Sprintf("Attention required (%d)", len(t.notices)), active)
	}
	for _, r := range t.notices {
		if height <= 2 && s.Height >= 6 {
			break
		}
		line(r.line(width), r.level)
	}
	v.drawBranches(width, height, updated, line)
	t.drawParents(width, height, updated, line)
	t.draw(width, height, updated, line)
	b.WriteString("\x1b[J")
	return b.String()
}

func (t tables) draw(width, height int, updated time.Time, line func(string, priority)) {
	headings := width >= 72 && height >= 6
	slots := max(0, height-2)
	if headings {
		slots -= 2
	}
	openSize := max(1, len(t.open))
	doneSize := max(1, len(t.done))
	// Reserve room for both tables, then give spare lines to the larger one.
	openSlots := min(openSize, max((slots+1)/2, slots-doneSize))
	doneSlots := min(doneSize, slots-openSlots)
	// Spend only spare rows on whitespace. The gap between tables comes first.
	spare := slots - openSlots - doneSlots
	draw := func(title string, rows []row, n int) {
		line(sectionTitle(title, rows, n, width, updated), active)
		if headings {
			line((row{id: "ID", status: "ACTIVITY", progress: "TASKS", branch: "BRANCH", name: "ELAPSED / TOTAL  NOTES / NAME"}).line(width), active)
			if spare >= 4 {
				line("", active)
			}
		}
		if n == 0 {
			return
		}
		if len(rows) == 0 {
			line("No matching tasks", active)
			return
		}
		for _, r := range rows[:min(n, len(rows))] {
			line(r.line(width), r.level)
		}
	}
	if spare >= 2 {
		line("", active)
	}
	draw("Open tasks", t.open, openSlots)
	if spare >= 1 {
		line("", active)
	}
	draw("Done tasks", t.done, doneSlots)
}

func planningNotice(d *workflow.Record) string {
	if count := d.PendingCount(); count > 0 {
		return fmt.Sprintf("Pending questions (%d)", count)
	}
	if d.Status == workflow.PendingReview || d.Status == workflow.ChangesRequested {
		if d.Metadata("ReviewEscalation") != "" {
			return "Review limit reached, human input required"
		}
		if d.Status == workflow.ChangesRequested {
			return "Return findings to implementer"
		}
		return "Independent review needed"
	}
	if d.Status == workflow.WaitingApproval {
		return "Plan approval"
	}
	if d.ApprovalNeeded() {
		return "Approval needed"
	}
	return ""
}

func sectionTitle(title string, rows []row, n, width int, updated time.Time) string {
	count := fmt.Sprint(len(rows))
	if n < len(rows) {
		count = fmt.Sprintf("%d of %d", n, len(rows))
	}
	label := fmt.Sprintf("%s (%s)  Last updated at %s", title, count, updated.Format("15:04:05"))
	if width < 48 {
		label = title + "  " + updated.Format("15:04:05")
	}
	return label + "  " + strings.Repeat("─", max(0, width-len(label)-2))
}
