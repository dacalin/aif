package worktree

import "testing"

func TestAttention(t *testing.T) {
	for state, want := range map[string]bool{"inaccessible": true, "unknown ancestry": true, "local changes": false, "unconfirmed": false} {
		if (Tree{State: state}).NeedsAttention() != want {
			t.Error(state)
		}
	}
	if !IsConflictNote("CONFLICT") || !IsConflictNote("deleted in dev") || IsConflictNote("F-demo/T-001") {
		t.Error("wrong conflict classification")
	}
}
