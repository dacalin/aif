package rules

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
)

type Review struct{ Verdict, Snapshot, Rubric, Evidence string }

func (r Review) Stamp() string { return strings.Join([]string{r.Verdict, r.Snapshot, r.Rubric}, ":") }
func ReviewFor(meta map[string]any, name string) Review {
	stamp, _ := meta["Review-"+name].(string)
	parts := strings.Split(stamp, ":")
	if len(parts) != 3 {
		return Review{}
	}
	evidence, _ := meta["Evidence-"+name].(string)
	return Review{parts[0], parts[1], parts[2], evidence}
}

func Rubric(path string) (string, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

type SkillRunner struct {
	Metadata    map[string]any
	Fingerprint func() (string, error)
}

func (s SkillRunner) Run(ctx context.Context, c Check, _ []byte) (Status, []Finding, error) {
	pending := "pending review " + c.Source
	if s.Metadata == nil {
		return Pending, []Finding{{Message: pending + " (provide --task ID to check evidence)"}}, nil
	}
	r := ReviewFor(s.Metadata, c.Name)
	rubric, e := Rubric(c.Source)
	if e != nil {
		return Fail, nil, e
	}
	stamp, e := s.Fingerprint()
	if e != nil {
		return Fail, nil, e
	}
	if r.Snapshot == stamp && r.Rubric == rubric && strings.TrimSpace(r.Evidence) != "" {
		if r.Verdict == "pass" {
			return Pass, nil, nil
		}
		if r.Verdict == "fail" {
			return Fail, []Finding{{Message: r.Evidence}}, nil
		}
	}
	return Pending, []Finding{{Message: pending + " (missing or stale evidence)"}}, nil
}
