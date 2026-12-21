package templates

import (
	"strings"
	"testing"
)

func TestDocumentationChecklist(t *testing.T) {
	for _, name := range []string{"feature/plan.md", "issue/investigation.md"} {
		body := Text(name)
		done := strings.ReplaceAll(body, "[ ]", "[x]")
		if Complete(body) || !Complete(done) {
			t.Fatal(name)
		}
		missing := strings.Replace(done, "README reviewed", "unrelated", 1)
		for _, suffix := range []string{"", "\n## Other\n- [x] README reviewed", "\n~~~\n- [x] README reviewed\n~~~"} {
			if Complete(missing + suffix) {
				t.Fatalf("accepted unrelated checklist: %s", name)
			}
		}
	}
}

func TestScaffolding(t *testing.T) {
	for _, name := range []string{"feature/plan.md", "issue/investigation.md", "issue/solution.md", "adr.md", "decision.md", "question.md", "task.md", "overview.md"} {
		if !strings.HasPrefix(Text(name), "#") {
			t.Errorf("missing Markdown heading in %s", name)
		}
	}
	for _, name := range []string{"architecture.md", "component.md"} {
		if !strings.HasPrefix(Text(name), "---\nname: ") {
			t.Fatalf("missing front matter in %s", name)
		}
	}
	if !strings.Contains(Text("instructions.md"), "<!-- aif -->") || !strings.Contains(Text("instructions.md"), "<!-- /aif -->") {
		t.Fatal("missing instruction block delimiters")
	}
}
