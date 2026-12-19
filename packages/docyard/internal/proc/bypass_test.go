package proc_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Every external program runs through this package, so that it has a
// deadline and ends with docyard. This lists the code outside this package
// and internal/tools that starts a program another way.
func TestProgramsRunThroughProc(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	parsed := 0
	var found []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			switch rel {
			case "internal/proc", "internal/tools":
				return filepath.SkipDir
			}
			if d.Name() == "testdata" || d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".") && rel != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		parsed++
		for _, call := range bypasses(file) {
			found = append(found, fmt.Sprintf("%s:%d: %s", rel, fset.Position(call.pos).Line, call.what))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if parsed < 50 {
		t.Fatalf("parsed %d Go files below %s; the walk did not reach the command's sources", parsed, root)
	}
	if len(found) > 0 {
		t.Errorf("run these programs with proc.Command or proc.Untimed:\n%s", strings.Join(found, "\n"))
	}
}

type bypass struct {
	pos  token.Pos
	what string
}

// bypasses lists the places in file that start a program without proc:
// exec.Command, exec.CommandContext, an exec.Cmd built by hand,
// os.StartProcess, and syscall.Exec and ForkExec.
func bypasses(file *ast.File) []bypass {
	names := map[string]string{} // local name -> import path
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		name := path[strings.LastIndex(path, "/")+1:]
		if spec.Name != nil {
			name = spec.Name.Name
		}
		names[name] = path
	}
	banned := map[string]map[string]bool{
		"os/exec": {"Command": true, "CommandContext": true, "Cmd": true},
		"os":      {"StartProcess": true},
		"syscall": {"Exec": true, "ForkExec": true, "StartProcess": true},
	}
	var found []bypass
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		if path, ok := names[pkg.Name]; ok && banned[path][sel.Sel.Name] {
			found = append(found, bypass{sel.Pos(), path + "." + sel.Sel.Name})
		}
		return true
	})
	return found
}
