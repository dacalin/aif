package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"ai-factory/internal/config"
	"ai-factory/internal/coverage"
	gitclient "ai-factory/internal/git"
	"ai-factory/internal/rules"
	"ai-factory/internal/workflow"
	"path/filepath"
)

func snapshot() string { s, e := gitclient.Snapshot(); check(e); return s }

func (app *App) suite(name string, d *Doc) error {
	policy := app.cfg.Coverage
	if policy == nil {
		return app.runSuite(name, "")
	}
	dir, err := os.MkdirTemp("", "aif-unit-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	report := filepath.Join(dir, "coverage.info")
	before := snapshot()
	if err := app.runSuite("unit", report); err != nil {
		return err
	}
	if before != snapshot() {
		return fmt.Errorf("source changed during unit tests; ignore generated artifacts and retry")
	}
	summary, err := coverage.Check(*policy, app.base(), report)
	if summary != "" {
		d.Extra["UnitCoverage"] = summary
		if err == nil {
			fmt.Fprintln(os.Stderr, "Unit coverage:", summary)
		}
	}
	if err != nil || name == "unit" {
		return err
	}
	// Integration tests are written after the last task. Recheck the current
	// production diff with unit tests alone before running the combined suite.
	if err := app.runSuite(name, ""); err != nil {
		return err
	}
	if before != snapshot() {
		return fmt.Errorf("source changed during integration tests; rerun tests on current source")
	}
	return nil
}

func (app *App) runSuite(name, report string) error {
	args := app.cfg.Tests[name]
	if len(args) == 0 {
		return fmt.Errorf("configure tests.%s in aif/config.yaml", name)
	}
	if report != "" {
		args = append([]string{}, args...)
		for i := range args {
			args[i] = strings.ReplaceAll(args[i], "{coverage}", report)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	out, stderr, e := rules.Execute(ctx, args, nil, ".")
	fmt.Fprint(os.Stderr, out, stderr)
	return e
}

func (app *App) review(d *Doc, name string) {
	r := app.cfg.Rules[name]
	v, evidence := app.opt["verdict"], app.opt["evidence"]
	if r.Type != config.Skill || !contains([]string{"pass", "fail"}, v) || strings.TrimSpace(evidence) == "" {
		fail("expected skill name, --verdict pass|fail and --evidence")
	}
	rubric, err := rules.Rubric(r.Source)
	check(err)
	stampReview(d, name, v, evidence, snapshot(), rubric)
	save(d)
}

func stampReview(d *Doc, name, v, evidence, stamp, rubric string) {
	review := rules.Review{Verdict: v, Snapshot: stamp, Rubric: rubric, Evidence: evidence}
	d.Extra["Review-"+name] = review.Stamp()
	d.Extra["Evidence-"+name] = evidence
}

func (app *App) runChecks(event config.Event, id string) {
	if !event.Valid() {
		fail("provide a supported --event")
	}
	app.checkScope(app.eventScope(event, id), id)
}

func (app *App) eventScope(event config.Event, id string) rules.Scope {
	q := rules.Scope{Event: event}
	if id != "" {
		q.Components = append([]string{}, app.get(id).Components...)
		if id == parent(id) {
			for _, t := range app.docs.Children(id, workflow.Task) {
				q.Components = append(q.Components, t.Components...)
			}
		}
	}
	if event == config.PreCommit {
		if raw := app.opt["staged"]; raw != "" {
			q.Paths = strings.Split(strings.TrimSuffix(raw, "\x00"), "\x00")
		}
	} else {
		var err error
		q.Paths, err = gitclient.Changed(app.base(), event == config.CI)
		check(err)
	}
	return q
}

func (app *App) manualChecks() {
	q := rules.Scope{Event: config.Manual, Component: app.opt["component"], Name: app.opt["rule"], All: app.opt["all"] != "", List: app.opt["list"] != ""}
	if !q.List && app.opt["explain"] == "" {
		var e error
		q.Paths, e = gitclient.Files()
		check(e)
	}
	app.checkScope(q, app.opt["task"])
}

func (app *App) checkScope(q rules.Scope, id string) {
	var meta map[string]any
	if id != "" {
		meta = app.reviewMetadata(app.get(id))
	}
	checks, comps, err := rules.Select(app.cfg, q)
	check(err)
	var w io.Writer = os.Stdout
	if app.opt["json"] != "" {
		w = io.Discard
	}
	if q.List {
		for _, r := range checks {
			var events []string
			for _, event := range r.Events {
				events = append(events, string(event))
			}
			line := fmt.Sprintf("%s: %s (required=%t, events=%s)", r.Name, r.Type, r.Required, strings.Join(events, ","))
			if role := app.reviewer(r.Name); role != "" {
				line += " reviewer=" + role
			}
			app.report.Checks = append(app.report.Checks, line)
			fmt.Fprintln(w, line)
		}
		return
	}
	engine := rules.Engine{Parallelism: app.cfg.Parallelism, Runners: map[config.RuleType]rules.Runner{
		config.Command: rules.CommandRunner{},
		config.Go:      rules.GoRunner{},
		config.Skill:   rules.SkillRunner{Metadata: meta, Fingerprint: sync.OnceValues(gitclient.Snapshot)},
	}}
	preview := app.opt["explain"] != ""
	end := app.observeChecks(&engine, id, string(q.Event), len(checks), preview, w)
	batch := engine.Run(context.Background(), checks, rules.Input{Version: 1, ID: id, Event: q.Event, Components: comps, Paths: q.Paths}, preview)
	err = app.report.Add(batch, w, preview, q.Event == config.Manual || app.opt["event"] != "")
	end(err)
	check(err)
}
