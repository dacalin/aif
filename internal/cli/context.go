package cli

import (
	"fmt"
	"html"
	"path"
	"regexp"
	"sort"
	"strings"
	"text/template"

	"ai-factory/internal/config"
	"ai-factory/internal/documents"
	"ai-factory/internal/rules"
	"ai-factory/internal/workflow"
	"ai-factory/migrations"
	"ai-factory/templates"
)

type ruleContext struct {
	Reviewer string `json:"reviewer,omitempty"`
	documents.Guide
	Type     config.RuleType `json:"type"`
	Required bool            `json:"required"`
	Events   []config.Event  `json:"events"`
	Argv     []string        `json:"argv,omitempty"`
	Package  string          `json:"package,omitempty"`
	Empty    bool            `json:"expectEmptyStdout,omitempty"`
	Timeout  string          `json:"timeout,omitempty"`
}

type projectContext struct {
	Version        int                 `json:"version"`
	FactoryVersion string              `json:"factoryVersion"`
	Config         string              `json:"config"`
	Documentation  []string            `json:"documentation"`
	Guides         []documents.Guide   `json:"guides"`
	Rules          []ruleContext       `json:"rules"`
	Tests          map[string][]string `json:"tests,omitempty"`
	Coverage       *config.Coverage    `json:"coverage,omitempty"`
	Item           *Doc                `json:"item,omitempty"`
	Related        []*Doc              `json:"related,omitempty"`
	Bodies         map[string]string   `json:"bodies,omitempty"`
	ADRs           []*Doc              `json:"adrs,omitempty"`
}

func (app *App) showContext(id string) {
	full := app.opt["full"] != ""
	key := app.opt["rule"]
	ctx := projectContext{Version: 1, FactoryVersion: migrations.Version(app.cfg.FactoryVersion), Config: "aif/config.yaml", Rules: []ruleContext{}, Bodies: map[string]string{}}
	var scope []string
	if key == "" {
		ctx.Tests, ctx.Coverage = app.cfg.Tests, app.cfg.Coverage
		scope = app.contextScope(&ctx, id, full)
		app.projectGuides(&ctx, scope, full)
	}
	checks, err := rules.ForContext(app.cfg, scope, key)
	check(err)
	for _, c := range checks {
		g := app.guide(rulePath(c.Name, c.Rule), c.Name, full || key != "")
		ctx.Documentation = append(ctx.Documentation, g.Path)
		r := ruleContext{Reviewer: app.reviewer(c.Name), Guide: g, Type: c.Type, Required: c.Required, Events: c.Events, Argv: c.Argv, Package: c.Package, Empty: c.Empty}
		if c.Timeout != 0 {
			r.Timeout = c.Timeout.String()
		}
		ctx.Rules = append(ctx.Rules, r)
	}
	if app.opt["json"] != "" {
		output(ctx)
		return
	}
	fmt.Print(ctx.markdown())
}

func (app *App) contextScope(ctx *projectContext, id string, full bool) []string {
	var scope []string
	if id != "" {
		ctx.Item = app.get(id)
		scope = ctx.Item.Components
		if ctx.Item.Kind == workflow.ADR {
			id = ctx.Item.Work()
		}
	}
	if key := app.opt["component"]; key != "" {
		scope = []string{key}
	}
	if id == "" && len(scope) == 0 {
		for name := range app.cfg.Components {
			scope = append(scope, name)
		}
		sort.Strings(scope)
	}
	app.contextRecords(ctx, id, full)
	return scope
}

func (app *App) contextRecords(ctx *projectContext, id string, full bool) {
	for _, d := range app.docs.Sorted() {
		ctx.addDecision(d, full)
		if id == "" || (parent(d.ID) != parent(id) && d.Work() != parent(id)) {
			continue
		}
		ctx.Related = append(ctx.Related, d)
		if needsBody(d, id, full) || ctx.Item == d {
			record, err := documents.Parse(d.Path, read(d.Path))
			check(err)
			ctx.Bodies[d.ID] = record.Body
		}
	}
}

func (app *App) projectGuides(ctx *projectContext, scope []string, full bool) {
	const overview = "aif/overview.md"
	if exists(overview) {
		ctx.add(documents.Guide{Path: overview, Name: "Overview", Content: string(read(overview))})
	}
	ctx.add(app.architectureGuide(full))
	ctx.legacy("aif/rules.md")
	for _, name := range scope {
		if _, ok := app.cfg.Components[name]; !ok && app.modern() {
			fail("undefined component %s", name)
		}
		path := guidePath("components", name, "architecture.md")
		if app.modern() || exists(path) {
			ctx.add(app.guide(path, name, full))
		}
		ctx.legacy(guidePath("components", name, "rules.md"))
	}
}

func (ctx *projectContext) legacy(path string) {
	if exists(path) {
		ctx.add(documents.Guide{Path: path, Name: "Legacy conventions", Content: string(read(path))})
	}
}

func (ctx *projectContext) add(g documents.Guide) {
	if g.Path == "" {
		return
	}
	ctx.Documentation = append(ctx.Documentation, g.Path)
	ctx.Guides = append(ctx.Guides, g)
}

func (ctx projectContext) markdown() string {
	t, err := template.New("context").Funcs(template.FuncMap{
		"record": ctx.record, "guide": renderGuide, "policy": renderPolicy,
	}).Parse(templates.Text("context.md"))
	check(err)
	var b strings.Builder
	check(t.Execute(&b, ctx))
	return b.String()
}

func renderGuide(g documents.Guide) string {
	kind := "architecture"
	switch path.Base(g.Path) {
	case "overview.md":
		kind = "overview"
	case "rules.md":
		kind = "rule"
	}
	return guideDocument(g, kind)
}

func renderPolicy(r ruleContext) string {
	kind := "rule"
	if r.Type == config.Skill {
		kind = "skill"
	}
	return guideDocument(r.Guide, kind)
}

func guideDocument(g documents.Guide, kind string) string {
	if g.Content != "" || g.Description == "" {
		return renderDocument(g.Path, kind, true, g.Content)
	}
	return renderDocument(g.Path, kind, false, g.Description)
}

func renderDocument(source, kind string, full bool, body string) string {
	mode := "summary"
	if full {
		mode = "full"
	}
	// Keep examples of the delimiters from closing or nesting a source.
	tags := regexp.MustCompile(`<(/?document[[:space:]/>])`)
	body = tags.ReplaceAllString(body, "&lt;$1")
	body = strings.Trim(body, "\n")
	return fmt.Sprintf("<document path=\"%s\" type=\"%s\" mode=\"%s\">\n\n%s\n\n</document>",
		html.EscapeString(source), html.EscapeString(kind), mode, body)
}

func (ctx projectContext) record(d *Doc, missingApproval bool) string {
	b := new(strings.Builder)
	fmt.Fprintf(b, "\n### %s · %s (%s)\n\n", d.ID, d.Name, d.Status)
	if d.SupersededBy != "" {
		fmt.Fprintf(b, "Superseded by %s\n", d.SupersededBy)
	}
	if len(d.Supersedes) > 0 {
		fmt.Fprintf(b, "Supersedes %s\n", strings.Join(d.Supersedes, ", "))
	}
	if missingApproval {
		b.WriteString("Human approval missing or stale.\n")
	}
	if d.Kind.Parent() && d.Metadata("PlanReviewer") != "" {
		fmt.Fprintf(b, "Plan review by %s (%s)\n", d.Metadata("PlanReviewer"), d.Metadata("PlanReference"))
	}
	if len(d.DependsOn) > 0 {
		fmt.Fprintf(b, "Depends on %s\n", strings.Join(d.DependsOn, ", "))
	}
	if len(d.BlockedBy) > 0 {
		fmt.Fprintf(b, "Blocked by %s\n", strings.Join(d.BlockedBy, ", "))
	}
	body, full := ctx.Bodies[d.ID]
	if !full {
		body = d.Description
		if body == "" {
			body = d.Name
		}
	} else if d.Description != "" && d.Kind != workflow.ADR {
		body = d.Description + "\n\n" + body
	}
	fmt.Fprintln(b, renderDocument(d.Path, string(d.Kind), full, body))
	return b.String()
}

func needsBody(d *Doc, id string, full bool) bool {
	return full || d.ID == id || d.Kind.Parent() || d.Kind == workflow.Solution || d.Question() || d.Kind == workflow.Review
}

func (ctx *projectContext) addDecision(d *Doc, full bool) {
	if d.Kind != workflow.ADR || d.Status != workflow.Accepted || !d.Approved() {
		return
	}
	summary := *d
	if summary.Description == "" {
		summary.Description = decisionSummary(d.Body)
	}
	ctx.ADRs = append(ctx.ADRs, &summary)
	if full || ctx.Item == d {
		ctx.Bodies[d.ID] = d.Body
	}
}

func decisionSummary(body string) string {
	inside := false
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "## ") {
			inside = strings.TrimSpace(line) == "## Decision"
			continue
		}
		if inside && strings.TrimSpace(line) != "" {
			text := []rune(strings.TrimSpace(line))
			if len(text) > 300 {
				return string(text[:300]) + "…"
			}
			return string(text)
		}
	}
	return ""
}
