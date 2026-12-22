package workflow

import (
	"testing"
	"time"
)

func reviewExample() (Records, *Record, ReviewReport) {
	p := &Record{Kind: Feature, ID: "F-test", Extra: map[string]any{"Tested": "code", "Integration": "passed"}}
	task := &Record{ID: p.ID + "/T-001", Kind: Task, Status: Done, Extra: map[string]any{"Unit": "passed", "Tested": "code"}}
	m := Records{p.ID: p, task.ID: task}
	p.AwaitReview(time.Unix(1, 0), 7)
	r := ReviewReport{Reviewer: "fixture", Snapshot: "token"}
	for _, name := range ReviewRules() {
		r.Results = append(r.Results, ReviewResult{Rule: name, Verdict: "pass", Evidence: "fixture evidence"})
	}
	return m, p, r
}

func TestReviewOutcomes(t *testing.T) {
	m, p, r := reviewExample()
	check := func(want Status) {
		t.Helper()
		got, err := m.ReviewOutcome(p.ID, r, "token")
		if got != want || (err != nil) != (want == "") {
			t.Fatal(got, err, want)
		}
	}
	check(Accepted)
	r.Results[0], r.Results[1] = r.Results[1], r.Results[0]
	check("")
	r.Results[0], r.Results[1] = r.Results[1], r.Results[0]
	r.Results[0].Verdict = "pending"
	check(Proposed)
	r.Results[1].Verdict = "fail"
	check("")
	f := ReviewFinding{Task: p.ID + "/T-001", Location: "test:1", Finding: "race", Risk: "flaky", Correction: "wait", Verification: "repeat"}
	for _, severity := range []string{"Critical", "Major", "Minor"} {
		f.Severity = severity
		r.Results[1].Findings = []ReviewFinding{f}
		check(Rejected)
	}
	r.Results[1].Verdict = "pass"
	check("")
	r.Results[1].Findings[0].Severity = "Suggestion"
	check(Proposed)
	r.Results[0].Verdict = "pass"
	check(Accepted)
	r.Results[1].Findings[0].Task = "F-other/T-001"
	check("")
}

func TestReviewInvalid(t *testing.T) {
	for _, change := range []func(*ReviewReport){
		func(r *ReviewReport) { r.Results = r.Results[:2] },
		func(r *ReviewReport) { r.Results[1].Rule = r.Results[0].Rule },
		func(r *ReviewReport) { r.Results[1].Evidence = " " },
		func(r *ReviewReport) { r.Results[2].Verdict = "unknown" },
		func(r *ReviewReport) { r.Snapshot = "old" },
		func(r *ReviewReport) { r.Reviewer = "" },
	} {
		m, p, r := reviewExample()
		change(&r)
		if _, err := m.ReviewOutcome(p.ID, r, "token"); err == nil {
			t.Fatal(r)
		}
	}
}

func TestReviewScope(t *testing.T) {
	m, p, _ := reviewExample()
	stamp := m.ReviewStamp(p, "code")
	if m.ReviewStamp(p, "edit") == stamp {
		t.Fatal("source")
	}
	for _, d := range m {
		d.Body += "extra"
		if m.ReviewStamp(p, "code") == stamp {
			t.Fatal(d.ID)
		}
		d.Body = ""
	}
	for _, kind := range []Kind{Decision, ADR, Solution} {
		d := &Record{Kind: kind, ID: p.ID + "/D-001"}
		if kind == ADR {
			d.ID = "ADR-X"
			d.Extra = map[string]any{"Work": p.ID}
		}
		m[d.ID] = d
		before := m.ReviewStamp(p, "code")
		d.Body = "changed"
		if m.ReviewStamp(p, "code") == before {
			t.Fatal(kind)
		}
		delete(m, d.ID)
	}
	p.AwaitReview(time.Unix(2, 0), 7)
	if m.ReviewStamp(p, "code") == stamp {
		t.Fatal("new cycle")
	}
}

func TestReviewBudget(t *testing.T) {
	m, p, r := reviewExample()
	for n := 1; n <= 7; n++ {
		if err := m.ReviewReady(p, "code", 7); err != nil {
			t.Fatal(n, err)
		}
		d := m.ReviewRecord(p, r, Rejected, "body", time.Unix(int64(n), 0))
		if p.Status != ChangesRequested || m.ExpectedPhase(p) != ChangesRequested {
			t.Fatal(p)
		}
		m[d.ID] = d
		p.Extra["ReviewHistory"] = m.ReviewHistory(p.ID)
		if err := m.CheckReviewHistory(p); err != nil {
			t.Fatal(err)
		}
		p.AwaitReview(time.Unix(int64(n+1), 0), 7)
	}
	if m.ReviewReady(p, "code", 7) == nil {
		t.Fatal("eighth review")
	}
	m[p.ID+"/R-001"].Body += "edit"
	if m.CheckReviewHistory(p) == nil {
		t.Fatal("history edit")
	}
}

func TestScopedReviewPolicy(t *testing.T) {
	m, p, r := reviewExample()
	policy := ReviewPolicy{Names: append(DefaultReviews(), "audit"), Advisory: map[string]bool{"audit": true}}
	r.Results = append(r.Results, ReviewResult{Rule: "documentation-consistency", Verdict: "pass", Evidence: "API matches"})
	if _, err := m.EvaluateReview(p.ID, r, "token", policy); err == nil {
		t.Fatal("missing advisory result")
	}
	r.Results = append(r.Results, ReviewResult{Rule: "audit", Verdict: "pending", Evidence: "missing environment"})
	if got, err := m.EvaluateReview(p.ID, r, "token", policy); err != nil || got != Accepted {
		t.Fatal(got, err)
	}
	r.Results[3].Verdict = "pending"
	if got, err := m.EvaluateReview(p.ID, r, "token", policy); err != nil || got != Proposed {
		t.Fatal(got, err)
	}
	r.Results[4].Rule = "other"
	if _, err := m.EvaluateReview(p.ID, r, "token", policy); err == nil {
		t.Fatal("wrong scope")
	}
}
