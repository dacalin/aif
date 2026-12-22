package workflow

import (
	"sort"
	"strings"

	"ai-factory/internal/decisions"
)

type Record struct {
	SupersededBy string         `yaml:"SupersededBy,omitempty" json:",omitempty"`
	Supersedes   []string       `yaml:"Supersedes,flow,omitempty" json:",omitempty"`
	ID           string         `yaml:"ID"`
	Kind         Kind           `yaml:"Kind"`
	Name         string         `yaml:"Name"`
	Status       Status         `yaml:"Status"`
	Description  string         `yaml:"Description"`
	Components   []string       `yaml:"Components,flow"`
	DependsOn    []string       `yaml:"DependsOn,flow"`
	Extra        map[string]any `yaml:",inline" json:"Metadata,omitempty"`
	Path         string         `yaml:"-"`
	Ready        bool           `yaml:"-"`
	BlockedBy    []string       `yaml:"-"`
	Worktree     string         `yaml:"-" json:",omitempty"`
	Branch       string         `yaml:"-" json:",omitempty"`
	Body         string         `yaml:"-" json:"-"`
}

type Records map[string]*Record

func (m Records) Sorted() []*Record {
	a := []*Record{}
	for _, d := range m {
		a = append(a, d)
	}
	sort.Slice(a, func(i, j int) bool { return a[i].ID < a[j].ID })
	return a
}

func Parent(id string) string { p, _, _ := strings.Cut(id, "/"); return p }
func (m Records) Children(id string, kind Kind) []*Record {
	var a []*Record
	for _, d := range m {
		if d.Kind == kind && strings.HasPrefix(d.ID, id+"/") {
			a = append(a, d)
		}
	}
	sort.Slice(a, func(i, j int) bool { return a[i].ID < a[j].ID })
	return a
}

func (d *Record) Metadata(key string) string { v, _ := d.Extra[key].(string); return v }
func (d *Record) Work() string               { return d.Metadata("Work") }
func (d *Record) ApprovalDigest() string {
	return decisions.Digest(d.ID, d.Name, d.Description, d.Components, d.Body)
}

func (d *Record) Approved() bool {
	if d.Status == Rejected || d.Status == Superseded {
		return true
	}
	return d.Status == Accepted && d.validApproval()
}
func (d *Record) validApproval() bool {
	a := decisions.Approval{Reviewer: d.Metadata("Reviewer"), Reference: d.Metadata("Reference"), Digest: d.Metadata("Digest")}
	return a.Valid(d.ApprovalDigest())
}

func (d *Record) Approve(a decisions.Approval) {
	d.Extra["Reviewer"] = a.Reviewer
	d.Extra["Reference"] = a.Reference
	d.Extra["ApprovedAt"] = a.ApprovedAt
	d.Extra["Digest"] = a.Digest
	d.Status = Accepted
}
