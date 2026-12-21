package workflow

import (
	"strings"
	"testing"
	"time"

	"ai-factory/internal/decisions"
)

func planningRecords() (Records, *Record, *Record, *Record) {
	p := &Record{ID: "F-x", Kind: Feature, Status: Planning, Extra: map[string]any{}, Body: "## Architecture impact\nNone: local"}
	question := func(id string) *Record {
		return &Record{ID: p.ID + id, Kind: Decision, Status: Proposed, Name: "Scope?", Extra: map[string]any{"DecisionType": "question"}, Body: "## Question\nScope?\n## Decision\n\n## Consequences\nImpact"}
	}
	a, b := question("/D-001"), question("/D-002")
	return Records{p.ID: p, a.ID: a, b.ID: b}, p, a, b
}

func TestQuestionSubmission(t *testing.T) {
	m, p, a, b := planningRecords()
	m.UpdateQuestions(p)
	if p.Status != WaitingDecision || m.Submit(p) == nil || m.ApprovalRequired(p.ID) == nil {
		t.Fatal("unanswered")
	}
	for _, args := range [][3]string{{" ", "person", "source"}, {"yes", "", "source"}, {"yes", "person", " "}, {"## Decision", "person", "source"}} {
		if m.Resolve(a, args[0], args[1], args[2], Accepted, "", time.Now()) == nil {
			t.Fatal(args)
		}
	}
	if err := m.Resolve(a, "yes", "person", "source", Accepted, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if p.Status != WaitingDecision || !strings.Contains(a.Body, "yes\n\n## Consequences\nImpact") {
		t.Fatal(p, a)
	}
	if err := m.Resolve(b, "out of scope", "person", "source", Rejected, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if p.Status != Planning || m.Submit(p) != nil || p.Status != WaitingApproval || m.CheckPlanning(p) != nil {
		t.Fatal(p)
	}
	approval, _ := decisions.New("person", "plan", p.Metadata("SubmittedDigest"), time.Now())
	p.ApprovePlan(approval)
	p.Status = TODO
	if err := m.RequirePlan(p); err != nil {
		t.Fatal(err)
	}
	a.Body += "edit"
	if m.RequirePlan(p) == nil || m.Resolved(a) {
		t.Fatal("edited answer")
	}
	delete(m, a.ID)
	if m.RequirePlan(p) == nil {
		t.Fatal("removed question")
	}
}

func TestQuestionReplacement(t *testing.T) {
	m, p, a, b := planningRecords()
	replace := func(d *Record, id string) error {
		return m.Resolve(d, "see other question", "person", "ref", Superseded, id, time.Now())
	}
	if replace(a, "missing") == nil || replace(a, a.ID) == nil || replace(a, b.ID) != nil {
		t.Fatal("replacement")
	}
	if replace(b, a.ID) == nil || m.Resolved(a) || m.Submit(p) == nil {
		t.Fatal("cycle or pending replacement")
	}
	if err := m.Resolve(b, "answer", "person", "ref", Accepted, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if !m.Resolved(a) || m.Submit(p) != nil {
		t.Fatal("resolved chain")
	}
	b.Extra["Reference"] = "changed"
	if m.Resolved(a) || m.CheckPlanning(p) == nil {
		t.Fatal("edited reference")
	}
}
