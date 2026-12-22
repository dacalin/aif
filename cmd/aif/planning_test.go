package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPlanningQuestions(t *testing.T) {
	for _, kind := range []string{"feature", "issue"} {
		t.Run(kind, func(t *testing.T) {
			p := fixture(t)
			id := strings.Fields(p.cli("new", kind, "Retry"))[0]
			task := id + "/T-001"
			question := id + "/D-001"
			phase := func(want string) {
				t.Helper()
				if got := p.cli("list", "--kind", kind); !strings.Contains(got, want) {
					t.Fatalf("expected %s in %s", want, got)
				}
				p.cli("validate")
			}
			phase("Planning")
			p.cli("task", "add", id, "Implement")
			p.cli("decision", "add", id, "Retry payments?")
			phase("Waiting Decision")
			if strings.Contains(p.cli("list", "--ready"), task) {
				t.Fatal("unapproved task ready")
			}
			var pending struct{ Items []Doc }
			if err := json.Unmarshal([]byte(p.cli("decision", "list", id, "--pending", "--json")), &pending); err != nil || len(pending.Items) != 1 || pending.Items[0].ID != question {
				t.Fatal(pending, err)
			}
			p.reject(question, "plan", "submit", id)
			p.reject(question, "approve", id, "--by", "Tester", "--ref", "PR")
			p.reject(question, "start", task)
			p.reject(question, "start", id, "--worktree")
			p.reject("--answer", "decision", "resolve", question, "--answer", " ", "--by", "Tester", "--ref", "PR")
			p.reject("--ref", "decision", "resolve", question, "--answer", "Yes", "--by", "Tester")
			p.cli("decision", "resolve", question, "--answer", "Only after timeout", "--by", "Tester", "--ref", "PR")
			phase("Planning")
			if got := p.cli("context", id); !strings.Contains(got, "Only after timeout") {
				t.Fatal(got)
			}
			p.approvePlan(id, "None: local behavior")
			phase("TODO")
			p.cli("decision", "add", id, "Use a table test", "--routine")
			p.cli("start", task)
			phase("Working")
			refund := strings.Fields(p.cli("decision", "add", id, "Retry refunds?"))[0]
			phase("Waiting Decision")
			p.reject("unresolved decisions", "test", "unit", task)
			p.reject("unresolved decisions", "finish", task)
			p.reject("unresolved decisions", "close", id)
			p.cli("decision", "resolve", refund, "--answer", "Refunds excluded", "--status", "Rejected", "--by", "Tester", "--ref", "PR2")
			phase("Planning")
			p.reject("submission", "approve", id, "--by", "Tester", "--ref", "PR2")
			p.cli("plan", "submit", id)
			phase("Waiting Approval")
			p.reject("plan approval", "start", id)
			p.cli("approve", id, "--by", "Tester", "--ref", "PR2")
			phase("Working")
			p.edit("aif/"+kind+"s/open/"+id+"/decision-001.md", "Only after timeout", "Always")
			p.reject(question, "start", task)
			p.reject(question, "validate")
			p.cli("decision", "resolve", question, "--answer", "Only after timeout", "--by", "Tester", "--ref", "PR3")
			p.cli("plan", "submit", id)
			p.cli("approve", id, "--by", "Tester", "--ref", "PR3")
			p.cli("test", "unit", task)
			p.cli("finish", task)
			p.cli("test", "integration", id)
			file := "plan.md"
			if kind == "issue" {
				file = "investigation.md"
			}
			p.edit("aif/"+kind+"s/open/"+id+"/"+file, "[ ]", "[x]")
			p.passReview(id)
			p.cli("close", id)
			phase("Done")
		})
	}
}

func TestPlanningSubmission(t *testing.T) {
	p := fixture(t)
	id := strings.Fields(p.cli("new", "feature", "Options"))[0]
	path := "aif/features/open/" + id + "/plan.md"
	p.edit(path, "## Architecture impact", "## Architecture impact\nNone: local")
	p.cli("decision", "add", id, "First?")
	p.cli("decision", "add", id, "Revised?")
	p.cli("decision", "resolve", id+"/D-001", "--answer", "See revised", "--status", "Superseded", "--replacement", id+"/D-002", "--by", "Tester", "--ref", "PR")
	p.reject("unresolved decisions", "plan", "submit", id)
	p.cli("decision", "resolve", id+"/D-002", "--answer", "Yes", "--by", "Tester", "--ref", "PR")
	p.cli("plan", "submit", id)
	p.edit(path, "## Goal", "## Goal\nNew scope")
	p.reject("stale submission", "approve", id, "--by", "Tester", "--ref", "PR")
	p.reject("stale submission", "validate")
}

func TestPreSubmissionProject(t *testing.T) {
	p := fixture(t)
	p.edit("aif/config.yaml", "0.0.7", "0.0.2")
	p.edit("aif/config.yaml", "reviewer: independent", "")
	id := strings.Fields(p.cli("new", "feature", "Before migration"))[0]
	p.cli("decision", "add", id, "Legacy local record")
	p.cli("task", "add", id, "Work")
	p.edit("aif/features/open/"+id+"/plan.md", "## Architecture impact", "## Architecture impact\nNone: local")
	p.reject("plan approval", "start", id)
	p.cli("approve", id, "--by", "Tester", "--ref", "PR")
	p.cli("start", id)
	p.cli("validate")
	p.reject("0.0.3", "plan", "submit", id)
}
