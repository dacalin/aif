package workflow

import (
	"fmt"
	"path/filepath"
)

func (m Records) Validate() error {
	blocked := map[string][]string{}
	for _, a := range m.Sorted() {
		if a.Question() && !m.Resolved(a) {
			id := Parent(a.ID)
			blocked[id] = append(blocked[id], a.ID)
		}
		if a.Kind == ADR && !a.Approved() {
			blocked[a.Work()] = append(blocked[a.Work()], a.ID)
		}
	}
	state := map[string]int{}
	var visit func(*Record) error
	visit = func(d *Record) error {
		if state[d.ID] == 1 {
			return fmt.Errorf("dependency cycle at %s", d.ID)
		}
		if state[d.ID] == 2 {
			return nil
		}
		state[d.ID] = 1
		d.BlockedBy = nil
		for _, dep := range d.DependsOn {
			x := m[dep]
			if x == nil || x.Kind != "task" || Parent(dep) != Parent(d.ID) {
				return fmt.Errorf("%s: invalid dependency %s", d.Path, dep)
			}
			if err := visit(x); err != nil {
				return err
			}
			if x.Status != "Done" {
				d.BlockedBy = append(d.BlockedBy, dep)
			}
		}
		if err := m.validateParent(d, blocked); err != nil {
			return err
		}
		state[d.ID] = 2
		return d.validStatus()
	}
	for _, d := range m.Sorted() {
		if err := visit(d); err != nil {
			return err
		}
	}
	return nil
}

func (m Records) validateTask(d *Record, blocked map[string][]string) error {
	taskID, err := ParseTaskID(d.ID)
	if err != nil {
		return err
	}
	p := m[taskID.Work]
	if p == nil || !p.Kind.Parent() || filepath.Dir(p.Path) != filepath.Dir(d.Path) {
		return fmt.Errorf("%s: missing parent", d.Path)
	}
	if d.Status == "Done" && len(d.BlockedBy) > 0 {
		return fmt.Errorf("%s: incomplete dependencies", d.Path)
	}
	d.BlockedBy = append(d.BlockedBy, blocked[p.ID]...)
	d.Ready = !p.Status.PlanningStage() && d.Status == TODO && len(d.BlockedBy) == 0
	return nil
}

func (m Records) validateParent(d *Record, blocked map[string][]string) error {
	if d.Kind == "feature" || d.Kind == "issue" {
		if filepath.Base(filepath.Dir(d.Path)) != d.ID || Parent(d.ID) != d.ID {
			return fmt.Errorf("%s: directory must match ID", d.Path)
		}
	}
	if d.Kind == "adr" {
		work := d.Work()
		if m[work] == nil || !m[work].Kind.Parent() {
			return fmt.Errorf("%s: unknown work item", d.Path)
		}
	}
	if d.Kind.Parent() {
		d.BlockedBy = append(d.BlockedBy, blocked[d.ID]...)
	}
	if d.Question() {
		return m.validateQuestion(d)
	}
	if d.Kind == "task" {
		return m.validateTask(d, blocked)
	}
	return nil
}

func (m Records) validateQuestion(d *Record) error {
	p := m[Parent(d.ID)]
	if p == nil || !p.Kind.Parent() || filepath.Dir(p.Path) != filepath.Dir(d.Path) {
		return fmt.Errorf("invalid question parent for %s", d.ID)
	}
	return nil
}

// ValidateDecisionTypes prevents open legacy questions from silently becoming notes.
func (m Records) ValidateDecisionTypes() error {
	for _, d := range m {
		if d.Kind != Decision {
			continue
		}
		p := m[Parent(d.ID)]
		if p == nil || p.Status == Done {
			continue
		}
		if d.Question() || d.Status == Accepted && (d.Metadata("DecisionType") == "routine" || d.Metadata("DecisionType") == "") {
			continue
		}
		return fmt.Errorf("classify %s as a planning question or accepted routine decision before migration", d.ID)
	}
	return nil
}
