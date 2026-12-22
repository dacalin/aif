package workflow

import (
	"fmt"
	"strings"

	"ai-factory/internal/decisions"
)

// The integration checklist is filled in after implementation. Keep every
// other section, including sections following the checklist, in the digest.
func planText(body string) string {
	var text strings.Builder
	skip := false
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "## ") {
			skip = strings.TrimSpace(line) == "## Documentation impact"
		}
		if !skip {
			text.WriteString(line + "\n")
		}
	}
	return strings.TrimSpace(text.String())
}

func (m Records) PlanDigest(p *Record) (string, error) {
	item, err := m.Item(p.ID)
	if err != nil {
		return "", err
	}
	if err := m.requireAnswers(p.ID); err != nil {
		return "", err
	}
	body := planText(p.Body)
	for _, d := range m.Children(p.ID, Decision) {
		if d.Question() {
			body += "\x00" + d.resolutionDigest()
		}
	}
	impact := body
	if s := item.Solution; s != nil {
		impact = s.Body
		body += "\x00" + s.ApprovalDigest()
	}
	if err := m.checkImpact(p.ID, impact); err != nil {
		return "", err
	}
	return decisions.Digest(p.ID, p.Name, p.Description, p.Components, body), nil
}

func (m Records) checkImpact(id, body string) error {
	assessment := impactSection(body)
	if assessment == "" {
		return fmt.Errorf("document architecture impact for %s", id)
	}
	linked := false
	for _, d := range m {
		if d.Kind != ADR || d.Work() != id || d.Status != Accepted && d.Status != Superseded {
			continue
		}
		if !d.Approved() || !strings.Contains(assessment, d.ID) {
			return fmt.Errorf("architecture impact must reference approved %s", d.ID)
		}
		linked = true
	}
	if linked {
		return nil
	}
	if reason, ok := strings.CutPrefix(assessment, "None:"); ok && strings.TrimSpace(reason) != "" {
		return nil
	}
	return fmt.Errorf("architecture impact for %s requires an approved ADR ID or None: REASON", id)
}

func (p *Record) ApprovePlan(a decisions.Approval) {
	p.Extra["PlanReviewer"] = a.Reviewer
	p.Extra["PlanReference"] = a.Reference
	p.Extra["PlanApprovedAt"] = a.ApprovedAt
	p.Extra["PlanDigest"] = a.Digest
}

func (m Records) RequirePlan(p *Record) error {
	if p.Status.PlanningStage() {
		return fmt.Errorf("missing or stale plan approval for %s (%s)", p.ID, p.Status)
	}
	digest, err := m.PlanDigest(p)
	if err != nil {
		return err
	}
	a := decisions.Approval{Reviewer: p.Metadata("PlanReviewer"), Reference: p.Metadata("PlanReference"), Digest: p.Metadata("PlanDigest")}
	if !a.Valid(digest) {
		return fmt.Errorf("missing or stale plan approval for %s", p.ID)
	}
	return nil
}

func impactSection(body string) string {
	var lines []string
	inside := false
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "## ") {
			if inside {
				break
			}
			inside = strings.TrimSpace(line) == "## Architecture impact"
		} else if inside {
			lines = append(lines, line)
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
