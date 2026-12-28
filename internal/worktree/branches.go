package worktree

import (
	"sort"
	"strings"

	"ai-factory/internal/documents"
	"ai-factory/internal/git"
	"ai-factory/internal/workflow"
)

const (
	Unknown   = "Unknown"
	Conflicts = "Conflicts"
	Possible  = "Possibly merged"
	Diverged  = "Diverged"
	Dirty     = "Uncommitted"
	Active    = "In progress"
	Pending   = "Pending merge"
	Ready     = "Ready to merge"
	Merged    = "Merged"
	Cleanup   = "Cleanup needed"
)

type Branch struct {
	Name       string `json:"branch"`
	Head       string `json:"head"`
	Path       string `json:"worktree"`
	Status     string `json:"status"`
	Ahead      int    `json:"ahead"`
	Behind     int    `json:"behind"`
	Local      string `json:"local"`
	Pending    bool   `json:"pending"`
	Integrated bool   `json:"merged"`
}

type progress struct{ active, reviewed bool }

func (p *progress) observe(d *workflow.Record) {
	if !d.Kind.Parent() {
		return
	}
	if d.Status != workflow.Done || d.Metadata("ReviewOutcome") != string(workflow.Accepted) || !d.Evidence("Integration").Passed() {
		p.active = true
	} else {
		p.reviewed = true
	}
}

type comparisonKey struct{ base, head string }
type Inventory struct {
	cache    map[comparisonKey]git.Comparison
	progress map[comparisonKey]progress
}

func (inv *Inventory) compare(ref, head string) git.Comparison {
	key := comparisonKey{ref, head}
	if c, ok := inv.cache[key]; ok {
		return c
	}
	c := git.Compare(ref, head)
	if !c.Unknown {
		if inv.cache == nil || len(inv.cache) > 4096 {
			inv.cache = map[comparisonKey]git.Comparison{}
		}
		inv.cache[key] = c
	}
	return c
}

// Branches joins every local ref with its checkouts, including detached HEADs.
func (inv *Inventory) Branches(base, ref string, trees []Tree, items []*workflow.Record) ([]Branch, error) {
	heads, err := git.LocalHeads()
	if err != nil {
		return nil, err
	}
	result := []Branch{}
	seen := map[string]bool{}
	for i, w := range trees {
		seen[w.Branch] = true
		allowCleanup := i > 0 && w.State != "locked" && w.Branch != "(detached)" && !baseBranch(base, w.Branch)
		result = append(result, inv.branch(w, ref, items, allowCleanup))
	}
	for _, head := range heads {
		if !seen[head.Name] {
			result = append(result, inv.branch(Tree{Branch: head.Name, Head: head.Commit}, ref, items, false))
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		a, b := result[i], result[j]
		if a.Priority() != b.Priority() {
			return a.Priority() < b.Priority()
		}
		return a.Name < b.Name
	})
	return result, nil
}

func baseBranch(base, branch string) bool {
	return branch == base || strings.HasSuffix(base, "/"+branch)
}

func (inv *Inventory) branch(w Tree, ref string, items []*workflow.Record, cleanup bool) Branch {
	c := inv.compare(ref, w.Head)
	b := Branch{Name: w.Branch, Head: w.Head, Path: w.Path, Ahead: c.Ahead, Behind: c.Behind, Local: "-"}
	if w.Path != "" {
		b.Local = w.localState()
	}
	var p progress
	for _, d := range items {
		if d.Worktree == w.Path && w.Path != "" && d.Status != workflow.Done {
			p.observe(d)
		}
	}
	if !p.active && c.Behind == 0 && c.Ahead > 0 && !w.Dirty {
		p = inv.committedProgress(ref, w.Head)
	}
	b.Integrated = c.Ahead == 0 && !c.Unknown
	b.Pending = c.Ahead > 0 && !c.Equivalent
	b.Status = classify(c, w, p, cleanup)
	return b
}

func (w Tree) localState() string {
	switch {
	case w.State == "inaccessible":
		return "Unknown"
	case w.Dirty:
		return "Dirty"
	case w.State == "locked":
		return "Locked"
	default:
		return "Clean"
	}
}

func classify(c git.Comparison, w Tree, p progress, cleanup bool) string {
	switch {
	case w.Unmerged || c.Conflict:
		return Conflicts
	case c.Unknown || w.NeedsAttention():
		return Unknown
	case c.Equivalent:
		return Possible
	case c.Ahead > 0 && c.Behind > 0:
		return Diverged
	case w.Dirty:
		return Dirty
	default:
		return aheadState(c.Ahead, cleanup, p)
	}
}

func aheadState(ahead int, cleanup bool, p progress) string {
	switch {
	case ahead == 0 && cleanup:
		return Cleanup
	case ahead == 0:
		return Merged
	case p.active:
		return Active
	case p.reviewed:
		return Ready
	default:
		return Pending
	}
}

func (b Branch) Priority() int {
	switch b.Status {
	case Conflicts:
		return 0
	case Unknown:
		return 1
	case Ready:
		return 2
	case Pending, Diverged:
		return 3
	case Merged:
		return 5
	default:
		return 4
	}
}

// Only changed parent records can establish readiness. This also covers
// branches that no longer have a checkout.
func (inv *Inventory) committedProgress(ref, head string) progress {
	key := comparisonKey{ref, head}
	if p, ok := inv.progress[key]; ok {
		return p
	}
	raw, err := git.Run(".", "diff", "--name-only", "--no-renames", "--diff-filter=AM", "-z", ref, head, "--", "aif/features", "aif/issues")
	if err != nil {
		return progress{}
	}
	p := progress{}
	for _, path := range strings.Split(raw, "\x00") {
		if !strings.HasSuffix(path, "/plan.md") && !strings.HasSuffix(path, "/investigation.md") {
			continue
		}
		body, err := git.Run(".", "show", head+":"+path)
		if err != nil {
			return progress{}
		}
		doc, err := documents.Parse(path, []byte(body+"\n"))
		if err != nil {
			return progress{}
		}
		p.observe(doc)
	}
	if inv.progress == nil || len(inv.progress) > 4096 {
		inv.progress = map[comparisonKey]progress{}
	}
	inv.progress[key] = p
	return p
}
