package cli

import (
	"fmt"
	"strings"
	"time"

	"ai-factory/internal/workflow"
	"ai-factory/migrations"
	"ai-factory/templates"
)

func (app *App) planning() bool {
	return migrations.Version(app.cfg.FactoryVersion) == "0.0.3" || app.independentReview()
}

func (app *App) planningCommand(cmd, action, id string) {
	if !app.planning() {
		fail("planning questions require factoryVersion 0.0.3, see aif migrations")
	}
	d := app.get(id)
	switch cmd + " " + action {
	case "plan submit":
		check(app.docs.Submit(d))
		save(d)
		parentState(d)
	case "decision list":
		app.listDecisions(d)
		return
	case "decision resolve":
		status := workflow.Status(app.opt["status"])
		if status == "" {
			status = workflow.Accepted
		}
		check(app.docs.Resolve(d, app.opt["answer"], app.opt["by"], app.opt["ref"], status, app.opt["replacement"], time.Now()))
		save(d, app.get(parent(id)))
		parentState(app.get(parent(id)))
	default:
		fail("expected plan submit ID or decision add|list|resolve ID")
	}
	app.show(d)
}

func (app *App) listDecisions(p *Doc) {
	if !p.Kind.Parent() {
		fail("expected a feature or issue")
	}
	items := app.docs.Children(p.ID, workflow.Decision)
	if app.opt["pending"] != "" {
		items = app.docs.PendingQuestions(p.ID)
	}
	if app.opt["json"] != "" {
		output(map[string]any{"version": 1, "items": items})
		return
	}
	for _, d := range items {
		fmt.Printf("%s  %s  %s", d.ID, d.Status, d.Name)
		if d.Status == workflow.Superseded {
			fmt.Print(" -> ", d.Metadata("Replacement"))
		}
		fmt.Println()
	}
}

func (app *App) addDecision(d, p *Doc) {
	if app.opt["routine"] != "" {
		d.Extra["DecisionType"] = "routine"
		d.Status = workflow.Accepted
		d.Body = "\n" + strings.Replace(templates.Text("decision.md"), "## Decision\n", "## Decision\n\n"+d.Name+"\n", 1)
		return
	}
	d.Extra["DecisionType"] = "question"
	d.Body = "\n" + strings.Replace(templates.Text("question.md"), "{{.}}", d.Name, 1)
	app.docs.UpdateQuestions(p)
}

func (app *App) validatePlanningArgs(a []string) {
	action := ""
	if len(a) > 1 {
		action = a[0] + " " + a[1]
	}
	for key, expected := range map[string]string{"pending": "decision list", "routine": "decision add", "answer": "decision resolve", "replacement": "decision resolve"} {
		if _, ok := app.opt[key]; ok && action != expected {
			fail("--%s requires %s", key, expected)
		}
	}
	if app.opt["routine"] != "" && len(a) != 4 {
		fail("expected decision add ID NAME --routine")
	}
	if a[0] == "plan" || a[0] == "decision" && action != "decision add" {
		if len(a) != 3 {
			fail("expected action and ID")
		}
	}
}
