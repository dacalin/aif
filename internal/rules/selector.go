package rules

import (
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"

	"ai-factory/internal/config"
)

type Scope struct {
	Event             config.Event
	Components, Paths []string
	Name, Component   string
	All, List         bool
}

type Check struct {
	Name string
	config.Rule
}

func Select(c config.Config, q Scope) ([]Check, []string, error) {
	var names []string
	if q.Component == "" {
		names = append(names, c.Global...)
	}
	components, err := q.components(c)
	if err != nil {
		return nil, nil, err
	}
	for _, name := range components {
		comp, ok := c.Components[name]
		if !ok {
			return nil, nil, fmt.Errorf("undefined component %s", name)
		}
		names = append(names, comp.Rules...)
	}
	names, err = q.manualNames(c, names)
	if err != nil {
		return nil, nil, err
	}
	return q.orderedChecks(c, names), components, nil
}

func matches(patterns, files []string) bool {
	for _, pattern := range patterns {
		for _, file := range files {
			ok, _ := path.Match(pattern, file)
			if ok || strings.HasSuffix(pattern, "/**") && strings.HasPrefix(file, strings.TrimSuffix(pattern, "**")) {
				return true
			}
		}
	}
	return false
}

func (q Scope) components(c config.Config) ([]string, error) {
	var components []string
	if q.Event == config.Manual {
		if q.Component != "" {
			components = []string{q.Component}
		} else {
			for name := range c.Components {
				components = append(components, name)
			}
		}
	} else {
		if !q.Event.Valid() {
			return nil, fmt.Errorf("provide a supported --event")
		}
		components = append(components, q.Components...)
		for name, comp := range c.Components {
			if matches(comp.Paths, q.Paths) {
				components = append(components, name)
			}
		}
	}
	sort.Strings(components)
	components = slices.Compact(components)
	return components, nil
}

func (q Scope) orderedChecks(c config.Config, names []string) []Check {
	var checks []Check
	seen := map[string]bool{}
	for _, kind := range []config.RuleType{config.Command, config.Go, config.Skill} {
		for _, name := range names {
			r := c.Rules[name]
			if seen[name] || r.Type != kind {
				continue
			}
			if q.Event == config.Manual {
				if kind == config.Skill && !q.All && q.Name == "" && !q.List {
					continue
				}
			} else if !slices.Contains(r.Events, q.Event) {
				continue
			}
			seen[name] = true
			checks = append(checks, Check{name, r})
		}
	}
	return checks
}

func (q Scope) manualNames(c config.Config, names []string) ([]string, error) {
	if q.Name != "" {
		if _, ok := c.Rules[q.Name]; !ok {
			return nil, fmt.Errorf("invalid rule %s", q.Name)
		}
		if q.Component != "" && !slices.Contains(names, q.Name) {
			return nil, fmt.Errorf("rule %s is not bound to %s", q.Name, q.Component)
		}
		names = []string{q.Name}
	} else if q.List && q.Component == "" {
		names = nil
		for name := range c.Rules {
			names = append(names, name)
		}
		sort.Strings(names)
	}
	return names, nil
}

// ForContext returns global and scoped bindings, including reviews, without
// executing checks or filtering by an individual event.
func ForContext(c config.Config, components []string, name string) ([]Check, error) {
	if name == "" {
		scoped := make(map[string]config.Component)
		for _, key := range components {
			comp, ok := c.Components[key]
			if !ok {
				return nil, fmt.Errorf("undefined component %s", key)
			}
			scoped[key] = comp
		}
		c.Components = scoped
	}
	checks, _, err := Select(c, Scope{Event: config.Manual, All: true, Name: name})
	return checks, err
}
