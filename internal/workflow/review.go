package workflow

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"ai-factory/internal/decisions"
)

func ReviewRules() []string {
	return []string{"integration-test-quality", "unit-test-quality", "plan-compliance"}
}

func DefaultReviews() []string { return append(ReviewRules(), "documentation-consistency") }

type ReviewPolicy struct {
	Names    []string
	Advisory map[string]bool
}

type ReviewReport struct {
	Snapshot string         `json:"snapshot"`
	Reviewer string         `json:"reviewer"`
	Results  []ReviewResult `json:"results"`
}

type ReviewResult struct {
	Rule     string          `json:"rule"`
	Verdict  string          `json:"verdict"`
	Evidence string          `json:"evidence"`
	Findings []ReviewFinding `json:"findings"`
}

type ReviewFinding struct {
	Severity     string `json:"severity"`
	Task         string `json:"task"`
	Location     string `json:"location"`
	Finding      string `json:"finding"`
	Risk         string `json:"risk"`
	Correction   string `json:"correction"`
	Verification string `json:"verification"`
}

func blank(fields ...string) bool {
	for _, s := range fields {
		if strings.TrimSpace(s) == "" {
			return true
		}
	}
	return false
}

func (m Records) validateFinding(id string, f ReviewFinding) error {
	if blank(f.Finding, f.Risk, f.Correction, f.Verification, f.Location) {
		return fmt.Errorf("incomplete finding for %s", f.Task)
	}
	t := m[f.Task]
	if t == nil || t.Kind != Task || Parent(t.ID) != id {
		return fmt.Errorf("unknown affected task %q", f.Task)
	}
	switch f.Severity {
	case "Critical", "Major", "Minor", "Suggestion":
		return nil
	}
	return fmt.Errorf("invalid severity %q", f.Severity)
}

func (m Records) validateResult(id string, r ReviewResult) error {
	if blank(r.Evidence) {
		return fmt.Errorf("missing evidence for %s", r.Rule)
	}
	blocking := false
	for _, f := range r.Findings {
		if err := m.validateFinding(id, f); err != nil {
			return err
		}
		if f.Severity != "Suggestion" {
			blocking = true
		}
	}
	if blocking && r.Verdict == "fail" || !blocking && (r.Verdict == "pass" || r.Verdict == "pending") {
		return nil
	}
	return fmt.Errorf("invalid verdict or inconsistent findings for %s", r.Rule)
}

func (m Records) ReviewOutcome(id string, r ReviewReport, stamp string) (Status, error) {
	return m.EvaluateReview(id, r, stamp, ReviewPolicy{Names: ReviewRules()})
}

func (m Records) EvaluateReview(id string, r ReviewReport, stamp string, policy ReviewPolicy) (Status, error) {
	names := policy.Names
	if blank(r.Reviewer, r.Snapshot) || r.Snapshot != stamp {
		return "", fmt.Errorf("missing reviewer or stale review snapshot")
	}
	if len(r.Results) != len(names) {
		return "", fmt.Errorf("expected %d review results", len(names))
	}
	outcome := Accepted
	for i, result := range r.Results {
		if result.Rule != names[i] {
			return "", fmt.Errorf("expected %s at position %d", names[i], i+1)
		}
		if err := m.validateResult(id, result); err != nil {
			return "", err
		}
		if policy.Advisory[result.Rule] {
			continue
		}
		if result.Verdict == "fail" {
			outcome = Rejected
		}
		if result.Verdict == "pending" && outcome == Accepted {
			outcome = Proposed
		}
	}
	return outcome, nil
}

// ReviewStamp binds a read-only review to the source tested and the local
// records the reviewer read. Exclude verdicts that are written by the review.
func (m Records) ReviewStamp(p *Record, source string) string {
	var parts []string
	for _, d := range m.Sorted() {
		if d == p || d.Kind == Review || (Parent(d.ID) != p.ID && d.Work() != p.ID) {
			continue
		}
		parts = append(parts, d.ApprovalDigest(), string(d.Status), strings.Join(d.DependsOn, ","), d.Metadata("Digest"))
	}
	return decisions.Digest(p.ApprovalDigest(), p.Metadata("PlanDigest"), p.Metadata("ReviewCycle"), parts, source)
}

func (p *Record) SyncReviewEscalation(limit int) {
	rounds, _ := p.Extra["ReviewRound"].(int)
	if rounds >= limit && p.Metadata("ReviewOutcome") != string(Accepted) {
		p.Extra["ReviewEscalation"] = "human review required"
	} else {
		delete(p.Extra, "ReviewEscalation")
	}
}

func (p *Record) AwaitReview(now time.Time, limit int, names ...string) {
	if len(names) == 0 {
		names = ReviewRules()
	}
	p.Status = PendingReview
	p.Extra["ReviewCycle"] = now.UTC().Format(time.RFC3339Nano)
	delete(p.Extra, "ReviewOutcome")
	p.SyncReviewEscalation(limit)
	for _, name := range names {
		delete(p.Extra, "Review-"+name)
		delete(p.Extra, "Evidence-"+name)
	}
}

func (m Records) ReviewReady(p *Record, source string, limit int) error {
	if !p.Kind.Parent() || p.Status != PendingReview {
		return fmt.Errorf("expected Pending Review after passing integration tests")
	}
	if err := m.CanClose(p, source); err != nil {
		return err
	}
	if len(m.Children(p.ID, Review)) >= limit {
		return fmt.Errorf("review limit (%d) reached, human intervention required", limit)
	}
	return nil
}

func (m Records) ReviewRecord(p *Record, r ReviewReport, outcome Status, body string, now time.Time) *Record {
	n := len(m.Children(p.ID, Review)) + 1
	d := &Record{ID: fmt.Sprintf("%s/R-%03d", p.ID, n), Kind: Review, Status: outcome, Name: fmt.Sprintf("Independent review %d", n),
		Path: filepath.ToSlash(filepath.Join(filepath.Dir(p.Path), "reviews", fmt.Sprintf("review-%03d.md", n))),
		Body: body, Extra: map[string]any{"Reviewer": r.Reviewer, "Snapshot": r.Snapshot, "ReviewedAt": now.UTC().Format(time.RFC3339Nano)}}
	p.Extra["ReviewOutcome"] = string(outcome)
	p.Extra["ReviewRound"] = n
	p.Status = PendingReview
	switch outcome {
	case Rejected:
		p.Status = ChangesRequested
	case Accepted:
		p.Status = IntegrationTests
	}
	return d
}

func (m Records) ExpectedPhase(p *Record) Status {
	phase := m.Phase(p.ID)
	if phase == IntegrationTests && p.Evidence("Integration").Passed() && p.Metadata("ReviewCycle") != "" {
		switch Status(p.Metadata("ReviewOutcome")) {
		case Rejected:
			return ChangesRequested
		case Accepted:
			return IntegrationTests
		default:
			return PendingReview
		}
	}
	return phase
}

func (m Records) ReviewHistory(id string) string {
	var history string
	for _, d := range m.Children(id, Review) {
		history = decisions.Digest(history, d.ApprovalDigest(), string(d.Status), []string{d.Metadata("Reviewer"), d.Metadata("ReviewedAt")}, d.Metadata("Snapshot"))
	}
	return history
}

func (m Records) CheckReviewHistory(p *Record) error {
	reviews := m.Children(p.ID, Review)
	n, _ := p.Extra["ReviewRound"].(int)
	if len(reviews) != n || m.ReviewHistory(p.ID) != p.Metadata("ReviewHistory") {
		return fmt.Errorf("missing or changed review history for %s", p.ID)
	}
	return nil
}
