package workflow

import "strings"

// ApprovalNeeded includes tasks blocked by a decision, even with other dependencies.
func (d *Record) ApprovalNeeded() bool {
	if d.Kind == ADR {
		return !d.Approved()
	}
	for _, id := range d.BlockedBy {
		if strings.HasPrefix(id, "ADR-") {
			return true
		}
	}
	return false
}

func (d *Record) TestFailure() string {
	if d.Evidence("Integration").Outcome == "failed" {
		return "Integration tests failed"
	}
	if d.Evidence("Unit").Outcome == "failed" {
		return "Unit tests failed"
	}
	if d.Status == FixingTests {
		return "Tests failed"
	}
	return ""
}

func (d *Record) PendingCount() int {
	n := 0
	if d.Kind.Parent() {
		for _, id := range d.BlockedBy {
			if strings.HasPrefix(id, d.ID+"/D-") {
				n++
			}
		}
	}
	return n
}
