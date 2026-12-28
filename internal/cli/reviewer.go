package cli

import (
	"encoding/json"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"text/template"
	"time"

	"ai-factory/internal/config"
	"ai-factory/internal/rules"
	"ai-factory/internal/workflow"
	"ai-factory/migrations"
	"ai-factory/templates"
)

func (app *App) independentReview() bool {
	// loadConfig has already rejected versions outside the migration chain.
	switch migrations.Version(app.cfg.FactoryVersion) {
	case "0.0.1", "0.0.2", "0.0.3":
		return false
	default:
		return true
	}
}

func (app *App) validateReviewConfig() {
	app.validateAssignments()
	if !app.independentReview() {
		return
	}
	if app.cfg.ReviewMaxRounds < 1 {
		fail("set reviewMaxRounds to a positive integer")
	}
	for _, name := range app.requiredReviews() {
		r := app.cfg.Rules[name]
		if app.reviewer(name) != "independent" || !contains(app.cfg.Global, name) || r.Type != config.Skill || !r.Required || !slices.Contains(r.Events, config.BeforeClose) {
			fail("expected required global before_close skill %s", name)
		}
	}
}

func (app *App) validateReviewArgs(args []string) {
	_, report := app.opt["report"]
	prepare := app.opt["prepare"] != ""
	if !report && !prepare {
		return
	}
	if len(args) != 2 || args[0] != "review" || report == prepare || report && app.opt["report"] == "" {
		fail("use review ID --prepare or review ID --report FILE")
	}
}

func (app *App) recordReview(d *Doc, rule string) {
	if app.opt["prepare"] != "" || app.opt["report"] != "" {
		app.independentRound(d)
		return
	}
	if app.reviewer(rule) == "independent" {
		fail("independent review required, use review ID --prepare")
	}
	app.review(d, rule)
	app.show(d)
}

func (app *App) independentRound(p *Doc) {
	if !app.independentReview() {
		fail("independent reviews require factoryVersion 0.0.4 or later")
	}
	if !p.Kind.Parent() {
		fail("review the parent feature or issue")
	}
	app.requireApprovals(p)
	check(app.docs.CheckReviewHistory(p))
	source := snapshot()
	limit := app.cfg.ReviewMaxRounds
	check(app.docs.ReviewReady(p, source, limit))
	policy := app.reviewPolicy(p.ID)
	scope := app.reviewScope(p, source, policy)
	round := len(app.docs.Children(p.ID, workflow.Review)) + 1
	rubrics := app.reviewRubrics(policy.Names)
	encoded, err := json.Marshal(rubrics)
	check(err)
	token := hash(append([]byte(scope+p.Metadata("ReviewHistory")), encoded...))
	if app.opt["prepare"] != "" {
		output(map[string]any{"id": p.ID, "round": round, "limit": limit, "snapshot": token, "rules": policy.Names})
		return
	}
	report := readReport(app.opt["report"])
	outcome, err := app.docs.EvaluateReview(p.ID, report, token, policy)
	check(err)
	if !maps.Equal(rubrics, app.reviewRubrics(policy.Names)) {
		fail("stale review rubrics")
	}
	if snapshot() != source || app.reviewScope(p, source, app.reviewPolicy(p.ID)) != scope {
		fail("source changed during review submission")
	}
	record := app.docs.ReviewRecord(p, report, outcome, formatReview(report), time.Now())
	if exists(record.Path) || app.docs[record.ID] != nil {
		fail("review already exists: %s", record.Path)
	}
	app.docs[record.ID] = record
	p.Extra["ReviewScope"] = scope
	p.Extra["ReviewHistory"] = app.docs.ReviewHistory(p.ID)
	p.SyncReviewEscalation(limit)
	for _, result := range report.Results {
		stampReview(p, result.Rule, result.Verdict, record.ID+" "+result.Rule+" ("+result.Verdict+")", source, rubrics[result.Rule])
	}
	save(record, p)
	parentState(p)
	app.show(p)
}

func readReport(file string) workflow.ReviewReport {
	var input io.Reader = os.Stdin
	if file != "-" {
		f, err := os.Open(file)
		check(err)
		defer f.Close()
		input = f
	}
	dec := json.NewDecoder(input)
	dec.DisallowUnknownFields()
	var report workflow.ReviewReport
	check(dec.Decode(&report))
	if dec.Decode(new(any)) != io.EOF {
		fail("expected a single JSON review report")
	}
	return report
}

func formatReview(report workflow.ReviewReport) string {
	var buf strings.Builder
	t, err := template.New("report").Parse(templates.Text("review.md"))
	check(err)
	check(t.Execute(&buf, report))
	// Normalize before hashing so the Markdown loader sees the same text.
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(buf.String())
}

func (app *App) reviewMetadata(d *Doc) map[string]any {
	meta := d.Extra
	if !app.independentReview() || !d.Kind.Parent() || d.Metadata("ReviewScope") == "" {
		return meta
	}
	if app.reviewScope(d, d.Metadata("Tested"), app.reviewPolicy(d.ID)) == d.Metadata("ReviewScope") && app.docs.ReviewHistory(d.ID) == d.Metadata("ReviewHistory") {
		return meta
	}
	filtered := maps.Clone(meta)
	for name := range app.cfg.Rules {
		if app.reviewer(name) == "independent" {
			delete(filtered, "Review-"+name)
		}
	}
	return filtered
}

func (app *App) requireReview(p *Doc) {
	if !app.independentReview() {
		return
	}
	if p.Metadata("ReviewOutcome") != string(workflow.Accepted) || p.Metadata("ReviewHistory") == "" {
		fail("pending review for %s (%s), inspect aif context %s --full", p.ID, p.Status, p.ID)
	}
	if app.reviewScope(p, snapshot(), app.reviewPolicy(p.ID)) != p.Metadata("ReviewScope") {
		fail("stale review, rerun integration and request a new review")
	}
	check(app.docs.CheckReviewHistory(p))
}

// Configured rubrics may live outside the source snapshot.
func (app *App) reviewRubrics(names []string) map[string]string {
	hashes := map[string]string{}
	for _, name := range names {
		digest, err := rules.Rubric(app.cfg.Rules[name].Source)
		check(err)
		hashes[name] = digest
	}
	return hashes
}
