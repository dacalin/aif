package config

import (
	"bytes"
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type RuleType string

const (
	Command RuleType = "command"
	Go      RuleType = "go"
	Skill   RuleType = "skill"
)

type Event string

const (
	Manual      Event = "manual"
	TaskStart   Event = "task_start"
	TaskFinish  Event = "task_finish"
	PlanReady   Event = "plan_ready"
	Integration Event = "integration"
	BeforeClose Event = "before_close"
	PreCommit   Event = "pre_commit"
	CI          Event = "ci"
)

func (e Event) Valid() bool {
	switch e {
	case TaskStart, TaskFinish, PlanReady, Integration, BeforeClose, PreCommit, CI:
		return true
	}
	return false
}

type Coverage struct {
	Minimum int
	Include []string
	Exclude []string
}

type Config struct {
	ReviewMaxRounds int       `yaml:"reviewMaxRounds,omitempty"`
	FactoryVersion  string    `yaml:"factoryVersion,omitempty"`
	Coverage        *Coverage `yaml:"coverage,omitempty"`
	Version         int
	Git             struct{ Base string }
	Global          []string
	Rules           map[string]Rule
	Components      map[string]Component
	Tests           map[string][]string
	Parallelism     int `yaml:"parallelism,omitempty"`
}

type Component struct{ Paths, Rules []string }
type Rule struct {
	Reviewer        *string `yaml:"reviewer,omitempty"`
	Type            RuleType
	Package, Source string
	Events          []Event
	Argv            []string
	Required        bool
	Empty           bool          `yaml:"expectEmptyStdout"`
	Timeout         time.Duration `yaml:"timeout,omitempty"`
}

func Parse(raw []byte) (Config, error) {
	var c Config
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if e := dec.Decode(&c); e != nil {
		return c, e
	}
	if c.Version != 1 {
		return c, fmt.Errorf("unsupported config version")
	}
	if err := c.validateCoverage(); err != nil {
		return c, err
	}
	if c.Parallelism < 0 {
		return c, fmt.Errorf("parallelism must be non-negative")
	}
	for name, r := range c.Rules {
		if err := r.validate(name); err != nil {
			return c, err
		}
	}
	if err := c.validateBindings(); err != nil {
		return c, err
	}
	return c, nil
}

func (c Config) validateCoverage() error {
	if policy := c.Coverage; policy != nil {
		if policy.Minimum < 1 || policy.Minimum > 100 || len(policy.Include) == 0 {
			return fmt.Errorf("coverage requires minimum 1..100 and include patterns")
		}
		for _, pattern := range append(append([]string{}, policy.Include...), policy.Exclude...) {
			if _, err := path.Match(pattern, ""); err != nil || !filepath.IsLocal(pattern) || strings.Contains(pattern, "\\") || strings.HasPrefix(pattern, "./") {
				return fmt.Errorf("invalid coverage pattern %q", pattern)
			}
		}
		if !strings.Contains(strings.Join(c.Tests["unit"], " "), "{coverage}") {
			return fmt.Errorf("tests.unit must write LCOV to {coverage}")
		}
	}
	return nil
}

func (c Config) validateBindings() error {
	names := append([]string{}, c.Global...)
	for _, comp := range c.Components {
		names = append(names, comp.Rules...)
		for _, pattern := range comp.Paths {
			if _, e := filepath.Match(pattern, ""); e != nil {
				return fmt.Errorf("invalid component pattern %q: %w", pattern, e)
			}
		}
	}
	for _, name := range names {
		if _, ok := c.Rules[name]; !ok {
			return fmt.Errorf("invalid rule %s", name)
		}
	}
	return nil
}

func (r Rule) validate(name string) error {
	if r.Type != Command && r.Type != Go && r.Type != Skill {
		return fmt.Errorf("invalid rule %s", name)
	}
	if err := r.validateReviewer(name); err != nil {
		return err
	}
	if r.Timeout < 0 || len(r.Events) == 0 || !r.hasRunner() {
		return fmt.Errorf("incomplete rule %s", name)
	}
	for _, event := range r.Events {
		if !event.Valid() {
			return fmt.Errorf("unknown event %s in %s", event, name)
		}
	}
	return nil
}

func (r Rule) validateReviewer(name string) error {
	if r.Reviewer == nil {
		return nil
	}
	if r.Type != Skill {
		return fmt.Errorf("reviewer requires skill rule %s", name)
	}
	switch *r.Reviewer {
	case "implementer":
	case "independent":
		if len(r.Events) != 1 || r.Events[0] != BeforeClose {
			return fmt.Errorf("independent reviewer requires only before_close for %s", name)
		}
	default:
		return fmt.Errorf("unsupported reviewer for %s", name)
	}
	return nil
}

func (r Rule) hasRunner() bool {
	switch r.Type {
	case Command:
		return len(r.Argv) > 0
	case Skill:
		return filepath.IsLocal(r.Source)
	case Go:
		return filepath.IsLocal(r.Package)
	}
	return false
}
