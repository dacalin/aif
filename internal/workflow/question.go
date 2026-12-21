package workflow

import (
	"fmt"
	"strings"
	"time"

	"ai-factory/internal/decisions"
)

func (s Status) PlanningStage() bool {
	return s == Planning || s == WaitingDecision || s == WaitingApproval
}

func (d *Record) Question() bool {
	return d.Kind == Decision && d.Metadata("DecisionType") == "question"
}

// A resolution covers both the proposed question and the recorded response.
func (d *Record) resolutionDigest() string {
	return decisions.Digest(d.ApprovalDigest(), string(d.Status), d.Metadata("Replacement"), nil,
		strings.Join([]string{d.Metadata("Reviewer"), d.Metadata("Reference"), d.Metadata("ApprovedAt")}, "\x00"))
}

func (d *Record) resolved() bool {
	if d.Status == Proposed || d.Metadata("ApprovedAt") == "" {
		return false
	}
	a := decisions.Approval{Reviewer: d.Metadata("Reviewer"), Reference: d.Metadata("Reference"), Digest: d.Metadata("Digest")}
	return a.Valid(d.resolutionDigest())
}

func (m Records) Resolved(d *Record) bool {
	seen := map[string]bool{}
	for d != nil && d.Question() && !seen[d.ID] && d.resolved() {
		if d.Status != Superseded {
			return d.Status == Accepted || d.Status == Rejected
		}
		seen[d.ID] = true
		next := d.Metadata("Replacement")
		if Parent(next) != Parent(d.ID) {
			return false
		}
		d = m[next]
	}
	return false
}

func (m Records) PendingQuestions(id string) []*Record {
	var pending []*Record
	for _, d := range m.Children(id, Decision) {
		if d.Question() && !m.Resolved(d) {
			pending = append(pending, d)
		}
	}
	return pending
}

func (m Records) requireAnswers(id string) error {
	var questions []string
	for _, d := range m.PendingQuestions(id) {
		questions = append(questions, d.ID+"  "+d.Name)
	}
	if len(questions) > 0 {
		return fmt.Errorf("unresolved decisions for %s:\n  %s\nresolve each question before plan approval or implementation", id, strings.Join(questions, "\n  "))
	}
	return nil
}

func (p *Record) clearApproval() {
	for _, key := range []string{"PlanDigest", "PlanReviewer", "PlanReference", "PlanApprovedAt", "SubmittedDigest"} {
		delete(p.Extra, key)
	}
}

func (m Records) UpdateQuestions(p *Record) {
	p.clearApproval()
	p.Status = Planning
	if len(m.PendingQuestions(p.ID)) > 0 {
		p.Status = WaitingDecision
	}
	for _, key := range []string{"Integration", "Tested", "UnitCoverage"} {
		delete(p.Extra, key)
	}
}

// Resolve records an explicit human answer. A superseded question stays pending
// while its replacement is unanswered, including through a chain of replacements.
func (m Records) Resolve(d *Record, answer, by, ref string, status Status, replacement string, now time.Time) error {
	p := m[Parent(d.ID)]
	if !d.Question() || p == nil || !p.Kind.Parent() || p.Status == Done {
		return fmt.Errorf("expected a planning question on an open feature or issue")
	}
	if err := m.checkReplacement(d, status, replacement); err != nil {
		return err
	}
	a, err := decisions.New(by, ref, d.ApprovalDigest(), now)
	if err != nil {
		return fmt.Errorf("provide --by NAME and --ref REFERENCE for the answer")
	}
	body, err := answerBody(d.Body, answer)
	if err != nil {
		return err
	}
	d.Body = body
	d.Approve(a)
	d.Status = status
	delete(d.Extra, "Replacement")
	if replacement != "" {
		d.Extra["Replacement"] = replacement
	}
	d.Extra["Digest"] = d.resolutionDigest()
	m.UpdateQuestions(p)
	return nil
}

func (m Records) checkReplacement(d *Record, status Status, id string) error {
	if status == Accepted || status == Rejected {
		if id != "" {
			return fmt.Errorf("only superseded decisions have replacements")
		}
		return nil
	}
	if status != Superseded || id == "" {
		return fmt.Errorf("choose Accepted, Rejected or Superseded with --replacement ID")
	}
	seen := map[string]bool{d.ID: true}
	for id != "" {
		next := m[id]
		if next == nil || !next.Question() || Parent(id) != Parent(d.ID) || seen[id] {
			return fmt.Errorf("invalid or cyclic replacement %s", id)
		}
		seen[id] = true
		id = next.Metadata("Replacement")
	}
	return nil
}

func answerBody(body, answer string) (string, error) {
	answer = strings.TrimSpace(strings.ReplaceAll(answer, "\r\n", "\n"))
	if answer == "" || hasSection(answer) {
		return "", fmt.Errorf("provide a nonempty --answer without section headings")
	}
	lines := strings.Split(body, "\n")
	start, end := -1, len(lines)
	for i, line := range lines {
		if strings.TrimSpace(line) == "## Decision" {
			if start >= 0 {
				return "", fmt.Errorf("duplicate Decision section")
			}
			start = i + 1
		} else if start >= 0 && end == len(lines) && strings.HasPrefix(line, "## ") {
			end = i
		}
	}
	if start < 0 {
		return "", fmt.Errorf("missing Decision section")
	}
	result := append(lines[:start:start], "", answer, "")
	return strings.Join(append(result, lines[end:]...), "\n"), nil
}

func (m Records) Submit(p *Record) error {
	if !p.Kind.Parent() || p.Status == Done {
		return fmt.Errorf("expected open feature or issue")
	}
	if err := m.ApprovalRequired(p.ID); err != nil {
		return err
	}
	digest, err := m.PlanDigest(p)
	if err != nil {
		return err
	}
	p.clearApproval()
	p.Extra["SubmittedDigest"] = digest
	p.Status = WaitingApproval
	return nil
}

func hasSection(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "## ") {
			return true
		}
	}
	return false
}

func (m Records) CheckPlanning(p *Record) error {
	if p.Status == WaitingApproval {
		if err := m.ApprovalRequired(p.ID); err != nil {
			return err
		}
		digest, err := m.PlanDigest(p)
		if err != nil {
			return err
		}
		if p.Metadata("SubmittedDigest") != digest {
			return fmt.Errorf("stale submission for %s, run aif plan submit %s", p.ID, p.ID)
		}
	}
	if (p.Status == WaitingDecision) != (len(m.PendingQuestions(p.ID)) > 0) {
		return fmt.Errorf("inconsistent pending decisions for %s", p.ID)
	}
	return nil
}
