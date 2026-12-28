package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ai-factory/internal/decisions"
	"ai-factory/internal/documents"
	"ai-factory/internal/workflow"
	"ai-factory/templates"
)

func (app *App) show(d *Doc) {
	if app.opt["worktree"] != "" {
		d.Worktree, _ = os.Getwd()
		d.Branch = parent(d.ID)
		if app.opt["json"] == "" {
			fmt.Println("Worktree:", d.Worktree, "Branch:", d.Branch)
		}
	}
	if app.opt["json"] != "" {
		output(map[string]any{"document": d, "version": 1, "checks": app.report.Checks, "results": app.report.Results})
	} else {
		fmt.Printf("%s  %s  %s\n", d.ID, d.Status, d.Path)
	}
}

func (app *App) create(kind, id, name, path, body string) *Doc {
	if name == "" || slug(name) == "" {
		fail("provide a name")
	}
	if exists(path) || app.docs[id] != nil {
		fail("already exists: %s", path)
	}
	d := &Doc{ID: id, Kind: workflow.Kind(kind), Name: name, Status: "TODO", Description: app.opt["description"], Components: split(app.opt["components"]), Path: path, Body: "\n" + body, Extra: map[string]any{}}
	if kind == "adr" || kind == "decision" {
		d.Status = "Proposed"
	}
	app.docs[id] = d
	return d
}

func (app *App) newItem(kind, name string) {
	if kind != "feature" && kind != "issue" {
		fail("expected feature or issue")
	}
	if slug(name) == "" {
		fail("provide a name")
	}
	id := app.newID(kind, name)
	file := "plan.md"
	if kind == "issue" {
		file = "investigation.md"
	}
	if app.opt["worktree"] != "" {
		ref := app.base()
		if ref == "" {
			fail("set git.base or --base before creating a worktree")
		}
		dir := app.addTree(id, ref, false)
		check(os.Chdir(dir))
	}
	dir := filepath.Join("aif", kind+"s", "open", id)
	d := app.create(kind, id, name, filepath.Join(dir, file), templates.Text(kind+"/"+file))
	if app.planning() {
		d.Status = workflow.Planning
	}
	if kind == "issue" {
		s := app.create("solution", id+"/solution", "Solution", filepath.Join(dir, "solution.md"), templates.Text("issue/solution.md"))
		save(s, d)
	} else {
		save(d)
	}
	_ = timing(d.ID, "Planning", "agent", "", "", true)
	app.show(d)
}

func (app *App) audit() {
	app.validateGuides()
	for _, d := range app.docs {
		if d.Kind == "adr" && d.Status == "Accepted" && !d.Approved() {
			fail("stale approval for %s", d.ID)
		}
		if d.Kind == "task" && d.Status == "Done" && !d.Evidence("Unit").Passed() {
			fail("%s lacks unit evidence", d.ID)
		}
		if d.Kind != "feature" && d.Kind != "issue" {
			continue
		}
		app.auditParent(d)
	}
}

func (app *App) documentation(p *Doc, live bool) {
	if !templates.Complete(p.Body) {
		fail("complete documentation impact checklist in %s", p.Path)
	}
	for _, a := range app.docs {
		if a.Kind != "adr" || a.Work() != p.ID || a.Status != "Accepted" {
			continue
		}
		found := app.architectureLinked(a, live)
		if !found {
			fail("update architecture.md with a link to %s", a.ID)
		}
	}
}

func (app *App) workflow(cmd, id, arg, name string) {
	if cmd == "new" {
		app.newItem(id, arg)
		return
	}
	if cmd == "plan" || cmd == "decision" && id != "add" {
		app.planningCommand(cmd, id, arg)
		return
	}
	if cmd == "task" || cmd == "decision" || cmd == "adr" {
		app.addChild(cmd, id, arg, name)
		return
	}
	if cmd == "test" {
		id, arg = arg, id
	}
	d := app.get(id)
	if cmd == "approve" {
		app.approve(d)
		return
	}
	p := app.prepareTransition(cmd, arg, d)
	if p == nil {
		return
	}
	app.transition(cmd, arg, d, p)
}

func target(m workflow.Records, d, p *Doc) *Doc { t, err := m.StartTarget(d, p); check(err); return t }

func (app *App) newID(kind, name string) string {
	used := map[string]bool{}
	for _, w := range trees() {
		for _, typeName := range []string{"open", "done"} {
			entries, _ := os.ReadDir(filepath.Join(w.Path, "aif", kind+"s", typeName))
			for _, e := range entries {
				used[e.Name()] = true
			}
		}
	}
	id := strings.ToUpper(kind[:1]) + "-" + slug(name) + "-" + code()
	for used[id] || app.docs[id] != nil {
		id = id[:len(id)-3] + code()
	}
	return id
}

func (app *App) auditParent(d *Doc) {
	check(app.docs.CheckReviewHistory(d))
	if app.planning() && d.Status.PlanningStage() {
		if strings.Contains(d.Path, "/done/") {
			fail("planning item must be open")
		}
		check(app.docs.CheckPlanning(d))
		return
	}
	if app.modern() && (d.Metadata("PlanDigest") != "" || d.Status != workflow.Done && (app.planning() || d.Status != workflow.TODO)) {
		check(app.docs.RequirePlan(d))
	}
	app.auditPhase(d)
}

func (app *App) auditPhase(d *Doc) {
	if d.Status == "Done" {
		if !d.Evidence("Integration").Passed() {
			fail("missing test evidence for %s", d.ID)
		}
		if !strings.Contains(d.Path, "/done/") || app.docs.Phase(d.ID) != "Integration Tests" {
			fail("inconsistent closure: %s", d.ID)
		}
		check(app.docs.ApprovalRequired(d.ID))
		app.documentation(d, false)
	} else if strings.Contains(d.Path, "/done/") || app.docs.ExpectedPhase(d) != d.Status {
		fail("%s: expected open status %s", d.ID, app.docs.ExpectedPhase(d))
	}
}

func (app *App) architectureLinked(a *Doc, live bool) bool {
	found := false
	var paths []string
	for _, component := range a.Components {
		paths = append(paths, guidePath("components", component, "architecture.md"))
	}
	if len(paths) == 0 {
		paths, _ = filepath.Glob("aif/components/*/architecture.md")
	}
	for _, file := range append(paths, "aif/architecture.md") {
		if !exists(file) || !linksADR(file, a, app.modern() && app.docs[a.Work()].Metadata("PlanDigest") != "") {
			continue
		}
		if live && app.base() != "" {
			old, e := git(".", "show", app.base()+":"+file)
			if e == nil && strings.Contains(old, a.ID) {
				continue
			}
		}
		found = true
	}
	return found
}

func (app *App) addChild(cmd, id, arg, name string) {
	if cmd == "adr" && id == "supersede" {
		old, next := app.get(arg), app.get(app.opt["by"])
		check(app.docs.Supersede(old, next))
		save(old, next)
		app.show(old)
		return
	}
	if id != "add" {
		fail("expected add ID NAME")
	}
	p := app.get(arg)
	if (p.Kind != "feature" && p.Kind != "issue") || p.Status == "Done" {
		fail("expected open feature or issue")
	}
	d := app.createChild(cmd, p, name)
	if cmd == "decision" && app.planning() {
		app.addDecision(d, p)
	} else {
		app.attachChild(d, p)
	}
	save(d, p)
	if cmd == "decision" && p.Status == workflow.WaitingDecision {
		parentState(p)
	}
	app.show(d)
}

func (app *App) createChild(cmd string, p *Doc, name string) *Doc {
	n := len(app.docs.Children(p.ID, workflow.Kind(cmd))) + 1
	key := fmt.Sprintf("%s/%s-%03d", p.ID, strings.ToUpper(cmd[:1]), n)
	path := filepath.Join(filepath.Dir(p.Path), fmt.Sprintf("%s-%03d.md", cmd, n))
	body := templates.Text(cmd + ".md")
	if cmd == "task" {
		taskID := app.docs.NextTask(p.ID)
		key = taskID.String()
		path = filepath.Join(filepath.Dir(p.Path), "task-"+strings.TrimPrefix(taskID.Local, "T-")+".md")
	}
	if cmd == "adr" {
		key = "ADR-" + slug(name) + "-" + code()
		path = "aif/adr/" + key + ".md"
	}
	d := app.create(cmd, key, name, path, body)
	if len(d.Components) == 0 {
		d.Components = p.Components
	}
	return d
}

func (app *App) attachChild(d, p *Doc) {
	cmd := string(d.Kind)
	if cmd == "adr" {
		if app.planning() && p.Status == workflow.WaitingApproval {
			p.Status = workflow.Planning
			delete(p.Extra, "SubmittedDigest")
		}
		d.Extra["Work"] = p.ID
	}
	if cmd == "task" {
		d.DependsOn = split(app.opt["after"])
		check(app.docs.Validate())
	}
	delete(p.Extra, "UnitCoverage")
	delete(p.Extra, "Integration")
	if !p.Status.PlanningStage() {
		p.Status = app.docs.Phase(p.ID)
	}
}

func (app *App) approve(d *Doc) {
	digest := d.ApprovalDigest()
	if d.Kind.Parent() && d.Status != workflow.Done {
		check(app.docs.ApprovalRequired(d.ID))
		var err error
		digest, err = app.docs.PlanDigest(d)
		check(err)
		if app.planning() && (d.Status != workflow.WaitingApproval || d.Metadata("SubmittedDigest") != digest) {
			fail("missing or stale submission, run aif plan submit %s before approval", d.ID)
		}
	} else if d.Kind != workflow.ADR {
		fail("expected an ADR or open feature or issue")
	}
	approval, err := decisions.New(app.opt["by"], app.opt["ref"], digest, time.Now())
	check(err)
	if d.Kind == workflow.ADR {
		if d.Status == workflow.Superseded {
			fail("cannot approve superseded ADR")
		}
		d.Approve(approval)
	} else {
		d.ApprovePlan(approval)
		if app.planning() {
			d.Status = app.docs.Phase(d.ID)
			delete(d.Extra, "SubmittedDigest")
		}
	}
	check(app.docs.ValidateSupersession())
	save(d)
	if d.Kind.Parent() {
		parentState(d)
	}
	app.show(d)
}

func (app *App) runTests(arg string, d, p *Doc) {
	stage := "Unit"
	if arg == "unit" {
		check(d.BeginUnit())
		p.Status = app.docs.Phase(p.ID)
		save(d, p)
	} else if arg == "integration" && p == d {
		stage = "Integration"
		check(app.docs.BeginIntegration(p))
		save(p)
		// The lock is shared by all writers, so identify this run explicitly.
		if os.WriteFile(integrationMarker, []byte(d.ID), 0600) == nil {
			defer os.Remove(integrationMarker)
		}
		app.runChecks("integration", d.ID)
	} else {
		fail("start a task for unit tests or finish all tasks for integration")
	}
	err := app.timedSuite(arg, d)
	stamp := ""
	if err == nil {
		stamp = snapshot()
	}
	d.RecordTest(stage, err, stamp)
	p.Status = app.docs.Phase(p.ID)
	if d == p {
		if err == nil && app.independentReview() {
			p.AwaitReview(time.Now(), app.cfg.ReviewMaxRounds, app.reviewPolicy(p.ID).Names...)
		}
		save(p)
		parentState(p)
	} else {
		save(d, p)
		parentState(p)
	}
	check(err)
	app.show(d)
}

func (app *App) closeItem(d, p *Doc) {
	if d != p {
		fail("close a feature or issue")
	}
	check(app.docs.CanClose(p, snapshot()))
	app.documentation(p, true)
	app.requireReview(p)
	app.runChecks("before_close", d.ID)
	// External checks may change guidance or work records outside the source snapshot.
	app.loadRecords("close")
	p = app.get(d.ID)
	app.requireApprovals(p)
	app.requireReview(p)
	app.documentation(p, true)
	changes, err := app.docs.Close(p, snapshot())
	check(err)
	check(documents.Save("done", changes...))
	state(p.ID, "Done")
	app.show(p)
}

func (app *App) transition(cmd, arg string, d, p *Doc) {
	id := d.ID
	switch cmd {
	case "start":
		if p.Status == "TODO" {
			app.runChecks("plan_ready", p.ID)
		}
		d = target(app.docs, d, p)
		if d == p {
			app.show(p)
			return
		}
		app.runChecks("task_start", d.ID)
		check(d.Start())
	case "test":
		app.runTests(arg, d, p)
		return
	case "finish":
		check(d.CanFinish(snapshot()))
		app.runChecks("task_finish", id)
		check(d.Finish(snapshot(), time.Now()))
	case "close":
		app.closeItem(d, p)
		return
	case "reopen":
		moveTo := ""
		if p.Status == workflow.Done {
			moveTo = "open"
		}
		changed, err := app.docs.Reopen(p, d, app.opt["reason"])
		check(err)
		check(documents.Save(moveTo, changed...))
		onReopen(changed)
		app.show(p)
		return
	default:
		fail("unknown command %q", cmd)
	}
	p.Status = app.docs.Phase(p.ID)
	save(d, p)
	afterTransition(cmd, d, p)
	if cmd == "start" && app.opt["worktree"] == "" {
		resumeClock("", p.ID)
	}
	app.show(d)
}

func (app *App) prepareTransition(cmd, arg string, d *Doc) *Doc {
	id := d.ID
	p := app.get(parent(id))
	if p.Kind != "feature" && p.Kind != "issue" {
		fail("expected a feature, issue or task")
	}
	if p.Status == "Done" && cmd != "reopen" {
		fail("reopen %s first", p.ID)
	}
	if cmd == "review" {
		app.recordReview(d, arg)
		return nil
	}
	if cmd != "reopen" {
		app.requireApprovals(p)
	}
	return p
}

func (app *App) requireApprovals(p *Doc) {
	check(app.docs.ApprovalRequired(p.ID))
	if app.modern() {
		check(app.docs.RequirePlan(p))
	}
}

func linksADR(file string, a *Doc, strict bool) bool {
	text := string(read(file))
	if !strict {
		return strings.Contains(text, a.ID)
	}
	target, err := filepath.Rel(filepath.Dir(file), a.Path)
	return err == nil && strings.Contains(text, "]("+filepath.ToSlash(target)+")")
}
