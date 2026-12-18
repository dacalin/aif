package workflow

import "testing"

func TestAttention(t *testing.T) {
	for status, want := range map[Status]bool{Proposed: true, Accepted: true, Rejected: false, Superseded: false} {
		d := Record{Kind: ADR, Status: status}
		if d.ApprovalNeeded() != want {
			t.Error(status)
		}
	}
	d := Record{Kind: Task, BlockedBy: []string{"F-demo/T-001"}, Extra: map[string]any{}}
	if d.ApprovalNeeded() {
		t.Fatal("ordinary dependency")
	}
	d.BlockedBy = append(d.BlockedBy, "ADR-design", "CONFLICT")
	for _, stage := range []string{"Unit", "Integration"} {
		d.Extra[stage] = "failed"
		if !d.ApprovalNeeded() || d.TestFailure() != stage+" tests failed" {
			t.Fatal(stage)
		}
		d.Extra[stage] = "passed"
		if d.TestFailure() != "" {
			t.Fatal("stale failure")
		}
	}
}
