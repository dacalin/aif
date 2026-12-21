package migrations

import (
	"strings"
	"testing"
)

func TestMigrationChain(t *testing.T) {
	for _, v := range []string{"", "0.0.1", "v0.0.1"} {
		guides, err := Pending(v)
		if err != nil || len(guides) == 0 || guides[0].From != "0.0.1" || guides[len(guides)-1].To != Current || !strings.Contains(guides[0].Content, "RULE.md") {
			t.Fatalf("%v %v", guides, err)
		}
	}
	if guides, err := Pending(Current); err != nil || len(guides) != 0 {
		t.Fatal(guides, err)
	}
	if _, err := Pending("99.0.0"); err == nil {
		t.Fatal("unsupported version")
	}
}
