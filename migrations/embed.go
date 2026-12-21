// Package migrations ships ordered, human-reviewed project upgrade instructions.
package migrations

import (
	"embed"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

const Current = "0.0.5"

//go:embed v*/MIGRATION.md
var files embed.FS

type Guide struct {
	From        string `json:"from"`
	To          string `json:"to"`
	Description string `json:"description"`
	Breaking    bool   `json:"breaking"`
	Content     string `json:"content,omitempty"`
}

func Version(v string) string {
	if v == "" {
		return "0.0.1"
	}
	return strings.TrimPrefix(v, "v")
}

func Pending(version string) ([]Guide, error) {
	entries, err := files.ReadDir(".")
	if err != nil {
		return nil, err
	}
	next := map[string]Guide{}
	for _, dir := range entries {
		raw, err := files.ReadFile(dir.Name() + "/MIGRATION.md")
		if err != nil {
			return nil, err
		}
		parts := strings.SplitN(string(raw), "---\n", 3)
		var g Guide
		if len(parts) != 3 || yaml.Unmarshal([]byte(parts[1]), &g) != nil || g.From == "" || "v"+g.To != dir.Name() || next[g.From].To != "" {
			return nil, fmt.Errorf("invalid migration %s", dir.Name())
		}
		g.Content = parts[2]
		next[g.From] = g
	}
	result := []Guide{}
	for v := Version(version); v != Current; {
		g, ok := next[v]
		if !ok {
			return nil, fmt.Errorf("no migration path from %q to %s", v, Current)
		}
		result = append(result, g)
		delete(next, v)
		v = g.To
	}
	return result, nil
}
