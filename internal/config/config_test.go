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
