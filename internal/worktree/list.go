package worktree

import (
	"strings"

	"ai-factory/internal/git"
)

type Tree struct {
	Unmerged                  bool `json:"-"`
	Path, Branch, Head, State string
	Dirty                     bool
}

func List() ([]Tree, error) {
	raw, e := git.Run(".", "worktree", "list", "--porcelain", "-z")
	if e != nil {
		return nil, e
	}
	var list []Tree
	for _, block := range strings.Split(raw, "\x00\x00") {
		var w Tree
		for _, line := range strings.Split(block, "\x00") {
			k, v, _ := strings.Cut(line, " ")
			switch k {
			case "worktree":
				w.Path = v
			case "branch":
				w.Branch = strings.TrimPrefix(v, "refs/heads/")
			case "HEAD":
				w.Head = v
			case "detached":
				w.Branch = "(detached)"
			case "locked":
				w.State = "locked"
			}
		}
		if w.Head != "" {
			list = append(list, w)
		}
	}
	return list, nil
}

func (w Tree) NeedsAttention() bool {
	return w.State == "inaccessible" || w.State == "unknown ancestry"
}

// IsConflictNote identifies worktree problems among normal dependency notes.
func IsConflictNote(note string) bool {
	return note == "CONFLICT" || strings.HasPrefix(note, "deleted in ")
}
