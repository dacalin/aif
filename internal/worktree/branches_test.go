package worktree

import (
	"ai-factory/internal/git"
	"ai-factory/internal/workflow"
	"testing"
)

func TestIntegrationStates(t *testing.T) {
	for _, tc := range []struct {
		c       git.Comparison
		tree    Tree
		p       progress
		cleanup bool
		want    string
	}{
		{git.Comparison{}, Tree{}, progress{}, false, Merged},
		{git.Comparison{Behind: 1}, Tree{}, progress{}, true, Cleanup},
		{git.Comparison{}, Tree{Dirty: true}, progress{}, true, Dirty},
		{git.Comparison{Unknown: true}, Tree{}, progress{}, true, Unknown},
		{git.Comparison{Equivalent: true, Ahead: 1, Behind: 1}, Tree{}, progress{}, true, Possible},
		{git.Comparison{Conflict: true}, Tree{Dirty: true}, progress{}, false, Conflicts},
		{git.Comparison{Ahead: 2, Behind: 1}, Tree{}, progress{}, false, Diverged},
		{git.Comparison{Ahead: 2}, Tree{}, progress{}, false, Pending},
		{git.Comparison{Ahead: 2}, Tree{}, progress{reviewed: true}, false, Ready},
		{git.Comparison{Ahead: 2}, Tree{}, progress{active: true, reviewed: true}, false, Active},
	} {
		if got := classify(tc.c, tc.tree, tc.p, tc.cleanup); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
}
func TestReviewedProgress(t *testing.T) {
	d := &workflow.Record{Kind: workflow.Feature, Status: workflow.Done, Extra: map[string]any{"Integration": "passed", "Tested": "abc", "ReviewOutcome": "Accepted"}}
	var p progress
	p.observe(d)
	if !p.reviewed || p.active {
		t.Fatal(p)
	}
	d.Status = workflow.PendingReview
	p.observe(d)
	if !p.active {
		t.Fatal("unfinished work hidden")
	}
	if !unmerged(" M file\x00UU conflict\x00") || unmerged("?? UU file\x00") {
		t.Fatal("index")
	}
}

func TestDoneRequiresReviewAndIntegration(t *testing.T) {
	for _, tc := range []struct{ review, integration, stamp string }{
		{"", "passed", "abc"},
		{"Rejected", "passed", "abc"},
		{"Accepted", "failed", "abc"},
		{"Accepted", "passed", ""},
	} {
		var p progress
		p.observe(&workflow.Record{Kind: workflow.Feature, Status: workflow.Done, Extra: map[string]any{"ReviewOutcome": tc.review, "Integration": tc.integration, "Tested": tc.stamp}})
		if p.reviewed || !p.active || aheadState(1, false, p) == Ready {
			t.Errorf("incomplete evidence accepted: %+v", tc)
		}
	}
}
