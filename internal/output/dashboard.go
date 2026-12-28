package output

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"ai-factory/internal/workflow"
	"ai-factory/internal/worktree"
)

func Dashboard(out io.Writer, ws []worktree.Tree, base, ref string, includeMerged bool, items, filtered []*workflow.Record, activities ...map[*workflow.Record]Activity) {
	t := tabwriter.NewWriter(out, 0, 4, 3, ' ', 0)
	defer t.Flush()
	if len(ws) > 0 {
		if ref == "" {
			fmt.Fprintln(out, "Base unknown — configure git.base or --base")
		} else {
			fmt.Fprintf(out, "Base %s @ %.10s\n", base, ref)
		}
		for _, w := range ws {
			if w.State == "integrated" && !includeMerged {
				continue
			}
			fmt.Fprintf(t, "%s\t%s\t%s\n", w.Branch, w.State, w.Path)
		}
		fmt.Fprintln(t)
	}
	fmt.Fprintln(t, "ID\tSTATUS\tTASKS\tBRANCH\tNAME\tNOTES")
	progressByID := taskProgress(items)
	for _, d := range filtered {
		progress := ""
		if d.Kind.Parent() {
			c := progressByID[d.ID]
			progress = fmt.Sprintf("%d/%d", c.done, c.total)
		}
		note := strings.Join(d.BlockedBy, ", ")
		if d.Ready {
			note = "ready"
		}
		label := string(d.Status)
		if len(activities) > 0 {
			if a, ok := activities[0][d]; ok {
				label = a.Phase
				note = safe(a.clocks() + " " + a.info() + " " + note)
			}
		}
		fmt.Fprintf(t, "%s\t%s\t%s\t%s\t%s\t%s\n", d.ID, label, progress, d.Branch, d.Name, note)
	}
}

type counts struct{ done, total int }

func taskProgress(items []*workflow.Record) map[string]counts {
	progressByID := map[string]counts{}
	seen := map[string]bool{}
	for _, task := range items {
		if task.Kind != workflow.Task || seen[task.ID] {
			continue
		}
		seen[task.ID] = true
		id := workflow.Parent(task.ID)
		c := progressByID[id]
		c.total++
		if task.Status == workflow.Done && !slices.Contains(task.BlockedBy, "CONFLICT") {
			c.done++
		}
		progressByID[id] = c
	}
	return progressByID
}

type Snapshot struct {
	Activity          map[*workflow.Record]Activity
	Branches          []worktree.Branch
	Pending           int
	FetchWarning      string
	ReviewMaxRounds   int
	IntegrationActive map[*workflow.Record]bool
	LegacyTimes       map[*workflow.Record]time.Time
	Base, Ref         string
	Trees             []worktree.Tree
	Items, Filtered   []*workflow.Record
	IncludeMerged     bool
}
