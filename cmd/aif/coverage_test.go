package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewCodeCoverage(t *testing.T) {
	p := fixture(t)
	p.put("src/a.py", "old = 1\nvalue = 1\n")
	p.commit()
	p.run(true, "git", "switch", "-c", "work")
	p.put("src/a.py", "old = 1\nvalue = 2\n")
	p.commit()
	p.put("src/sub/b.py", "one = 1\ntwo = 2\nthree = 3\nfour = 4\n")
	p.put("src/generated/file.py", "generated = 3\n")
	p.put("aif/config.yaml", `version: 1
git: {base: dev}
coverage: {minimum: 80, include: ["src/**/*.py"], exclude: ["src/generated/**"]}
tests:
  unit: [sh, -c, 'cat fixture.info > "$1"', unit, '{coverage}']
  integration: [git, status, --short]
`)
	id := strings.Fields(p.cli("new", "feature", "coverage"))[0]
	task := id + "/T-001"
	p.cli("task", "add", id, "code")
	p.cli("start", task)
	p.put("fixture.info", "SF:src/a.py\nDA:1,0\nDA:2,1\nend_of_record\n")
	p.reject("missing changed file src/sub/b.py", "test", "unit", task)
	p.put("fixture.info", "SF:src/a.py\nDA:1,0\nDA:2,1\nend_of_record\nSF:src/sub/b.py\nDA:1,1\nDA:2,1\nDA:3,0\nDA:4,0\nend_of_record\n")
	p.reject("3/5 new lines", "test", "unit", task)
	p.reject("unit tests", "finish", task)
	p.edit("fixture.info", "DA:3,0", "DA:3,1")
	if s := p.cli("test", "unit", task); !strings.Contains(s, "4/5 new lines") {
		t.Fatal(s)
	}
	p.edit("aif/config.yaml", `cat fixture.info > "$1"`, `test -n "$1"`)
	p.reject("missing unit LCOV report", "test", "unit", task)
	p.reject("unit tests", "finish", task)
	p.edit("aif/config.yaml", `test -n "$1"`, `cat fixture.info > "$1"`)
	p.cli("test", "unit", task)
	p.cli("finish", task)
	p.put("src/late.py", "late = 1\n")
	p.reject("missing changed file src/late.py", "test", "integration", id)
	check(os.Remove(filepath.Join(p.dir, "src/late.py")))
	p.cli("test", "integration", id)
	p.edit("aif/config.yaml", "minimum: 80", "minimum: 101")
	p.reject("minimum", "validate")
}
