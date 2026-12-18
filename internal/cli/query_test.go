package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatchesQuery(t *testing.T) {
	d := &Doc{ID: "F-example-abc/T-001", Kind: "task", Status: "TODO", Components: []string{"cli"}, Ready: true}
	app := App{opt: map[string]string{"component": "cli", "kind": "task", "status": "TODO", "ready": "yes"}}
	for _, id := range []string{"", "F-example-abc", d.ID} {
		if !app.matchesQuery(d, id) {
			t.Errorf("missing matching task for %q", id)
		}
	}
	if app.matchesQuery(d, "F-unrelated-abc") {
		t.Error("wrong parent matched")
	}
	for key, value := range map[string]string{"component": "rules", "kind": "feature", "status": "Done"} {
		old := app.opt[key]
		app.opt[key] = value
		if app.matchesQuery(d, "") {
			t.Errorf("ignored %s filter", key)
		}
		app.opt[key] = old
	}
	d.Ready = false
	if app.matchesQuery(d, "") {
		t.Error("matched unavailable task")
	}
}

func TestRefreshStatus(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(cwd)
	dir := "aif/features/open/F-demo-abc"
	if err = os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	write("aif/config.yaml", []byte("version: 1\ngit: {base: dev}\n"))
	plan := filepath.Join(dir, "plan.md")
	write(plan, []byte("---\nID: F-demo-abc\nKind: feature\nName: Demo\nStatus: TODO\n---\n"))
	app := App{opt: map[string]string{"current": "yes"}}
	before, err := app.refreshStatus("")
	if err != nil || len(before.Filtered) != 1 || before.Base != "dev" {
		t.Fatalf("%v %v", before, err)
	}
	task := filepath.Join(dir, "task-001.md")
	write(task, []byte("broken"))
	if _, err = app.refreshStatus(""); err == nil {
		t.Fatal("accepted invalid record")
	}
	write(task, []byte("---\nID: F-demo-abc/T-001\nKind: task\nName: Task\nStatus: Working\n---\n"))
	write("aif/config.yaml", []byte("version: 1\ngit: {base: main}\n"))
	after, err := app.refreshStatus("F-demo-abc/T-001")
	if err != nil || len(after.Items) != 2 || len(after.Filtered) != 1 || after.Base != "main" || len(before.Items) != 1 {
		t.Fatalf("%v %v", after, err)
	}
	if err = os.Remove(task); err != nil {
		t.Fatal(err)
	}
	empty, err := app.refreshStatus("F-demo-abc/T-001")
	if err != nil || len(empty.Filtered) != 0 {
		t.Fatalf("%v %v", empty, err)
	}
}
