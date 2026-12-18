// Package coverage compares fresh LCOV line counts with the working tree diff.
package coverage

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"ai-factory/internal/config"
	"ai-factory/internal/git"
)

type lines map[int]bool

func parse(r io.Reader, root string) (map[string]lines, error) {
	files := map[string]lines{}
	var current lines
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		text := scanner.Text()
		switch {
		case strings.HasPrefix(text, "SF:"):
			var err error
			current, err = sourceLines(files, root, text, current)
			if err != nil {
				return nil, err
			}
		case strings.HasPrefix(text, "DA:"):
			if err := current.record(text); err != nil {
				return nil, err
			}
		case text == "end_of_record":
			if current == nil {
				return nil, fmt.Errorf("unexpected LCOV record end")
			}
			current = nil
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if current != nil || len(files) == 0 {
		return nil, fmt.Errorf("empty or incomplete LCOV report")
	}
	return files, nil
}

// ** matches zero or more complete path segments.
func match(pattern, name string) bool {
	head, tail, more := strings.Cut(pattern, "/")
	part, rest, sub := strings.Cut(name, "/")
	if head == "**" {
		return !more || match(tail, name) || sub && match(pattern, rest)
	}
	ok, _ := path.Match(head, part)
	return ok && more == sub && (!more || match(tail, rest))
}

func matches(patterns []string, name string) bool {
	for _, pattern := range patterns {
		if match(pattern, name) {
			return true
		}
	}
	return false
}

func Check(policy config.Coverage, base, report string) (string, error) {
	files, err := readReport(report)
	if err != nil {
		return "", err
	}
	if base == "" {
		return "", fmt.Errorf("set git.base for new-code coverage")
	}
	ref, err := git.Run(".", "merge-base", "--", base, "HEAD")
	if err != nil {
		return "", err
	}
	changed, err := git.Changed(ref, false)
	if err != nil {
		return "", err
	}
	raw, err := git.Run(".", "ls-files", "-o", "--exclude-standard", "-z")
	if err != nil {
		return "", err
	}
	untracked := map[string]bool{}
	for _, name := range strings.Split(raw, "\x00") {
		untracked[name] = true
	}
	hunk := regexp.MustCompile(`(?m)^@@ -[0-9]+(?:,[0-9]+)? \+([0-9]+)(?:,([0-9]+))? @@`)
	var s summary
	for _, name := range changed {
		if !matches(policy.Include, name) || matches(policy.Exclude, name) {
			continue
		}
		if err := s.checkFile(name, ref, untracked[name], files, hunk); err != nil {
			return "", err
		}
	}
	return s.result(files, policy)
}

func sourceLines(files map[string]lines, root, text string, current lines) (lines, error) {
	name := strings.TrimPrefix(text, "SF:")
	if current != nil || name == "" {
		return nil, fmt.Errorf("invalid LCOV source record")
	}
	if filepath.IsAbs(name) {
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return nil, err
		}
		name = rel
	}
	name = filepath.ToSlash(filepath.Clean(name))
	if files[name] == nil {
		files[name] = lines{}
	}
	return files[name], nil
}

func (current lines) record(text string) error {
	fields := strings.Split(strings.TrimPrefix(text, "DA:"), ",")
	if current == nil || len(fields) < 2 {
		return fmt.Errorf("invalid LCOV line %q", text)
	}
	n, e := strconv.Atoi(fields[0])
	count, err := strconv.Atoi(fields[1])
	if e != nil || err != nil || n < 1 || count < 0 {
		return fmt.Errorf("invalid LCOV line %q", text)
	}
	current[n] = current[n] || count > 0
	return nil
}

func addedLines(ref, name string, hunk *regexp.Regexp) (lines, error) {
	added := lines{}
	diff, err := git.Run(".", "--literal-pathspecs", "diff", "--no-color", "--no-ext-diff", "--no-textconv", "--text", "--no-renames", "-U0", "--inter-hunk-context=0", ref, "--", name)
	if err != nil {
		return nil, err
	}
	for _, m := range hunk.FindAllStringSubmatch(diff, -1) {
		start, _ := strconv.Atoi(m[1])
		count := 1
		if m[2] != "" {
			count, _ = strconv.Atoi(m[2])
		}
		for i := 0; i < count; i++ {
			added[start+i] = true
		}
	}
	return added, nil
}

func (s *summary) count(name string, hits, added lines, untracked bool) {
	var numbers []int
	for n := range hits {
		numbers = append(numbers, n)
	}
	sort.Ints(numbers)
	for _, n := range numbers {
		hit := hits[n]
		if !untracked && !added[n] {
			continue
		}
		s.total++
		if hit {
			s.covered++
		} else if len(s.misses) < 10 {
			s.misses = append(s.misses, fmt.Sprintf("%s:%d", name, n))
		}
	}
}

func (s *summary) checkFile(name, ref string, untracked bool, files map[string]lines, hunk *regexp.Regexp) error {
	info, err := os.Lstat(name)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	var added lines
	if !untracked {
		added, err = addedLines(ref, name, hunk)
		if err != nil {
			return err
		}

		if len(added) == 0 {
			return nil
		}
	}
	hits, ok := files[name]
	if !ok {
		return fmt.Errorf("unit LCOV report missing changed file %s", name)
	}
	if len(hits) == 0 && info.Size() > 0 {
		return fmt.Errorf("unit LCOV report has no line data for %s", name)
	}
	s.count(name, hits, added, untracked)
	return nil
}

func (s summary) result(files map[string]lines, policy config.Coverage) (string, error) {
	covered, total, misses := s.covered, s.total, s.misses
	if total == 0 {
		inScope := false
		for file := range files {
			if matches(policy.Include, file) && !matches(policy.Exclude, file) && len(files[file]) > 0 {
				inScope = true
				break
			}
		}
		if !inScope {
			return "", fmt.Errorf("LCOV has no executable lines matching coverage.include; check paths and exclusions")
		}
		return "no new executable lines in scope", nil
	}
	summary := fmt.Sprintf("%d/%d new lines (%.2f%%, minimum %d%%)", covered, total, 100*float64(covered)/float64(total), policy.Minimum)
	if covered*100 < total*policy.Minimum {
		return summary, fmt.Errorf("unit coverage below minimum: %s; uncovered: %s", summary, strings.Join(misses, ", "))
	}
	return summary, nil
}

type summary struct {
	covered, total int
	misses         []string
}

func readReport(report string) (map[string]lines, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(report)
	if err != nil {
		return nil, fmt.Errorf("missing unit LCOV report: %w", err)
	}
	defer f.Close()
	return parse(f, root)
}
