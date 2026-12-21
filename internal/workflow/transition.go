package workflow

import (
	"fmt"
	"time"
)

type TestEvidence struct{ Outcome, Fingerprint string }

func (d *Record) Evidence(stage string) TestEvidence {
	return TestEvidence{d.Metadata(stage), d.Metadata("Tested")}
}

func (e TestEvidence) Passed() bool              { return e.Outcome == "passed" && e.Fingerprint != "" }
func (e TestEvidence) Current(stamp string) bool { return e.Passed() && e.Fingerprint == stamp }

func (d *Record) BeginUnit() error {
	if d.Kind != Task || len(d.BlockedBy) > 0 || (d.Status != Working && d.Status != UnitTesting && d.Status != FixingTests) {
		return fmt.Errorf("start an unblocked task for unit tests")
	}
	d.Status = UnitTesting
	d.Extra["Unit"] = "pending"
	delete(d.Extra, "UnitCoverage")
	delete(d.Extra, "Tested")
	return nil
}

func (d *Record) RecordTest(stage string, err error, stamp string) {
	if err != nil {
		d.Extra[stage] = "failed"
		d.Status = FixingTests
		delete(d.Extra, "Tested")
		return
	}
	d.Extra[stage] = "passed"
	d.Extra["Tested"] = stamp
}

func (d *Record) CanFinish(stamp string) error {
	if d.Kind != Task || d.Status != UnitTesting || len(d.BlockedBy) > 0 || !d.Evidence("Unit").Current(stamp) {
		return fmt.Errorf("run unit tests on current source first")
	}
	return nil
}

func (d *Record) Finish(stamp string, at time.Time) error {
	if err := d.CanFinish(stamp); err != nil {
		return err
	}
	d.Status = Done
	d.Extra["CompletedAt"] = at.UTC().Format(time.RFC3339Nano)
	return nil
}

func (m Records) BeginIntegration(p *Record) error {
	tasks := m.Children(p.ID, Task)
	if e := m.ApprovalRequired(p.ID); e != nil {
		return e
	}
	if p.Status == Done || !p.Kind.Parent() || len(tasks) == 0 {
		return fmt.Errorf("finish all tasks for integration")
	}
	for _, t := range tasks {
		if t.Status != Done || !t.Evidence("Unit").Passed() {
			return fmt.Errorf("finish %s first", t.ID)
		}
	}
	delete(p.Extra, "UnitCoverage")
	p.Extra["Integration"] = "pending"
	delete(p.Extra, "Tested")
	p.Status = IntegrationTests
	return nil
}

func (m Records) CanClose(p *Record, stamp string) error {
	if e := m.ApprovalRequired(p.ID); e != nil {
		return e
	}
	if p.Status == Done || !p.Kind.Parent() || m.Phase(p.ID) != IntegrationTests || !p.Evidence("Integration").Current(stamp) {
		return fmt.Errorf("pass integration tests on current source first")
	}
	for _, t := range m.Children(p.ID, Task) {
		if !t.Evidence("Unit").Passed() {
			return fmt.Errorf("finish %s first", t.ID)
		}
	}
	return nil
}

func (m Records) Phase(id string) Status {
	tasks := m.Children(id, Task)
	completed := 0
	phase := TODO
	for _, t := range tasks {
		switch t.Status {
		case FixingTests:
			return FixingTests
		case UnitTesting:
			phase = UnitTesting
		case Done:
			completed++
			fallthrough
		case Working:
			if phase == TODO {
				phase = Working
			}
		}
	}
	if len(tasks) > 0 && completed == len(tasks) {
		if m[id].Evidence("Integration").Outcome == "failed" {
			return FixingTests
		}
		return IntegrationTests
	}
	return phase
}

func (m Records) StartTarget(d, p *Record) (*Record, error) {
	if e := m.ApprovalRequired(p.ID); e != nil {
		return nil, e
	}
	if d == p {
		d = m.nextTarget(p)
		if d == p {
			if phase := m.Phase(p.ID); phase == IntegrationTests || phase == FixingTests {
				return p, nil
			}
			return nil, fmt.Errorf("no ready tasks")
		}
	}
	if d.Kind != Task || d.Status == Done || len(d.BlockedBy) > 0 {
		return nil, fmt.Errorf("task unavailable, blocked by %v", d.BlockedBy)
	}
	return d, nil
}

func (m Records) Reopen(p, d *Record, reason string) ([]*Record, error) {
	if reason == "" || d != p && d.Kind != Task {
		return nil, fmt.Errorf("reopen ID --reason TEXT")
	}
	item, err := m.Item(p.ID)
	if err != nil {
		return nil, err
	}
	delete(p.Extra, "UnitCoverage")
	p.Extra["Reopened"] = reason
	delete(p.Extra, "Integration")
	delete(p.Extra, "Tested")
	var changed []*Record
	if p.Status == Done && item.Solution != nil {
		item.Solution.Status = Working
		changed = append(changed, item.Solution)
	}
	if d != p {
		changed = append(changed, reopenTasks(d, item.Tasks)...)
	}
	if !p.Status.PlanningStage() {
		p.Status = m.Phase(p.ID)
	}
	return append(changed, p), nil
}

func (m Records) nextTarget(p *Record) *Record {
	d := p
	for _, t := range m.Children(p.ID, Task) {
		if t.Status != TODO && t.Status != Done {
			d = t
			break
		}
		if d == p && t.Ready {
			d = t
		}
	}
	return d
}

func reopenTasks(d *Record, tasks []*Record) []*Record {
	var changed []*Record
	dependents := map[string][]*Record{}
	for _, t := range tasks {
		for _, dep := range t.DependsOn {
			dependents[dep] = append(dependents[dep], t)
		}
	}
	queue := []*Record{d}
	seen := map[string]bool{}
	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		if seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		t.Status = TODO
		if t == d && len(t.BlockedBy) == 0 {
			t.Status = Working
		}
		delete(t.Extra, "Unit")
		delete(t.Extra, "UnitCoverage")
		delete(t.Extra, "Tested")
		delete(t.Extra, "CompletedAt")
		changed = append(changed, t)
		queue = append(queue, dependents[t.ID]...)
	}
	return changed
}

// CompletedAt returns zero for tasks finished before completion times were recorded.
func (d *Record) CompletedAt() time.Time {
	if t, ok := d.Extra["CompletedAt"].(time.Time); ok {
		return t
	}
	t, _ := time.Parse(time.RFC3339Nano, d.Metadata("CompletedAt"))
	return t
}
