package worktree

import (
	"os"
	"testing"
	"time"
)

func TestHistoryClock(t *testing.T) {
	start := time.Unix(100, 0)
	h := History{Started: start}
	h.Set(start, "Reviewing", "agent", "", "")
	now := start.Add(time.Hour)
	if !h.Current.Stale(now) || h.Current.Stale(start.Add(time.Minute)) {
		t.Fatal(h)
	}
	h.Set(now, "Running Checks", "command", "", "")
	h.Set(now.Add(time.Second), "Fixing Checks", "state", "", "failed")
	h.Set(now.Add(time.Minute), "Done", "state", "", "")
	if h.Total(now.Add(time.Hour)) != 3660000 || h.Past[0].Outcome != "interrupted" || h.Past[1].Outcome != "failed" || h.Past[0].Run == h.Past[1].Run {
		t.Fatal(h)
	}
	if (History{}).Total(now) != -1 {
		t.Fatal("invented history")
	}
}

func TestClockIsolation(t *testing.T) {
	c := Clock{t.TempDir(), "one"}
	h, err := c.Load("F-1/T-001")
	if err != nil {
		t.Fatal(err)
	}
	h.Set(time.Now(), "Implementing", "agent", "", "")
	if err = c.Save(h); err != nil {
		t.Fatal(err)
	}
	old := c.path(h.ID)
	c.Root = "two"
	if other, e := c.Load(h.ID); e != nil || other.Current.Run != "" {
		t.Fatal(other, e)
	}
	if all, e := c.All(); e != nil || len(all) != 1 || all[0].Current.Run != h.Current.Run {
		t.Fatal(all, e)
	}
	if err = os.WriteFile(old, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = c.All(); err == nil {
		t.Fatal("missing error")
	}
}

func TestHandoffStopsSource(t *testing.T) {
	start := time.Unix(100, 0)
	h := History{Started: start}
	h.Set(start.Add(time.Minute), "Handed off", "state", "", "")
	if h.Total(start.Add(time.Hour)) != 60000 {
		t.Fatal(h)
	}
}
