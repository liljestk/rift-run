// Enforce Go structure with syntax trees, including untracked source.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStructure(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		if len(lines) > 300 {
			t.Errorf("%s exceeds 300 lines", path)
		}
		for i, line := range lines {
			if len(line) > 160 {
				t.Errorf("%s:%d exceeds 160 bytes", path, i+1)
			}
		}
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, raw, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok {
				inspectFunction(t, files, fn)
			}
		}
	}
}

func inspectFunction(t *testing.T, files *token.FileSet, fn *ast.FuncDecl) {
	start := files.Position(fn.Pos())
	length := files.Position(fn.End()).Line - start.Line + 1
	complexity, depth, peak := 1, 0, 0
	var stack []bool
	ast.Inspect(fn, func(n ast.Node) bool {
		if n == nil {
			if stack[len(stack)-1] {
				depth--
			}
			stack = stack[:len(stack)-1]
			return true
		}
		branch := false
		switch v := n.(type) {
		case *ast.IfStmt, *ast.RangeStmt, *ast.ForStmt, *ast.CaseClause, *ast.CommClause:
			branch = true
			depth++
			peak = max(peak, depth)
			complexity++
		case *ast.BinaryExpr:
			if v.Op == token.LAND || v.Op == token.LOR {
				complexity++
			}
		}
		stack = append(stack, branch)
		return true
	})
	if length > 60 || peak > 4 || complexity > 15 {
		t.Errorf("%v %s lines=%d nesting=%d complexity=%d", start, fn.Name, length, peak, complexity)
	}
}
