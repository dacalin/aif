package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEntry(t *testing.T) {
	if os.Getenv("AIF_TEST_CHILD") != "yes" {
		return
	}
	os.Args = os.Args[2:]
	main()
	os.Exit(0)
}

type project struct {
	*testing.T
	dir string
}

func (p project) run(ok bool, args ...string) string {
	p.Helper()
	if args[0] == "aif" {
		args = append([]string{os.Args[0], "-test.run=^TestEntry$"}, args...)
	}
	c := exec.Command(args[0], args[1:]...)
	c.Dir = p.dir
	c.Env = append(os.Environ(), "AIF_TEST_CHILD=yes", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	b, e := c.CombinedOutput()
	if (e == nil) != ok {
		p.Fatalf("%v: %v\n%s", args, e, b)
	}
	return string(b)
}

func (p project) cli(args ...string) string {
	p.Helper()
	return p.run(true, append([]string{"aif"}, args...)...)
}

func (p project) reject(want string, args ...string) {
	p.Helper()
	s := p.run(false, append([]string{"aif"}, args...)...)
	if !strings.Contains(s, want) {
		p.Fatalf("wanted %s, got %s", want, s)
	}
}

func (p project) put(path, s string) { p.Helper(); write(filepath.Join(p.dir, path), []byte(s)) }
func (p project) edit(path, old, repl string) {
	p.Helper()
	p.put(path, strings.Replace(string(read(filepath.Join(p.dir, path))), old, repl, -1))
}

func fixture(t *testing.T) project {
	p := project{t, filepath.Join(t.TempDir(), "root")}
	check(os.Mkdir(p.dir, 0755))
	p.run(true, "git", "init", "-b", "dev")
	p.run(true, "git", "config", "user.email", "test@example.org")
	p.run(true, "git", "config", "user.name", "test")
	p.cli("init", "--agent", "both", "--base", "dev")
	p.edit("aif/config.yaml", "tests: {}", "tests:\n    unit: [git, status, --short]\n    integration: [git, status, --short]")
	p.commit()
	return p
}

func (p project) commit() {
	p.run(true, "git", "add", ".")
	p.run(true, "git", "commit", "-m", "fixture")
}

func TestWorkflow(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "issue", "double charge"))[0]
	task := id + "/T-001"
	p.cli("task", "add", id, "repair")
	p.reject("invalid dependency", "task", "add", id, "bad", "--after", id+"/T-003")
	p.cli("task", "add", id, "verify", "--after", task)
	p.approvePlan(id, "None: internal behavior only")
	p.reject("blocked", "start", id+"/T-002")
	p.cli("start", id)
	p.reject("unit tests", "finish", task)
	p.edit("aif/config.yaml", "unit: [git, status, --short]", "unit: [git, bad-command]")
	p.reject("exit status", "test", "unit", task)
	if !strings.Contains(p.cli("list", "--kind", "issue"), "Fixing Tests") {
		t.Fatal("missing failure")
	}
	p.edit("aif/config.yaml", "unit: [git, bad-command]", "unit: [git, status, --short]")
	p.cli("test", "unit", task)
	p.put("code.py", "pass")
	p.reject("unit tests", "finish", task)
	p.cli("test", "unit", task)
	p.cli("finish", task)
	p.reject("finish", "test", "integration", id)
	p.cli("start", id)
	p.cli("test", "unit", id+"/T-002")
	p.cli("finish", id+"/T-002")
	p.cli("test", "integration", id)
	p.reject("checklist", "close", id)
	p.edit("aif/issues/open/"+id+"/investigation.md", "[ ]", "[x]")
	p.passReview(id)
	p.cli("close", id)
	p.cli("validate")
	p.cli("reopen", task, "--reason", "regression")
	p.cli("validate")
	p.reject("blocked", "start", id+"/T-002")
}

func TestRules(t *testing.T) {
	p := fixture(t)
	p.put("aif/config.yaml", `version: 1
git: {base: dev}
tests: {unit: [git, status, --short], integration: [git, status, --short]}
rules:
  review: {type: skill, source: aif/rules/skill.md, required: true, events: [task_finish]}
  imports: {type: go, package: ./aif/rules/imports, required: true, events: [task_finish, ci]}
components:
  app: {paths: ["src/**"], rules: [review, imports]}
`)
	p.put("aif/rules/skill.md", "inspect imports")
	p.put("aif/rules/imports/main.go", `package main
import("os";"strings")
func main(){b,_:=os.ReadFile("src/app.py");if strings.Contains(string(b),"bad"){os.Exit(1)}}`)
	p.run(true, "git", "switch", "-c", "work")
	p.put("src/app.py", "import bad")
	p.commit()
	p.reject("imports", "check", "--event", "ci")
	p.put("src/app.py", "import good")
	p.cli("check", "--event", "ci")
	id := strings.Fields(p.cli("new", "feature", "name", "--components", "app"))[0]
	task := id + "/T-001"
	p.cli("task", "add", id, "fix")
	adr := strings.Fields(p.cli("adr", "add", id, "choice"))[0]
	p.reject("approval", "start", id)
	p.cli("approve", adr, "--by", "tester", "--ref", "PR-7")
	p.cli("start", id)
	p.cli("test", "unit", task)
	p.reject("pending review", "finish", task)
	p.cli("review", task, "review", "--verdict", "pass", "--evidence", "checked imports")
	p.cli("finish", task)
	p.cli("test", "integration", id)
	p.edit("aif/features/open/"+id+"/plan.md", "[ ]", "[x]")
	p.reject("architecture", "close", id)
	p.put("aif/architecture.md", "See "+adr)
	p.cli("close", id)
	p.cli("validate")
	p.edit("aif/adr/"+adr+".md", "Context", "New context")
	p.reject("approval", "validate")
}

func TestTrees(t *testing.T) {
	p := fixture(t)
	if strings.TrimSpace(p.cli("init", "--agent", "both")) != "" {
		t.Fatal("init changed files")
	}
	id := strings.Fields(p.cli("new", "feature", "order retry"))[0]
	p.commit()
	var report struct{ Items []Doc }
	p.cli("new", "feature", "billing", "--worktree")
	p.cli("task", "add", id, "first")
	if e := json.Unmarshal([]byte(p.cli("status", "--json")), &report); e != nil {
		t.Fatal(e)
	}
	if len(report.Items) != 3 {
		t.Fatalf("%+v", report.Items)
	}
}

func TestIndex(t *testing.T) {
	p := fixture(t)
	p.put("aif/config.yaml", `version: 1
rules:
  sample: {type: command, argv: [grep, good, app.txt], required: true, events: [pre_commit]}
global: [sample]
`)
	p.put("app.txt", "bad")
	p.run(true, "git", "add", ".")
	p.put("app.txt", "good")
	p.reject("sample", "check", "--event", "pre_commit")
	p.run(true, "git", "add", ".")
	p.put("app.txt", "bad")
	p.cli("check", "--event", "pre_commit")
}

func TestConflict(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "same"))[0]
	p.commit()
	path := "aif/features/open/" + id + "/plan.md"
	linked := project{t, filepath.Join(filepath.Dir(p.dir), "linked")}
	p.run(true, "git", "worktree", "add", "--detach", linked.dir)
	linked.edit(path, "Goal", "Different goal")
	p.edit(path, "Goal", "New goal")
	if !strings.Contains(p.cli("status"), "CONFLICT") {
		t.Fatal("missing conflict")
	}
}

func TestCycles(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "cycle"))[0]
	p.cli("task", "add", id, "one")
	p.cli("task", "add", id, "two", "--after", id+"/T-001")
	p.edit("aif/features/open/"+id+"/task-001.md", "DependsOn: []", "DependsOn: ["+id+"/T-002]")
	p.reject("cycle", "validate")
}

func TestStartWorktree(t *testing.T) {
	for _, committed := range []bool{false, true} {
		name := "uncommitted"
		if committed {
			name = "committed"
		}
		t.Run(name, func(t *testing.T) {
			p := fixture(t)
			id := strings.Fields(p.cli("new", "feature", "Order retry"))[0]
			task := id + "/T-001"
			p.cli("task", "add", id, "Define contract")
			p.cli("task", "add", id, "Handle duplicates", "--after", task)
			adr := strings.Fields(p.cli("adr", "add", id, "Contract"))[0]
			p.cli("approve", adr, "--by", "Reviewer", "--ref", "PR-1")
			p.approvePlan(id, adr)
			if committed {
				p.commit()
			}
			p.put("unrelated.txt", "leave this here")
			before := p.run(true, "git", "status", "--porcelain")
			linked := project{t, filepath.Join(filepath.Dir(p.dir), id)}
			var report struct{ Document Doc }
			if e := json.Unmarshal([]byte(p.cli("start", id, "--worktree", "--json")), &report); e != nil {
				t.Fatal(e)
			}
			d := report.Document
			if d.Worktree != linked.dir || d.Branch != id || d.ID != task || d.Status != "Working" {
				t.Fatalf("%+v", d)
			}
			if exists(filepath.Join(linked.dir, "unrelated.txt")) || before != p.run(true, "git", "status", "--porcelain") {
				t.Fatal("unrelated changes transferred or original checkout changed")
			}
			if !strings.Contains(p.cli("list", "--ready"), task) {
				t.Fatal("source task was modified")
			}
			if s := p.cli("status"); strings.Contains(s, "CONFLICT") || !strings.Contains(s, "Working") {
				t.Fatal(s)
			}
			linked.cli("validate")
			linked.edit(d.Path, "Implementation", "Implementation notes")
			p.cli("start", task, "--worktree")
			linked.cli("start", id, "--worktree")
			if !strings.Contains(string(read(filepath.Join(linked.dir, d.Path))), "Implementation notes") {
				t.Fatal("local edits overwritten")
			}
			p.edit(d.Path, "Implementation", "Different plan")
			if s := p.cli("status"); !strings.Contains(s, "CONFLICT") {
				t.Fatal(s)
			}
		})
	}
}

func TestStartWorktreeGuards(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "issue", "Double charge"))[0]
	p.approvePlan(id, "None: local fix")
	p.reject("no ready tasks", "start", id, "--worktree")
	p.cli("task", "add", id, "one")
	p.cli("task", "add", id, "two", "--after", id+"/T-001")
	p.reject("blocked", "start", id+"/T-002", "--worktree")
	if exists(filepath.Join(filepath.Dir(p.dir), id)) {
		t.Fatal("created a blocked worktree")
	}
	p.cli("start", id+"/T-001", "--worktree")
	linked := project{t, filepath.Join(filepath.Dir(p.dir), id)}
	linked.cli("validate")
	if !strings.Contains(linked.cli("list"), "Solution") {
		t.Fatal("missing solution")
	}
}

func TestManualChecks(t *testing.T) {
	p := fixture(t)
	p.put("aif/config.yaml", `version: 1
rules:
  global-check: {type: command, argv: [git, status, --porcelain], events: [ci], required: true}
  local: {type: command, argv: [git, status, --porcelain], events: [task_finish], required: true}
  inspect: {type: skill, source: rubric.md, events: [before_close], required: true}
  detached: {type: command, argv: [git, invalid], events: [ci], required: true}
global: [global-check]
components:
  a: {paths: ["a/**"], rules: [local, inspect]}
  b: {paths: ["b/**"], rules: [local]}
`)
	p.commit()
	s := p.cli("check", "--json")
	if !strings.Contains(s, "global-check: pass") || strings.Count(s, "local: pass") != 1 || strings.Contains(s, "inspect") {
		t.Fatal(s)
	}
	if s = p.cli("check", "--component", "a", "--json"); strings.Contains(s, "global-check") || !strings.Contains(s, "local: pass") {
		t.Fatal(s)
	}
	if s = p.cli("check", "--list"); !strings.Contains(s, "inspect: skill") || !strings.Contains(s, "detached: command") {
		t.Fatal(s)
	}
	if s = p.cli("check", "--rule", "detached", "--explain", "--json"); !strings.Contains(s, "detached: selected") {
		t.Fatal(s)
	}
	p.reject("required checks", "check", "--rule", "detached")
	p.reject("pending review", "check", "--all")
	p.reject("undefined component", "check", "--component", "missing")
	p.reject("invalid rule", "check", "--rule", "missing")
	p.reject("supported --event", "check", "--event", "typo")
}

func TestCheckOutputAndOrder(t *testing.T) {
	p := fixture(t)
	p.put("aif/config.yaml", `version: 1
rules:
  review: {type: skill, source: rubric.md, required: true, events: [task_finish]}
  arch: {type: go, package: ./aif/rules/arch, required: true, events: [task_finish]}
  lint: {type: command, argv: [sh, -c, "echo noisy; echo warning >&2; touch ready"], required: true, events: [task_finish]}
  bad: {type: command, argv: [sh, -c, "echo file.py:5; echo malformed >&2; exit 1"], required: true, events: [ci]}
global: [review, arch, lint]
`)
	p.put("aif/rules/arch/main.go", `package main
import ("os";"fmt")
func main(){if _,err:=os.Stat("ready");err!=nil{os.Exit(1)};fmt.Println("noisy")}`)
	if s := p.cli("check"); s != "lint  command  PASS\narch  go       PASS\n2/2 checks passed.\n" {
		t.Fatalf("unexpected output %q", s)
	}
	for _, args := range [][]string{{"--all"}, {"--event", "task_finish"}} {
		s := p.run(false, append([]string{"aif", "check"}, args...)...)
		if !strings.HasPrefix(s, "lint    command  PASS\narch    go       PASS\nreview  skill    PENDING\n  pending review") || !strings.HasSuffix(s, "Unmet required checks: 1.\n") {
			t.Fatal(s)
		}
	}
	s := p.run(false, "aif", "check", "--rule", "bad")
	if !strings.HasPrefix(s, "bad  command  FAIL\n  file.py:5\n  malformed\n") {
		t.Fatal(s)
	}
	p.put("aif/rules/arch/main.go", "package main\nfunc main(){ unknownName() }")
	p.reject("undefined: unknownName", "check", "--rule", "arch")
}

func TestCheckJSON(t *testing.T) {
	p := fixture(t)
	p.put("aif/config.yaml", `version: 1
global: [lint]
rules:
  lint: {type: command, argv: [git, invalid], required: true, events: [ci]}
`)
	raw := p.run(false, "aif", "check", "--json")
	var result struct {
		Version int
		Checks  []string
		Results []struct {
			Name, Status, Type string
			Required           bool
			Findings           []struct{ Message string }
		}
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatal(err)
	}
	if result.Version != 1 || len(result.Checks) != 1 || len(result.Results) != 1 {
		t.Fatal(raw)
	}
	r := result.Results[0]
	if r.Name != "lint" || r.Status != "fail" || r.Type != "command" || !r.Required || len(r.Findings) == 0 || r.Findings[0].Message == "" {
		t.Fatal(raw)
	}
}

func TestInvalidBaseDoesNotSkipRules(t *testing.T) {
	p := fixture(t)
	p.reject("merge-base", "check", "--event", "task_finish", "--base", "missing-branch")
}

func TestRecoveryCLI(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "interrupted"))[0]
	path := "aif/features/open/" + id + "/plan.md"
	before := read(filepath.Join(p.dir, path))
	after := strings.Replace(string(before), "## Goal", "## Goal\n\nRecovered", 1)
	journal := map[string]any{"Files": []any{map[string]any{"Path": path, "Previous": hash(before), "Data": []byte(after)}}}
	raw, e := json.Marshal(journal)
	if e != nil {
		t.Fatal(e)
	}
	p.put("aif/.pending.json", string(raw))
	p.reject("interrupted workflow", "validate")
	p.cli("recover", "--dry-run")
	if string(read(filepath.Join(p.dir, path))) != string(before) {
		t.Fatal("dry run wrote a document")
	}
	p.cli("recover")
	if string(read(filepath.Join(p.dir, path))) != after {
		t.Fatal("missing recovered content")
	}
	p.cli("validate")
}

func TestComplexityLimit(t *testing.T) {
	p := fixture(t)
	const rule = "aif/rules/cyclomatic-complexity/main.go"
	p.put(rule, string(read(filepath.Join("..", "..", rule))))
	for _, dir := range []string{"internal", "skills", "templates", "examples"} {
		check(os.MkdirAll(filepath.Join(p.dir, dir), 0755))
	}
	p.put("aif/config.yaml", `version: 1
global: [cyclomatic-complexity]
rules:
  cyclomatic-complexity:
    type: command
    argv: [go, run, ./aif/rules/cyclomatic-complexity/main.go, --max=12]
    events: [task_finish]
    required: true
`)
	sample := func(branches int) {
		p.put("cmd/example.go", "package example\nfunc example(x bool) {\n"+strings.Repeat("if x {}\n", branches)+"}\n")
	}
	sample(11)
	p.cli("check", "--rule", "cyclomatic-complexity")
	sample(12)
	p.reject("cmd/example.go:2 example has cyclomatic complexity 13 (maximum 12)", "check", "--rule", "cyclomatic-complexity")
	p.edit("aif/config.yaml", "--max=12", "--max=13")
	p.cli("check", "--rule", "cyclomatic-complexity")
}

func TestStatusSnapshots(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "snapshot"))[0]
	for _, cmd := range []string{"list", "status"} {
		text := p.cli(cmd, "--current", id)
		if !strings.Contains(text, id) || strings.Contains(text, "\x1b") {
			t.Fatalf("%s: %q", cmd, text)
		}
		var report struct {
			Version int
			Items   []Doc
		}
		data := p.cli(cmd, "--json", "--current", id)
		if err := json.Unmarshal([]byte(data), &report); err != nil || report.Version != 1 || len(report.Items) != 1 || report.Items[0].ID != id {
			t.Fatalf("%s: %v %q", cmd, err, data)
		}
	}
	p.put("aif/config.yaml", "invalid")
	p.reject("unmarshal", "status", "--current")
}
