// Package templates owns the project scaffolding shipped in the binary.
package templates

import (
	"embed"
	"strings"
)

//go:embed *.md *.yaml *.mod feature/*.md issue/*.md reviews/*.md
var files embed.FS

func Text(name string) string {
	data, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	} // All names are internal template constants.
	return string(data)
}

// Complete checks the named items within the impact section, ignoring code examples.
func Complete(body string) bool {
	needed := impactLabels()
	active := false
	fence := ""
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(line, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			fence = line[:3]
			continue
		}
		if strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "# ") {
			active = line == "## Documentation impact"
			continue
		}
		if !active {
			continue
		}
		if strings.HasPrefix(line, "- [ ] ") {
			return false
		}
		if label, ok := strings.CutPrefix(line, "- [x] "); ok {
			delete(needed, label)
		}
	}
	return len(needed) == 0
}

func impactLabels() map[string]bool {
	needed := map[string]bool{}
	for _, line := range strings.Split(Text("feature/plan.md"), "\n") {
		if label, ok := strings.CutPrefix(line, "- [ ] "); ok {
			needed[label] = true
		}
	}
	return needed
}
