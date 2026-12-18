package decisions

import (
	"testing"
	"time"
)

func TestApprovalBindsContent(t *testing.T) {
	if _, e := New(" ", "PR", "digest", time.Now()); e == nil {
		t.Fatal("empty reviewer")
	}
	a, e := New("human", "PR", "digest", time.Now())
	if e != nil || !a.Valid("digest") || a.Valid("changed") {
		t.Fatal("approval mismatch")
	}
}
