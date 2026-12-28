package worktree

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	"ai-factory/internal/documents"
	"ai-factory/internal/git"
	"ai-factory/internal/workflow"

	"gopkg.in/yaml.v3"
)

func Committed(ref string) (workflow.Records, error) {
	m := workflow.Records{}
	if ref == "" {
		return m, nil
	}
	files, e := git.Markdown(ref)
	if e != nil {
		return nil, e
	}
	for path, raw := range files {
		d, e := documents.Parse(path, raw)
		if e != nil {
			return nil, e
		}
		if m[d.ID] != nil {
			return nil, fmt.Errorf("duplicate ID %s in %s", d.ID, ref)
		}
		m[d.ID] = d
	}
	return m, m.Validate()
}

func Digest(d *workflow.Record) string {
	if d == nil {
		return ""
	}
	b, err := yaml.Marshal(d)
	if err != nil {
		panic(err)
	} // Parsed records have already been checked for YAML compatibility.
	return fmt.Sprintf("%x", sha256.Sum256(append(b, []byte(d.Path+d.Body)...)))
}

type View struct {
	Base, Ref     string
	IncludeMerged bool
	Handoffs      map[string]map[string]string
}

func (v View) Aggregate(ws []Tree) ([]*workflow.Record, error) {
	base, err := Committed(v.Ref)
	if err != nil {
		return nil, err
	}
	cache := map[string]workflow.Records{v.Ref: base}
	rows := workflow.Records{}
	for id, d := range base {
		d.Branch = v.Base
		rows[id] = d
	}
	merged := aggregation{base: base, rows: rows, sums: make(map[*workflow.Record]string)}
	var conflicts []*workflow.Record
	for i := range ws {
		w := &ws[i]
		ancestor, include := v.inspectTree(w)
		if !include {
			continue
		}
		var e error
		prior, ok := cache[ancestor]
		if !ok {
			prior, e = Committed(ancestor)
			if e != nil {
				return nil, e
			}
			cache[ancestor] = prior
		}
		m, e := documents.Load(w.Path, false)
		if e != nil {
			return nil, e
		}
		if e = m.Validate(); e != nil {
			return nil, e
		}
		conflicts = append(conflicts, merged.mergeTree(w, m, prior, v.Handoffs[w.Path])...)
	}
	items := append(rows.Sorted(), conflicts...)
	sort.SliceStable(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items, nil
}

func (v View) inspectTree(w *Tree) (string, bool) {
	st, e := git.Run(w.Path, "--no-optional-locks", "status", "--porcelain", "--untracked-files=normal", "--ignore-submodules=none", "--no-renames", "-z")
	if e != nil {
		w.State = "inaccessible"
		return "", false
	}
	w.Dirty = st != ""
	w.Unmerged = unmerged(st)
	ancestor := ""
	if v.Ref != "" {
		ancestor, e = git.Run(".", "merge-base", w.Head, v.Ref)
		if e != nil {
			w.State = "unknown ancestry"
		}
	}
	if w.State == "" {
		w.State = "unconfirmed"
		if ancestor == w.Head {
			w.State = "integrated"
			if w.Dirty {
				w.State = "local changes"
			} else if !v.IncludeMerged {
				return "", false
			}
		}
	}
	return ancestor, true
}

type aggregation struct {
	base, rows workflow.Records
	sums       map[*workflow.Record]string
}

func (a aggregation) fingerprint(d *workflow.Record) string {
	if sum, ok := a.sums[d]; ok {
		return sum
	}
	sum := Digest(d)
	a.sums[d] = sum
	return sum
}

func (a aggregation) mergeTree(w *Tree, m, prior workflow.Records, handoff map[string]string) []*workflow.Record {
	var conflicts []*workflow.Record
	for id, d := range m {
		sum := a.fingerprint(d)
		if sum == a.fingerprint(prior[id]) || sum == handoff[id] {
			continue
		}
		d.Branch = w.Branch
		d.Worktree = w.Path
		prev := a.rows[id]
		if prev != nil && a.fingerprint(prev) == sum {
			continue
		}
		if prev != nil && (prev != a.base[id] || a.fingerprint(prev) != a.fingerprint(prior[id])) {
			for _, x := range []*workflow.Record{prev, d} {
				x.Ready = false
				x.BlockedBy = []string{"CONFLICT"}
			}
			conflicts = append(conflicts, d)
			continue
		}
		a.rows[id] = d
	}
	a.markDeleted(w, m, prior)
	return conflicts
}

func (a aggregation) markDeleted(w *Tree, m, prior workflow.Records) {
	for id := range prior {
		if m[id] == nil && a.rows[id] != nil {
			a.rows[id].Ready = false
			a.rows[id].BlockedBy = append(a.rows[id].BlockedBy, "deleted in "+w.Branch)
		}
	}
}

func unmerged(status string) bool {
	for _, line := range strings.Split(status, "\x00") {
		if len(line) < 3 {
			continue
		}
		switch line[:3] {
		case "DD ", "AU ", "UD ", "UA ", "DU ", "AA ", "UU ":
			return true
		}
	}
	return false
}
