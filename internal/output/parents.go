package output

import (
	"fmt"
	"strings"
	"time"

	"ai-factory/internal/workflow"
)

func (v Snapshot) parentRow(d *workflow.Record, r row) row {
	if r.progress == "" {
		r.progress = "0/0"
	}
	switch d.Status {
	case workflow.PendingReview, workflow.ChangesRequested:
		if v.ReviewMaxRounds > 0 && d.Metadata("ReviewEscalation") == "" {
			round, _ := d.Extra["ReviewRound"].(int)
			if d.Status == workflow.PendingReview {
				round++
			}
			if round > 0 {
				r.note = fmt.Sprintf("Round %d/%d  %s", round, v.ReviewMaxRounds, r.note)
			}
		}
	case workflow.IntegrationTests:
		if r.note == "" {
			r.note = integrationActivity(d, v.IntegrationActive[d])
		}
	}
	return r
}

func integrationActivity(d *workflow.Record, activeRun bool) string {
	evidence := d.Evidence("Integration")
	switch evidence.Outcome {
	case "pending":
		if activeRun {
			return "Integration in progress"
		}
		return "No integration result"
	case "passed":
		if !evidence.Passed() {
			return "Recheck integration"
		}
		if d.Metadata("ReviewOutcome") == string(workflow.Accepted) {
			return "Review passed"
		}
		return "Integration passed"
	case "":
		return "Ready for integration"
	default:
		return "Check integration result"
	}
}

// Keep at least one parent visible on short screens. Reserve space for both
// task tables and their first rows whenever possible.
func (t tables) drawParents(width, height int, updated time.Time, line func(string, priority)) {
	if len(t.parents) == 0 || height <= 0 {
		return
	}
	headings := width >= 72 && height >= 9
	slots := height - 5
	if headings {
		slots--
	}
	n := min(len(t.parents), max(1, slots))
	if height >= 4 {
		line(sectionTitle("Features & issues", t.parents, n, width, updated), active)
	}
	if headings {
		line((row{id: "ID", status: "STATUS", progress: "TASKS", branch: "BRANCH", name: "ELAPSED / TOTAL  ACTIVITY / NAME"}).line(width), active)
	}
	for _, r := range t.parents[:n] {
		line(r.parentLine(width), r.level)
	}
}

func (r row) parentLine(width int) string {
	if width >= 72 {
		return r.line(width)
	}
	detail := r.status + " " + r.timers + " " + r.note
	if r.status == string(workflow.IntegrationTests) && r.note != "" {
		detail = r.timers + " " + r.note
	}
	return strings.TrimSpace(shortID(r.id, max(6, width/4)) + " " + r.progress + " " + detail + " " + r.name)
}
