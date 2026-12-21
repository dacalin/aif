package workflow

import (
	"fmt"
	"strings"
)

// TaskID keeps task references scoped to their work item. Legacy local names
// remain readable even when they predate the numbered task convention.
type TaskID struct{ Work, Local string }

func ParseTaskID(id string) (TaskID, error) {
	work, local, ok := strings.Cut(id, "/")
	if !ok || work == "" || local == "" || strings.Contains(local, "/") {
		return TaskID{}, fmt.Errorf("invalid task ID %q", id)
	}
	return TaskID{work, local}, nil
}

func (id TaskID) String() string { return id.Work + "/" + id.Local }

func (m Records) NextTask(id string) TaskID {
	for n := 1; ; n++ {
		next := TaskID{id, fmt.Sprintf("T-%03d", n)}
		if m[next.String()] == nil {
			return next
		}
	}
}

func (m Records) ApprovalRequired(id string) error {
	if err := m.requireAnswers(id); err != nil {
		return err
	}
	for _, d := range m {
		if d.Kind == ADR && d.Work() == id && !d.Approved() {
			return fmt.Errorf("human approval required for %s", d.ID)
		}
	}
	return nil
}

func (d *Record) Start() error {
	if d.Kind != Task || d.Status == Done || len(d.BlockedBy) > 0 {
		return fmt.Errorf("task unavailable, blocked by %v", d.BlockedBy)
	}
	if d.Status == TODO {
		d.Status = Working
	}
	d.Ready = false
	return nil
}
