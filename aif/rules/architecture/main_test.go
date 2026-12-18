package main

import "testing"

func TestArchitecture(t *testing.T) {
	for _, test := range []struct {
		path, body string
		bad        bool
	}{
		{"workflow/task.go", `import "os/exec"`, true},
		{"workflow/task.go", `import "ai-factory/internal/git"`, true},
		{"workflow/task.go", `import "ai-factory/internal/decisions"`, false},
		{"cli/run.go", `var state = map[string]int{}`, true},
		{"cli/init.go", `const doc="# Plan\n"`, true},
		{"rules/command_runner.go", `func (a A) Run(){};func (b B) Run(){}`, true},
		{"rules/command_runner.go", `func (a A) Run(){}`, false},
	} {
		issues, e := inspect("internal/"+test.path, []byte("package sample\n"+test.body))
		if e != nil || (len(issues) > 0) != test.bad {
			t.Fatalf("%s: %v %v", test.path, e, issues)
		}
	}
	if _, e := inspect("broken.go", []byte("???")); e == nil {
		t.Fatal("invalid Go must fail")
	}
}
