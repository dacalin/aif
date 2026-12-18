// Package git batches repository reads and distinguishes missing history from failures.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func Run(dir string, args ...string) (string, error) {
	c := exec.Command("git", args...)
	c.Dir = dir
	b, e := c.Output()
	if err, ok := e.(*exec.ExitError); ok {
		return "", fmt.Errorf("git %s: %s: %w", args[0], strings.TrimSpace(string(err.Stderr)), e)
	}
	return strings.TrimSuffix(string(b), "\n"), e
}

// Markdown reads all work records with two Git processes regardless of count.
func Markdown(ref string) (map[string][]byte, error) {
	paths, e := Run(".", "ls-tree", "-r", "-z", ref, "--", "aif/features", "aif/issues", "aif/adr")
	if e != nil {
		return nil, e
	}
	var input strings.Builder
	var names []string
	for _, entry := range strings.Split(paths, "\x00") {
		desc, path, ok := strings.Cut(entry, "\t")
		if !ok || !strings.HasSuffix(path, ".md") {
			continue
		}
		parts := strings.Fields(desc)
		if len(parts) != 3 || parts[1] != "blob" || parts[0] == "120000" {
			return nil, fmt.Errorf("invalid Git document %s", path)
		}
		names = append(names, path)
		input.WriteString(parts[2] + "\n")
	}
	if len(names) == 0 {
		return map[string][]byte{}, nil
	}
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(input.String())
	data, e := cmd.Output()
	if e != nil {
		return nil, e
	}
	return parseBlobs(names, data)
}

func InRepo(dir string) bool {
	_, e := Run(dir, "rev-parse", "--git-dir")
	return e == nil
}

func parseBlobs(names []string, data []byte) (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, name := range names {
		line, rest, ok := bytes.Cut(data, []byte("\n"))
		parts := bytes.Fields(line)
		if !ok || len(parts) != 3 {
			return nil, fmt.Errorf("missing git blob for %s", name)
		}
		size, e := strconv.Atoi(string(parts[2]))
		if e != nil || size < 0 || size >= len(rest) {
			return nil, fmt.Errorf("invalid git blob for %s", name)
		}
		files[name] = rest[:size]
		data = rest[size+1:]
	}
	return files, nil
}
