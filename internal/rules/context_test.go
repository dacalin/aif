package rules

import (
	"testing"

	"ai-factory/internal/config"
)

func TestForContext(t *testing.T) {
	c := config.Config{Global: []string{"lint"}, Components: map[string]config.Component{"a": {Rules: []string{"lint", "review"}}, "b": {Rules: []string{"other"}}}, Rules: map[string]config.Rule{"lint": {Type: config.Command}, "review": {Type: config.Skill}, "other": {Type: config.Go}}}
	got, err := ForContext(c, []string{"a"}, "")
	if err != nil || len(got) != 2 || got[0].Name != "lint" || got[1].Name != "review" {
		t.Fatal(got, err)
	}
	if _, err = ForContext(c, []string{"missing"}, ""); err == nil {
		t.Fatal("unknown component")
	}
	if _, err = ForContext(c, nil, "missing"); err == nil {
		t.Fatal("unknown rule")
	}
}
