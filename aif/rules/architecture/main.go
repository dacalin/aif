// The framework enforces its own package boundaries with a standard library check.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type finding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

func allowed(pkg, dep string) bool {
	if strings.HasPrefix(dep, "ai-factory/") {
		return allowedProjectImport(pkg, dep)
	}
	if pkg == "internal/decisions" || pkg == "internal/workflow" {
		for _, prefix := range []string{"os", "net", "syscall", "database"} {
			if dep == prefix || strings.HasPrefix(dep, prefix+"/") {
				return false
			}
		}
	}
	return true
}

func inspect(path string, source []byte) ([]finding, error) {
	set := token.NewFileSet()
	file, e := parser.ParseFile(set, path, source, parser.ParseComments)
	if e != nil {
		return nil, e
	}
	var findings []finding
	report := func(n ast.Node, msg string) {
		findings = append(findings, finding{path, set.Position(n.Pos()).Line, msg})
	}
	pkg := filepath.ToSlash(filepath.Dir(path))
	for _, imp := range file.Imports {
		dep, e := strconv.Unquote(imp.Path.Value)
		if e != nil {
			return nil, e
		}
		if !allowed(pkg, dep) {
			report(imp, "Move "+dep+" behind the "+pkg+" boundary")
		}
	}
	inspectDeclarations(file, path, pkg, report)
	ast.Inspect(file, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			s, _ := strconv.Unquote(lit.Value)
			if strings.Contains(s, "\n## ") || strings.HasPrefix(s, "# ") && strings.Contains(s, "\n") {
				report(lit, "Move Markdown scaffolding to templates/")
			}
		}
		return true
	})
	return findings, nil
}

func scan() ([]finding, error) {
	findings := []finding{}
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			b, e := os.ReadFile(path)
			if e != nil {
				return e
			}
			issues, e := inspect(filepath.ToSlash(path), b)
			findings = append(findings, issues...)
			return e
		})
		if err != nil {
			return nil, err
		}
	}
	return findings, nil
}

func main() {
	findings, e := scan()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(2)
	}
	if e = json.NewEncoder(os.Stdout).Encode(findings); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(2)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}

func allowedProjectImport(pkg, dep string) bool {
	switch pkg {
	case "internal/workflow":
		return dep == "ai-factory/internal/decisions"
	case "internal/decisions", "internal/config", "internal/git":
		return false
	case "internal/rules":
		return dep == "ai-factory/internal/config"
	case "internal/documents":
		return dep == "ai-factory/internal/workflow"
	case "cmd/aif":
		return dep == "ai-factory/internal/cli"
	default:
		return dep != "ai-factory/internal/cli" && dep != "ai-factory/cmd/aif"
	}
}

func isBuildVersion(path string, d *ast.GenDecl) bool {
	if path == "cmd/aif/main.go" && len(d.Specs) == 1 {
		spec := d.Specs[0].(*ast.ValueSpec)
		if len(spec.Names) == 1 && spec.Names[0].Name == "buildVersion" {
			return true
		}
	}
	return false
}

func inspectDeclarations(file *ast.File, path, pkg string, report func(ast.Node, string)) {
	runners := 0
	for _, decl := range file.Decls {
		if d, ok := decl.(*ast.GenDecl); ok && d.Tok == token.VAR {
			if isBuildVersion(path, d) {
				continue
			}

			report(d, "Pass mutable state through an instance instead of a package variable")
		}
		if d, ok := decl.(*ast.FuncDecl); ok && isRunner(pkg, d) {
			runners++
			if runners > 1 || !strings.HasSuffix(path, "_runner.go") {
				report(d, "Define each rule runner in its own *_runner.go file")
			}
		}
	}
}

func isRunner(pkg string, d *ast.FuncDecl) bool {
	if pkg != "internal/rules" || d.Recv == nil || d.Name.Name != "Run" {
		return false
	}
	id, ok := d.Recv.List[0].Type.(*ast.Ident)
	return !ok || id.Name != "Engine"
}
