package config

import (
	"strings"
	"testing"
)

func TestParseRuleValidation(t *testing.T) {
	for _, tc := range []struct{ rule, want string }{
		{"type: command, argv: [go, test]", ""},
		{"type: command", "incomplete rule"},
		{"type: go, package: ../outside", "incomplete rule"},
		{"type: skill, source: ../review.md", "incomplete rule"},
		{"type: unknown", "invalid rule"},
	} {
		_, err := Parse([]byte("version: 1\nrules:\n  example: {events: [ci], " + tc.rule + "}\n"))
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: got %v, want %q", tc.rule, err, tc.want)
		}
	}
}

func TestReviewerAssignments(t *testing.T) {
	for _, tc := range []struct {
		value, events string
		valid         bool
	}{
		{"implementer", "ci", true}, {"independent", "before_close", true}, {"independent", "before_close, ci", false}, {"independent", "task_finish", false}, {"human", "before_close", false}, {"''", "before_close", false},
	} {
		_, err := Parse([]byte("version: 1\nrules:\n  custom: {type: skill, source: guide.md, reviewer: " + tc.value + ", events: [" + tc.events + "]}"))
		if (err == nil) != tc.valid {
			t.Errorf("%+v: %v", tc, err)
		}
	}
	for _, runner := range []string{"command, argv: [go]", "go, package: ./rule"} {
		if _, err := Parse([]byte("version: 1\nrules:\n  custom: {type: " + runner + ", reviewer: implementer, events: [before_close]}")); err == nil {
			t.Error(runner)
		}
	}
}
