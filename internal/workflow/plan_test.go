package workflow

import (
	"testing"
	"time"

	"ai-factory/internal/decisions"
)

func TestPlanApproval(t *testing.T) {
	p := &Record{Kind: Issue, ID: "I-demo", Body: "Investigation\n## Documentation impact\n- [ ] README", Extra: map[string]any{}}
	s := &Record{Kind: Solution, ID: p.ID + "/solution", Body: "Fix\n## Architecture impact\nNone: no boundary changes"}
	m := Records{p.ID: p, s.ID: s}
	if m.RequirePlan(p) == nil {
		t.Fatal("unreviewed")
	}
	digest, err := m.PlanDigest(p)
	if err != nil {
		t.Fatal(err)
	}
	approval, err := decisions.New("tester", "review", digest, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	p.ApprovePlan(approval)
	p.Body = "Investigation\n## Documentation impact\n- [x] README"
	if err = m.RequirePlan(p); err != nil {
		t.Fatal(err)
	}
	s.Body += "changed"
	if m.RequirePlan(p) == nil {
		t.Fatal("edited solution")
	}
	s.Body = "Fix\n## Architecture impact\nADR-missing"
	if _, err = m.PlanDigest(p); err == nil {
		t.Fatal("missing decision")
	}
}

func TestPlanAfterChecklist(t *testing.T) {
	if planText("scope\n## Documentation impact\nchecklist\n## More\nupdated") != "scope\n## More\nupdated" {
		t.Fatal("lost scope")
	}
}
