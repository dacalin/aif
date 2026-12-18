package coverage

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for _, s := range []string{"", "DA:1,1", "SF:file\nDA:1,1", "SF:file\nDA:0,1\nend_of_record", "SF:file\nDA:1,-1\nend_of_record", "SF:file\nDA:2,broken\nend_of_record"} {
		if _, err := parse(strings.NewReader(s), "."); err == nil {
			t.Fatalf("accepted %q", s)
		}
	}
	files, err := parse(strings.NewReader("SF:./a\nDA:1,0\nend_of_record\nSF:a\nDA:1,3,checksum\nend_of_record\n"), ".")
	if err != nil || !files["a"][1] {
		t.Fatal(files, err)
	}
}

func TestMatch(t *testing.T) {
	for name, want := range map[string]bool{"a.py": false, "src/a.py": true, "src/nested/deep/a.py": true, "src/a.go": false, "src/a.py/test": false} {
		if match("src/**/*.py", name) != want {
			t.Fatal(name)
		}
	}
}
