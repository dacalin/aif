package documents

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ai-factory/internal/workflow"
)

const legacy = "---\nID: F-example-123\nKind: feature\nName: Example\nStatus: Working\nDescription: example\nComponents: [orders]\nDependsOn: []\nExtension: keep\n---\n"

func TestLegacyHeaders(t *testing.T) {
	dir := t.TempDir()
	body := strings.Repeat("Long plan\n", 10000)
	path := "aif/features/open/F-example-123/plan.md"
	if err := Write(filepath.Join(dir, path), []byte(legacy+body)); err != nil {
		t.Fatal(err)
	}
	for _, headers := range []bool{true, false} {
		m, e := Load(dir, headers)
		if e != nil {
			t.Fatal(e)
		}
		d := m["F-example-123"]
		if d.Metadata("Extension") != "keep" || d.Body != "" && headers || !headers && d.Body != body {
			t.Fatal("header or body mismatch")
		}
		encoded, e := Encode(d)
		if e != nil || !strings.Contains(string(encoded), "Extension: keep") {
			t.Fatal(e)
		}
	}
}

func TestRecoverArchive(t *testing.T) {
	dir := t.TempDir()
	cwd, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Chdir(dir); e != nil {
		t.Fatal(e)
	}
	defer os.Chdir(cwd)
	src := filepath.FromSlash("aif/features/open/F-example-123")
	dst := filepath.FromSlash("aif/features/done/F-example-123")
	path := filepath.Join(src, "plan.md")
	if e = Write(path, []byte(legacy)); e != nil {
		t.Fatal(e)
	}
	old, e := current(path)
	if e != nil {
		t.Fatal(e)
	}
	rec, e := Parse(path, []byte(legacy))
	if e != nil {
		t.Fatal(e)
	}
	rec.Status = workflow.Done
	b, e := Encode(rec)
	if e != nil {
		t.Fatal(e)
	}
	tx := transaction{From: src, To: dst, Files: []change{{path, old, b}}}
	raw, _ := json.Marshal(tx)
	if e = Write(Journal, raw); e != nil {
		t.Fatal(e)
	}
	if e = Recover(true); e != nil {
		t.Fatal(e)
	}
	if got, _ := current(path); got != old {
		t.Fatal("preview modified source")
	}
	if e = Write(path, []byte("manual change")); e != nil {
		t.Fatal(e)
	}
	if Recover(false) == nil {
		t.Fatal("overwrote manual change")
	}
	if e = Write(path, b); e != nil {
		t.Fatal(e)
	}
	if e = Recover(false); e != nil {
		t.Fatal(e)
	}
	if e = Write(Journal, raw); e != nil {
		t.Fatal(e)
	}
	if e = Recover(false); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(dst, "plan.md")); e != nil {
		t.Fatal(e)
	}
}

func TestCompletionTime(t *testing.T) {
	d := &workflow.Record{ID: "F-example-123/T-001", Kind: workflow.Task, Status: workflow.UnitTesting, Name: "Example", Extra: map[string]any{"Unit": "passed", "Tested": "abc"}}
	now := time.Unix(123, 456)
	if d.Finish("wrong", now) == nil || !d.CompletedAt().IsZero() {
		t.Fatal("failed finish stamped task")
	}
	if err := d.Finish("abc", now); err != nil {
		t.Fatal(err)
	}
	b, err := Encode(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse("task.md", b)
	if err != nil || !got.CompletedAt().Equal(now) {
		t.Fatalf("%v %v", got, err)
	}
}
