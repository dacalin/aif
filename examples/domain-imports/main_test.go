package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspect(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "domain")
	if e := os.Mkdir(dir, 0755); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		source  string
		want    int
		invalid bool
	}{
		{"package domain\nimport _ \"app/infrastructure/db\"", 1, false},
		{"package domain\n// import app/infrastructure\nimport \"app/core\"", 0, false},
		{"package domain\nimport (", 0, true},
	} {
		if e := os.WriteFile(filepath.Join(dir, "order.go"), []byte(tc.source), 0644); e != nil {
			t.Fatal(e)
		}
		got, e := inspect(dir)
		if (e != nil) != tc.invalid || len(got) != tc.want {
			t.Fatalf("%v %v", got, e)
		}
	}
}
