package git

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Head struct{ Name, Commit string }

func LocalHeads() ([]Head, error) {
	raw, err := Run(".", "for-each-ref", "--format=%(refname:strip=2)%00%(objectname)", "refs/heads/")
	if err != nil {
		return nil, err
	}
	var heads []Head
	for _, line := range strings.Split(raw, "\n") {
		if name, commit, ok := strings.Cut(line, "\x00"); ok {
			heads = append(heads, Head{name, commit})
		}
	}
	return heads, nil
}

type Comparison struct {
	Ahead, Behind                 int
	Unknown, Conflict, Equivalent bool
}

// Compare uses immutable commit IDs. Equal merge output is only a hint:
// it cannot prove that the branch was merged by a squash or rebase.
func Compare(base, head string) Comparison {
	unknown := Comparison{Unknown: true, Ahead: -1, Behind: -1}
	if base == "" || head == "" {
		return unknown
	}
	if base == head {
		return Comparison{}
	}
	raw, err := Run(".", "rev-list", "--left-right", "--count", base+"..."+head)
	if err != nil {
		return unknown
	}
	var c Comparison
	if _, err = fmt.Sscan(raw, &c.Behind, &c.Ahead); err != nil {
		return unknown
	}
	if c.Ahead == 0 || c.Behind == 0 {
		return c
	}
	if _, err = Run(".", "merge-base", base, head); err != nil {
		return unknown
	}
	return preview(base, head, c)
}

func preview(base, head string, c Comparison) Comparison {
	tree, err := Run(".", "merge-tree", "--write-tree", base, head)
	if err != nil {
		var exit *exec.ExitError
		c.Conflict = errors.As(err, &exit) && exit.ExitCode() == 1
		c.Unknown = !c.Conflict
		return c
	}
	original, err := Run(".", "rev-parse", "--verify", base+"^{tree}")
	c.Unknown = err != nil
	c.Equivalent = err == nil && tree == original
	return c
}
