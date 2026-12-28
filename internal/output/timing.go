package output

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"
)

type Activity struct {
	ID        string   `json:"id"`
	Checkout  string   `json:"worktree"`
	Phase     string   `json:"phase"`
	Source    string   `json:"source"`
	Detail    string   `json:"detail"`
	Elapsed   int64    `json:"elapsed_ms"`
	Total     int64    `json:"total_ms"`
	Completed int      `json:"completed"`
	Selected  int      `json:"selected"`
	Active    []string `json:"active"`
}

func Current(h worktree.History, now time.Time) Activity {
	s := h.Current
	a := Activity{ID: h.ID, Checkout: h.Checkout, Phase: s.Phase, Source: s.Source, Detail: s.Detail, Elapsed: -1, Total: h.Total(now), Completed: s.Completed, Selected: s.Selected, Active: s.Active}
	switch {
	case s.Stale(now):
		a.Phase = "Interrupted"
		a.Detail = s.Phase
		a.Active = nil
	case s.Phase == "Done" || s.Phase == "Handed off":
		a.Elapsed = 0
	case !s.Start.IsZero():
		a.Elapsed = max(0, now.Sub(s.Start).Milliseconds())
	}
	return a
}

func (a Activity) info() string {
	if a.Selected > 0 && a.Phase == "Running Checks" {
		return fmt.Sprintf("%d/%d %s", a.Completed, a.Selected, strings.Join(a.Active, ", "))
	}
	return a.Detail
}

func clock(ms int64) string {
	if ms < 0 {
		return "?"
	}
	return (time.Duration(ms) * time.Millisecond).Truncate(time.Second).String()
}

func (a Activity) clocks() string {
	return clock(a.Elapsed) + " / " + clock(a.Total)
}

func (v Snapshot) timedRow(d *workflow.Record, r row) row {
	a, ok := v.Activity[d]
	if !ok {
		return r
	}
	if a.Phase == "Fixing Checks" || a.Phase == "Interrupted" {
		r.level = min(r.level, failed)
	}
	if d.Kind.Parent() && a.Phase == "Reviewing" && d.Status == workflow.PendingReview {
		r.note = strings.Replace(r.note, "Independent review needed", "Independent review", 1)
	}
	if a.Phase != "Await integration" && a.Phase != "Integration passed" && a.Phase != "Review passed" {
		r.status = a.Phase
	}
	if d.Status == workflow.TODO && r.note == "ready" {
		r.note = ""
	}
	r.timers = a.clocks()
	r.note = strings.TrimSpace(a.info() + "  " + r.note)
	return r
}

type Metric struct {
	Attempts int   `json:"attempts"`
	Failures int   `json:"failures"`
	Total    int64 `json:"total_ms"`
	Mean     int64 `json:"mean_ms"`
	Max      int64 `json:"max_ms"`
}
type Metrics map[string]Metric

func (m Metrics) add(name string, ms int64, outcome string) {
	v := m[name]
	v.Attempts++
	if outcome == "failed" || outcome == "fail" {
		v.Failures++
	}
	v.Total += ms
	v.Max = max(v.Max, ms)
	v.Mean = v.Total / int64(v.Attempts)
	m[name] = v
}

type TimingStats struct {
	Activity
	Phases     Metrics `json:"phases"`
	Incomplete int     `json:"incomplete"`
}
type Stats struct {
	Items []TimingStats `json:"items"`
	Rules Metrics       `json:"rules"`
}

func Statistics(hist []worktree.History, id string, now time.Time) Stats {
	out := Stats{Items: []TimingStats{}, Rules: Metrics{}}
	for _, h := range hist {
		if id != "" && h.ID != id && workflow.Parent(h.ID) != id {
			continue
		}
		item := TimingStats{Activity: Current(h, now), Phases: Metrics{}}
		if item.Phase == "Interrupted" {
			item.Incomplete++
		}
		for _, s := range h.Past {
			if s.Outcome == "interrupted" {
				item.Incomplete++
				continue
			}
			if s.Phase == "Done" {
				continue
			}
			item.Phases.add(s.Phase, max(0, s.End.Sub(s.Start).Milliseconds()), s.Outcome)
			for _, r := range s.Rules {
				out.Rules.add(r.Name, r.Millis, r.Outcome)
			}
		}
		out.Items = append(out.Items, item)
	}
	sort.SliceStable(out.Items, func(i, j int) bool { return out.Items[i].ID < out.Items[j].ID })
	return out
}

func (m Metrics) print(w io.Writer, title string) {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	sort.SliceStable(names, func(i, j int) bool { return m[names[i]].Total > m[names[j]].Total })
	fmt.Fprintf(w, "%s\tRUNS\tFAIL\tTOTAL(ms)\tMEAN(ms)\tMAX(ms)\n", title)
	for _, name := range names {
		v := m[name]
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\n", safe(name), v.Attempts, v.Failures, v.Total, v.Mean, v.Max)
	}
}
func (s Stats) Print(out io.Writer) {
	if len(s.Items) == 0 {
		fmt.Fprintln(out, "No local timing history")
		return
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	defer w.Flush()
	for _, item := range s.Items {
		fmt.Fprintf(w, "%s  %s  %s  elapsed / total %s  incomplete %d\n", safe(item.ID), safe(item.Checkout), safe(item.Phase), item.clocks(), item.Incomplete)
		item.Phases.print(w, "PHASE")
		fmt.Fprintln(w)
	}
	if len(s.Rules) > 0 {
		s.Rules.print(w, "RULE")
	}
}
