package documents

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Guide struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path" yaml:"-"`
	Content     string `json:"content,omitempty" yaml:"-"`
}

// GuideHeader reads bounded front matter without loading the examples or rubric.
func GuideHeader(path, name string) (Guide, error) {
	f, err := os.Open(path)
	if err != nil {
		return Guide{}, err
	}
	defer f.Close()
	raw, err := readHeader(f)
	if err != nil {
		return Guide{}, fmt.Errorf("%s: %w", path, err)
	}
	if len(raw) > maxHeader+10 {
		return Guide{}, fmt.Errorf("%s: header exceeds 16 KiB", path)
	}
	g := Guide{Path: path}
	if err = yaml.Unmarshal(raw, &g); err != nil {
		return g, fmt.Errorf("%s: %w", path, err)
	}
	if g.Name != name || strings.TrimSpace(g.Description) == "" {
		return g, fmt.Errorf("%s: expected name %q and a non-empty description", path, name)
	}
	return g, nil
}
