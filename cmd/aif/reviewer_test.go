package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ai-factory/internal/workflow"
)

// These synthetic inputs exercise the CLI protocol only in disposable fixtures.
func (p project) report(id, verdict string) string {
	p.Helper()
	var prep struct {
		Snapshot string
		Rules    []string
	}
	if err := json.Unmarshal([]byte(p.cli("review", id, "--prepare")), &prep); err != nil {
		p.Fatal(err)
	}
	report := workflow.ReviewReport{Snapshot: prep.Snapshot, Reviewer: "fixture"}
	for _, name := range prep.Rules {
		result := workflow.ReviewResult{Rule: name, Verdict: "pass", Evidence: "fixture evidence: " + name}
		if name == "unit-test-quality" {
			result.Verdict = verdict
			if verdict == "fail" {
				result.Findings = []workflow.ReviewFinding{{Task: id + "/T-001", Severity: "Minor", Location: "test:1", Finding: "Missing upper boundary", Risk: "off by one", Correction: "add boundary", Verification: "check limit"}}
			}
		}
		report.Results = append(report.Results, result)
	}
	data, err := json.Marshal(report)
	if err != nil {
		p.Fatal(err)
	}
	path := filepath.Join(p.TempDir(), "report.json")
	write(path, data)
	return path
}

func (p project) passReview(id string) {
	p.Helper()
	p.cli("review", id, "--report", p.report(id, "pass"))
}

func reviewedProject(t *testing.T) (project, string) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "Review"))[0]
	p.cli("task", "add", id, "Implement")
	p.approvePlan(id, "None: local behavior")
	p.cli("start", id)
	p.reject("Pending Review", "review", id, "--prepare")
	p.cli("test", "unit", id+"/T-001")
	p.cli("finish", id+"/T-001")
	p.cli("test", "integration", id)
	p.edit("aif/features/open/"+id+"/plan.md", "[ ]", "[x]")
	return p, id
}

func TestIndependentReview(t *testing.T) {
	p, id := reviewedProject(t)
	p.cli("validate")
	p.reject("pending review", "close", id)
	p.reject("independent review", "review", id, "unit-test-quality", "--verdict", "pass", "--evidence", "override")
	p.reject("pending review", "check", "--event", "before_close", "--task", id)
	if got := p.cli("review", id, "--report", p.report(id, "fail")); !strings.Contains(got, "Changes Requested") {
		t.Fatal(got)
	}
	p.cli("validate")
	p.reject("Changes Requested", "close", id)
	p.reject("unit-test-quality", "check", "--event", "before_close", "--task", id)
	if got := p.cli("context", id, "--full"); !strings.Contains(got, "Missing upper boundary") {
		t.Fatal(got)
	}
	task := id + "/T-001"
	p.cli("reopen", task, "--reason", "Missing upper boundary")
	p.put("boundary_test.txt", "fixture correction")
	p.cli("test", "unit", task)
	p.cli("finish", task)
	p.cli("test", "integration", id)
	p.passReview(id)
	p.cli("check", "--event", "before_close", "--task", id)
	p.cli("close", id)
	p.cli("validate")
	for n := 1; n <= 2; n++ {
		path := filepath.Join(p.dir, "aif/features/done", id, "reviews", fmt.Sprintf("review-%03d.md", n))
		if !exists(path) {
			t.Fatal(path)
		}
	}
}

func TestStaleIndependentReview(t *testing.T) {
	p, id := reviewedProject(t)
	task := "aif/features/open/" + id + "/task-001.md"
	file := p.report(id, "pass")
	p.edit(task, "## Implementation", "## Implementation\nNew detail")
	p.reject("stale review", "review", id, "--report", file)
	p.passReview(id)
	p.edit(task, "New detail", "Another detail")
	p.reject("pending review", "check", "--event", "before_close", "--task", id)
	p.reject("stale review", "close", id)
	p.cli("test", "integration", id)
	p.passReview(id)
	p.edit("aif/features/open/"+id+"/reviews/review-001.md", "fixture evidence", "tampered")
	p.reject("review history", "close", id)
	p.reject("review history", "validate")
}

func TestReviewLimit(t *testing.T) {
	for _, last := range []string{"pass", "pending"} {
		t.Run(last, func(t *testing.T) {
			p, id := reviewedProject(t)
			for i := 1; i < 7; i++ {
				file := p.report(id, "pending")
				p.cli("review", id, "--report", file)
				p.reject("stale review", "review", id, "--report", file)
			}
			p.cli("review", id, "--report", p.report(id, last))
			if last == "pass" {
				p.cli("close", id)
				p.cli("reopen", id, "--reason", "integration rerun")
			} else {
				p.reject("human intervention", "review", id, "--prepare")
			}
			p.cli("test", "integration", id)
			p.reject("human intervention", "review", id, "--prepare")
			p.reject("pending review", "close", id)
			assertEscalation(p, id, true)
			p.edit("aif/config.yaml", "reviewMaxRounds: 7", "reviewMaxRounds: 8")
			p.cli("test", "integration", id)
			assertEscalation(p, id, false)
			var next struct {
				Round int
				Limit int
			}
			if err := json.Unmarshal([]byte(p.cli("review", id, "--prepare")), &next); err != nil || next.Round != 8 || next.Limit != 8 {
				t.Fatal(err, next)
			}
		})
	}
}

func TestReviewerUpgrade(t *testing.T) {
	p := fixture(t)
	for _, name := range workflow.DefaultReviews() {
		path := "aif/rules/" + name + "/SKILL.md"
		if string(read(filepath.Join(p.dir, path))) != string(read(filepath.Join("..", "..", path))) {
			t.Fatal(name)
		}
	}
	skill := ".agents/skills/aif-reviewer/SKILL.md"
	if err := os.Remove(filepath.Join(p.dir, skill)); err != nil {
		t.Fatal(err)
	}
	rubric := "aif/rules/unit-test-quality/SKILL.md"
	p.put(rubric, "customized")
	p.cli("update", "--agent", "both")
	if !exists(filepath.Join(p.dir, skill)) || string(read(filepath.Join(p.dir, rubric))) != "customized" {
		t.Fatal("upgrade lost reviewer or customized rubric")
	}
}

func TestCustomReviewRubricChanges(t *testing.T) {
	p, id := reviewedProject(t)
	const original = "aif/rules/unit-test-quality/SKILL.md"
	const custom = "aif/custom/unit.md"
	body := string(read(filepath.Join(p.dir, original)))
	p.put(custom, body)
	p.edit("aif/config.yaml", original, custom)
	p.cli("test", "integration", id)
	old := p.report(id, "pass")
	p.put(custom, body+"\nInspect the upper boundary.\n")
	p.reject("stale review", "review", id, "--report", old)
	var next struct{ Round int }
	if err := json.Unmarshal([]byte(p.cli("review", id, "--prepare")), &next); err != nil || next.Round != 1 {
		t.Fatal(err, next)
	}
	p.passReview(id)
	p.put(custom, body)
	p.reject("pending review", "close", id)
	p.put(custom, body+"\nInspect the upper boundary.\n")
	p.cli("close", id)
}

func TestReviewWindowsLineEndings(t *testing.T) {
	p, id := reviewedProject(t)
	file := p.report(id, "pass")
	raw := strings.ReplaceAll(string(read(file)), "fixture evidence", `fixture\r\nevidence`)
	write(file, []byte(raw))
	p.cli("review", id, "--report", file)
	p.cli("validate")
	if got := p.cli("context", id, "--full"); !strings.Contains(got, "fixture\nevidence") {
		t.Fatal("missing multiline evidence")
	}
	p.cli("close", id)
	p.cli("validate")
}

func assertEscalation(p project, id string, want bool) {
	p.Helper()
	var ctx struct{ Item Doc }
	if err := json.Unmarshal([]byte(p.cli("context", id, "--json")), &ctx); err != nil {
		p.Fatal(err)
	}
	if got := ctx.Item.Metadata("ReviewEscalation") != ""; got != want {
		p.Fatalf("escalation %v want %v", got, want)
	}
}
