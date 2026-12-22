package workflow

import (
	"fmt"
	"slices"
)

// Supersede links two approved decisions without rewriting the signed content.
func (m Records) Supersede(old, next *Record) error {
	if old == next {
		return fmt.Errorf("cannot supersede an ADR with itself")
	}
	for _, d := range []*Record{old, next} {
		if d == nil || d.Kind != ADR || m[d.ID] != d || d.Status != Accepted || !d.Approved() {
			return fmt.Errorf("supersession requires two accepted ADRs with current human approvals")
		}
	}
	if err := m.ValidateSupersession(); err != nil {
		return err
	}
	old.Status = Superseded
	old.SupersededBy = next.ID
	next.Supersedes = append(next.Supersedes, old.ID)
	return nil
}

func (m Records) ValidateSupersession() error {
	for _, d := range m {
		if d.Kind != ADR {
			continue
		}
		if err := m.validatePredecessors(d); err != nil {
			return err
		}
		if d.Status == Superseded {
			if err := m.followReplacement(d); err != nil {
				return err
			}
		} else if d.SupersededBy != "" {
			return fmt.Errorf("%s must be Superseded", d.ID)
		}
	}
	return nil
}

func (m Records) validatePredecessors(d *Record) error {
	seen := map[string]bool{}
	for _, id := range d.Supersedes {
		old := m[id]
		if old == nil || old.Kind != ADR || old.SupersededBy != d.ID || seen[id] {
			return fmt.Errorf("invalid Supersedes link from %s to %s", d.ID, id)
		}
		seen[id] = true
	}
	return nil
}

func (m Records) followReplacement(d *Record) error {
	seen := map[string]bool{}
	for d.Status == Superseded {
		if seen[d.ID] {
			return fmt.Errorf("ADR supersession cycle at %s", d.ID)
		}
		seen[d.ID] = true
		if !d.validApproval() {
			return fmt.Errorf("stale historical approval for %s", d.ID)
		}
		next := m[d.SupersededBy]
		if next == nil || next.Kind != ADR || !slices.Contains(next.Supersedes, d.ID) {
			return fmt.Errorf("invalid SupersededBy link for %s", d.ID)
		}
		d = next
	}
	if d.Status != Accepted || !d.Approved() {
		return fmt.Errorf("replacement %s requires current approval", d.ID)
	}
	return nil
}
