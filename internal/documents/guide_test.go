package documents

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGuideHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "RULE.md")
	for _, body := range []string{"missing", "---\nname: test\n---\n", "---\nname: other\ndescription: ok\n---\n", "---\nname: test\ndescription: " + strings.Repeat("x", maxHeader) + "\n---\n"} {
		if err := Write(path, []byte(body)); err != nil {
			t.Fatal(err)
		}
		if _, err := GuideHeader(path, "test"); err == nil {
			t.Fatal("accepted invalid header")
		}
	}
	if err := Write(path, []byte("---\r\nname: test\r\ndescription: >-\r\n  short policy\r\n---\r\n"+strings.Repeat("x", maxHeader*3))); err != nil {
		t.Fatal(err)
	}
	g, err := GuideHeader(path, "test")
	if err != nil || g.Description != "short policy" || g.Content != "" {
		t.Fatalf("%+v %v", g, err)
	}
}
