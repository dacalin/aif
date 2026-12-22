package workflow

import (
	"ai-factory/internal/decisions"
	"testing"
)

func approvedADRs() (Records, *Record, *Record, *Record) {
	m := Records{}
	for _, id := range []string{"a", "b", "c"} {
		d := &Record{ID: id, Kind: ADR, Extra: map[string]any{}}
		d.Approve(decisions.Approval{Reviewer: "owner", Reference: "PR", Digest: d.ApprovalDigest()})
		m[id] = d
	}
	return m, m["a"], m["b"], m["c"]
}

func TestSupersession(t *testing.T) {
	m, a, b, c := approvedADRs()
	if m.Supersede(a, a) == nil || m.Supersede(a, nil) == nil {
		t.Fatal("invalid target")
	}
	b.Body = "edited"
	if m.Supersede(a, b) == nil || a.Status != Accepted {
		t.Fatal("stale approval")
	}
	b.Body = ""
	if m.Supersede(a, b) != nil || m.Supersede(b, c) != nil || m.ValidateSupersession() != nil || a.SupersededBy != "b" || !a.validApproval() {
		t.Fatal("chain")
	}
	c.Status = Superseded
	c.SupersededBy = a.ID
	a.Supersedes = []string{c.ID}
	if m.ValidateSupersession() == nil {
		t.Fatal("cycle")
	}
}
func TestBrokenADRLinks(t *testing.T) {
	for _, change := range []func(*Record, *Record){
		func(a, b *Record) { a.Body = "edit" },
		func(a, b *Record) { a.SupersededBy = "missing" },
		func(a, b *Record) { b.Supersedes = nil },
		func(a, b *Record) { b.Supersedes = []string{"a", "a"} },
		func(a, b *Record) { b.Status = Rejected },
	} {
		m, a, b, _ := approvedADRs()
		if err := m.Supersede(a, b); err != nil {
			t.Fatal(err)
		}
		change(a, b)
		if m.ValidateSupersession() == nil {
			t.Fatal("accepted inconsistent ADRs")
		}
	}
}
