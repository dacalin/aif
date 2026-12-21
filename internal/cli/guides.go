package cli

import (
	"path/filepath"
	"strings"

	"ai-factory/internal/config"
	"ai-factory/internal/documents"
	"ai-factory/migrations"
)

func (app *App) modern() bool {
	return migrations.Version(app.cfg.FactoryVersion) != "0.0.1"
}

func guidePath(area, name, file string) string {
	if !filepath.IsLocal(name) || strings.ContainsAny(name, "/\\") || name == "." {
		fail("invalid %s name %q", area, name)
	}
	return "aif/" + area + "/" + name + "/" + file
}

func rulePath(name string, r config.Rule) string {
	if r.Type == config.Skill {
		return r.Source
	}
	return guidePath("rules", name, "RULE.md")
}

func (app *App) guide(path, name string, full bool) documents.Guide {
	g, err := documents.GuideHeader(path, name)
	if err != nil && !app.modern() {
		g = documents.Guide{Name: name, Path: path, Description: "Legacy documentation. Run aif migrations."}
		if !exists(path) {
			return g
		}
		full = true
	} else {
		check(err)
	}
	if full {
		g.Content = string(read(path))
	}
	return g
}

func (app *App) validateGuides() {
	if !app.modern() {
		return
	}
	app.architectureGuide(false)
	bound := map[string]bool{}
	for _, name := range app.cfg.Global {
		bound[name] = true
	}
	for name, c := range app.cfg.Components {
		app.guide(guidePath("components", name, "architecture.md"), name, false)
		for _, key := range c.Rules {
			bound[key] = true
		}
	}
	for key, r := range app.cfg.Rules {
		if !bound[key] {
			fail("unbound rule %s", key)
		}
		g := app.guide(rulePath(key, r), key, r.Type == config.Skill)
		if r.Type == config.Skill && !hasRubric(g.Content) {
			fail("%s: empty skill rubric", g.Path)
		}
	}
}

func hasRubric(text string) bool {
	parts := strings.SplitN(strings.ReplaceAll(text, "\r\n", "\n"), "\n---\n", 2)
	return len(parts) == 2 && strings.TrimSpace(parts[1]) != ""
}

func (app *App) architectureGuide(full bool) documents.Guide {
	const path = "aif/architecture.md"
	if !exists(path) && !app.modern() {
		return documents.Guide{}
	}
	return app.guide(path, "architecture", full)
}
