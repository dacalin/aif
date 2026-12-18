package cli

import "testing"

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
