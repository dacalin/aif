// Package workflow owns work records, transitions and dependency policies.
package workflow

import "fmt"

type Status string

const (
	PendingReview    Status = "Pending Review"
	ChangesRequested Status = "Changes Requested"
	Planning         Status = "Planning"
	WaitingDecision  Status = "Waiting Decision"
	WaitingApproval  Status = "Waiting Approval"
	TODO             Status = "TODO"
	Working          Status = "Working"
	UnitTesting      Status = "Unit Testing"
	FixingTests      Status = "Fixing Tests"
	IntegrationTests Status = "Integration Tests"
	Done             Status = "Done"
	Accepted         Status = "Accepted"
	Proposed         Status = "Proposed"
	Superseded       Status = "Superseded"
	Rejected         Status = "Rejected"
)

type Kind string

const (
	Review   Kind = "review"
	Feature  Kind = "feature"
	Issue    Kind = "issue"
	Task     Kind = "task"
	Solution Kind = "solution"
	ADR      Kind = "adr"
	Decision Kind = "decision"
)

func (k Kind) Parent() bool { return k == Feature || k == Issue }
func (d *Record) validStatus() error {
	switch d.Kind {
	case Feature, Issue, Task, Solution:
		switch d.Status {
		case TODO, Working, UnitTesting, FixingTests, Done:
			return nil
		case PendingReview, ChangesRequested, Planning, WaitingDecision, WaitingApproval, IntegrationTests:
			if d.Kind.Parent() {
				return nil
			}
		}
	case Review, Decision, ADR:
		switch d.Status {
		case Proposed, Accepted, Superseded, Rejected:
			return nil
		}
	default:
		return fmt.Errorf("%s: unknown kind", d.Path)
	}
	return fmt.Errorf("%s: invalid status %s", d.Path, d.Status)
}
