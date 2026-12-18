package workflow

import "fmt"

// WorkItem groups records whose completion and archive status change together.
// Features use a plan. Issues also require a solution.
type WorkItem struct {
	Parent   *Record
	Tasks    []*Record
	Solution *Record
}

func (m Records) Item(id string) (WorkItem, error) {
	p := m[id]
	if p == nil || !p.Kind.Parent() {
		return WorkItem{}, fmt.Errorf("expected a feature or issue: %s", id)
	}
	item := WorkItem{Parent: p, Tasks: m.Children(id, Task)}
	if p.Kind == Issue {
		item.Solution = m[id+"/solution"]
		if item.Solution == nil || item.Solution.Kind != Solution {
			return WorkItem{}, fmt.Errorf("missing solution for %s", id)
		}
	}
	return item, nil
}

func (m Records) Close(p *Record, stamp string) ([]*Record, error) {
	item, err := m.Item(p.ID)
	if err != nil {
		return nil, err
	}
	if err = m.CanClose(p, stamp); err != nil {
		return nil, err
	}
	p.Status = Done
	changed := []*Record{p}
	if item.Solution != nil {
		item.Solution.Status = Done
		changed = append(changed, item.Solution)
	}
	return changed, nil
}
