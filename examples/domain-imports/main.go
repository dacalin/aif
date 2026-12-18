// Example rule: Go packages under a domain directory must not import
// infrastructure. Adapt the two directory names to the project's vocabulary.
package main

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type finding struct {
	File    string
	Line    int
	Message string
}

func inspect(root string) ([]finding, error) {
	findings := []finding{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".tools", "vendor", "node_modules", "aif":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || !strings.Contains("/"+filepath.ToSlash(path), "/domain/") {
			return nil
		}
		set := token.NewFileSet()
		file, err := parser.ParseFile(set, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			pkg, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if strings.Contains("/"+pkg+"/", "/infrastructure/") {
				findings = append(findings, finding{path, set.Position(imp.Pos()).Line, "Move the dependency on " + pkg + " behind a domain interface."})
			}
		}
		return nil
	})
	return findings, err
}
func main() {
	findings, err := inspect(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err = json.NewEncoder(os.Stdout).Encode(findings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}
