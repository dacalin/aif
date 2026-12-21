package cli

import (
	"ai-factory/internal/documents"
	"testing"
)

func TestContextDocument(t *testing.T) {
	g := documents.Guide{Path: `a&"b/architecture.md`, Description: "Short"}
	want := `<document path="a&amp;&#34;b/architecture.md" type="architecture" mode="summary">

Short

</document>`
	if got := renderGuide(g); got != want {
		t.Fatal(got)
	}
	g.Content = "# Heading\n\n<documentation><em>Text</em> <document>example</document>\n"
	want = `<document path="a&amp;&#34;b/architecture.md" type="architecture" mode="full">

# Heading

<documentation><em>Text</em> &lt;document>example&lt;/document>

</document>`
	if got := renderGuide(g); got != want {
		t.Fatal(got)
	}
}
