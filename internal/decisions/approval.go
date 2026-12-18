// Package decisions verifies recorded human approvals without performing I/O.
package decisions

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
)

type Approval struct{ Reviewer, Reference, ApprovedAt, Digest string }

func Digest(id, name, description string, components []string, body string) string {
	// Retain the original fingerprint for existing ADRs.
	return fmt.Sprintf("%x", sha256.Sum256([]byte(id+name+description+strings.Join(components, ",")+body)))
}

func (a Approval) Valid(digest string) bool {
	return strings.TrimSpace(a.Reviewer) != "" && strings.TrimSpace(a.Reference) != "" && a.Digest == digest
}

func New(by, ref, digest string, now time.Time) (Approval, error) {
	a := Approval{by, ref, now.UTC().Format(time.RFC3339), digest}
	if !a.Valid(digest) {
		return Approval{}, fmt.Errorf("approve ADR --by REVIEWER --ref APPROVAL")
	}
	return a, nil
}
