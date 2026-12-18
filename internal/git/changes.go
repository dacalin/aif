package git

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func split(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(raw, "\x00"), "\x00")
}

// Files includes untracked files. Outside Git, scan the checkout conservatively.
func Files() ([]string, error) {
	if InRepo(".") {
		raw, e := Run(".", "ls-files", "-co", "--exclude-standard", "-z")
		return split(raw), e
	}
	var files []string
	e := filepath.WalkDir(".", func(p string, f os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if f.IsDir() {
			if p == "bin" || p == "dist" {
				return filepath.SkipDir
			}
			switch f.Name() {
			case ".git", ".tools", "node_modules", ".venv", "__pycache__":
				return filepath.SkipDir
			}
		} else {
			files = append(files, filepath.ToSlash(p))
		}
		return nil
	})
	return files, e
}

func Changed(base string, ci bool) ([]string, error) {
	if ci {
		if base == "" {
			return nil, fmt.Errorf("CI needs --base or git.base")
		}
		s, e := Run(".", "diff", "--name-only", "--no-renames", "-z", base+"...HEAD", "--")
		return split(s), e
	}
	if !InRepo(".") {
		return Files()
	}
	ref := "HEAD"
	if base != "" {
		ancestor, e := Run(".", "merge-base", base, "HEAD")
		if e != nil {
			return nil, e
		}
		ref = ancestor
	} else if _, e := Run(".", "rev-parse", "--verify", "HEAD"); e != nil {
		return Files()
	}
	s, e := Run(".", "diff", "--name-only", "--no-renames", "-z", ref, "--")
	if e != nil {
		return nil, e
	}
	u, e := Run(".", "ls-files", "-o", "--exclude-standard", "-z")
	if e != nil {
		return nil, e
	}
	return split(s + u), nil
}

func Snapshot() (string, error) {
	paths, e := Files()
	if e != nil {
		return "", e
	}
	sort.Strings(paths)
	h := sha256.New()
	buf := make([]byte, 32*1024)
	for _, p := range paths {
		if strings.HasPrefix(p, "aif/") && !strings.HasPrefix(p, "aif/rules/") && p != "aif/config.yaml" {
			continue
		}
		st, e := os.Lstat(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return "", e
		}
		if !st.Mode().IsRegular() {
			continue
		}
		f, e := os.Open(p)
		if e != nil {
			return "", e
		}
		digest := sha256.New()
		_, e = io.CopyBuffer(digest, struct{ io.Reader }{f}, buf)
		f.Close()
		if e != nil {
			return "", e
		}
		fmt.Fprintf(h, "%q:%x\n", p, digest.Sum(nil))
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
