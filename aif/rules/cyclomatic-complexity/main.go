package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type finding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

func decision(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
		return true
	case *ast.CaseClause:
		return n.List != nil
	case *ast.CommClause:
		return n.Comm != nil
	case *ast.BinaryExpr:
		return n.Op == token.LAND || n.Op == token.LOR
	}
	return false
}

func complexity(body *ast.BlockStmt) int {
	score := 1
	ast.Inspect(body, func(node ast.Node) bool {
		if _, nested := node.(*ast.FuncLit); nested {
			return false // The file walk scores each closure separately.
		}
		if decision(node) {
			score++
		}
		return true
	})
	return score
}

func inspect(path string, source []byte, limit int) ([]finding, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, path, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	if ast.IsGenerated(file) {
		return nil, nil
	}
	var findings []finding
	ast.Inspect(file, func(node ast.Node) bool {
		var body *ast.BlockStmt
		var name string
		switch n := node.(type) {
		case *ast.FuncDecl:
			name, body = n.Name.Name, n.Body
		case *ast.FuncLit:
			name, body = "function literal", n.Body
		default:
			return true
		}
		if body == nil {
			return false
		}
		if score := complexity(body); score > limit {
			pos := set.PositionFor(node.Pos(), false)
			msg := fmt.Sprintf("%s has cyclomatic complexity %d (maximum %d). Extract smaller functions or simplify control flow.", name, score, limit)
			findings = append(findings, finding{path, pos.Line, msg})
		}
		return true
	})
	return findings, nil
}

func scan(root string, limit int) ([]finding, error) {
	var findings []finding
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case "testdata", "fixtures", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		issues, err := inspect(filepath.ToSlash(path), source, limit)
		findings = append(findings, issues...)
		return err
	})
	return findings, err
}

func parseLimit(args []string) (int, error) {
	flags := flag.NewFlagSet("cyclomatic-complexity", flag.ContinueOnError)
	limit := flags.Int("max", 10, "maximum allowed cyclomatic complexity per function")
	if err := flags.Parse(args); err != nil {
		return 0, err
	}
	if flags.NArg() != 0 || *limit < 1 {
		return 0, fmt.Errorf("expected --max with a positive integer")
	}
	return *limit, nil
}

func run(args []string) (bool, error) {
	limit, err := parseLimit(args)
	if err != nil {
		return false, err
	}
	var findings []finding
	for _, root := range []string{"cmd", "internal", "skills", "templates", "examples", "aif/rules"} {
		issues, err := scan(root, limit)
		if err != nil {
			return false, err
		}
		findings = append(findings, issues...)
	}
	if len(findings) == 0 {
		return true, nil
	}
	return false, json.NewEncoder(os.Stdout).Encode(findings)
}

func main() {
	passed, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if !passed {
		os.Exit(1)
	}
}
