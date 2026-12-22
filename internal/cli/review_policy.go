package cli

import (
	"encoding/json"
	"path/filepath"
	"slices"

	"ai-factory/internal/config"
	"ai-factory/internal/rules"
	"ai-factory/internal/workflow"
	"ai-factory/migrations"
)

func (app *App) assignedReviews() bool {
	switch migrations.Version(app.cfg.FactoryVersion) {
	case "0.0.4", "0.0.5", "0.0.6":
		return false
	default:
		return app.independentReview()
	}
}

func (app *App) requiredReviews() []string {
	if app.assignedReviews() {
		return workflow.DefaultReviews()
	}
	return workflow.ReviewRules()
}

func (app *App) reviewer(name string) string {
	r := app.cfg.Rules[name]
	if r.Type != config.Skill {
		return ""
	}
	if r.Reviewer != nil {
		return *r.Reviewer
	}
	if app.independentReview() && !app.assignedReviews() && slices.Contains(workflow.ReviewRules(), name) {
		return "independent"
	}
	return "implementer"
}

// Use the same component and changed-path selection as the actual closure check.
func (app *App) reviewPolicy(id string) workflow.ReviewPolicy {
	policy := workflow.ReviewPolicy{Names: app.requiredReviews(), Advisory: map[string]bool{}}
	if !app.assignedReviews() {
		return policy
	}
	selected, _, err := rules.Select(app.cfg, app.eventScope(config.BeforeClose, id))
	check(err)
	for _, c := range selected {
		if app.reviewer(c.Name) != "independent" || slices.Contains(policy.Names, c.Name) {
			continue
		}
		policy.Names = append(policy.Names, c.Name)
		if !c.Required {
			policy.Advisory[c.Name] = true
		}
	}
	return policy
}

// Guidance is intentionally excluded from unit and integration fingerprints.
// Bind it separately so reconciliation can happen before review.
func (app *App) reviewScope(p *Doc, source string, policy workflow.ReviewPolicy) string {
	stamp := app.docs.ReviewStamp(p, source)
	if !app.assignedReviews() {
		return stamp
	}
	docs := map[string]string{}
	for _, pattern := range []string{"aif/*.md", "aif/components/*/*.md", "aif/adr/*.md"} {
		paths, err := filepath.Glob(pattern)
		check(err)
		for _, path := range paths {
			docs[filepath.ToSlash(path)] = hash(read(path))
		}
	}
	data, err := json.Marshal([]any{stamp, policy, docs})
	check(err)
	return hash(data)
}

func (app *App) validateAssignments() {
	for name, r := range app.cfg.Rules {
		if r.Reviewer != nil && !app.assignedReviews() {
			fail("reviewer on %s requires factoryVersion 0.0.7 or later", name)
		}
	}
}
