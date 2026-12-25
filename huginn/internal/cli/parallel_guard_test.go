package cli

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// hptg9a: the package's tests run in parallel unless one touches something the
// whole process shares. 328 of 664 did, and the 335 that did not left one of
// the two cores idle for 552 of 742 seconds. A new top-level test must call
// t.Parallel (itself or through a helper) or use one of the seams below,
// directly or through a helper; this test fails otherwise, so the serial set
// does not grow back.
//
// A seam is a process-wide variable or setting a test changes and puts back:
// t.Setenv, t.Chdir, os.Setenv, os.Unsetenv, os.Chdir, and assignments to the
// variables in seamVars. A serial test runs while no parallel one does, so
// changing a seam is safe there and nowhere else.
var seamVars = map[string]bool{
	"task.Now": true, "cond.LoadAverage": true, "cond.MemoFor": true, "memoryShares": true,
	"os.Stdout": true, "os.Stderr": true, "os.Stdin": true,
}

func TestEveryTestIsParallelOrUsesASeam(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	type fn struct {
		parallel, seam bool
		calls          map[string]bool
	}
	funcs := map[string]*fn{}
	var tests []string
	fset := token.NewFileSet()
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, e.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			x := &fn{calls: map[string]bool{}}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					switch c := n.Fun.(type) {
					case *ast.Ident:
						x.calls[c.Name] = true
					case *ast.SelectorExpr:
						x.calls[c.Sel.Name] = true
						switch c.Sel.Name {
						case "Parallel":
							x.parallel = true
						case "Setenv", "Unsetenv", "Chdir":
							x.seam = true
						}
					}
				case *ast.AssignStmt:
					for _, l := range n.Lhs {
						switch l := l.(type) {
						case *ast.Ident:
							if seamVars[l.Name] {
								x.seam = true
							}
						case *ast.SelectorExpr:
							if id, ok := l.X.(*ast.Ident); ok && seamVars[id.Name+"."+l.Sel.Name] {
								x.seam = true
							}
						}
					}
				}
				return true
			})
			funcs[fd.Name.Name] = x
			if strings.HasPrefix(fd.Name.Name, "Test") && fd.Recv == nil && fd.Name.Name != "TestMain" {
				tests = append(tests, fd.Name.Name)
			}
		}
	}
	// What a helper does, a test that calls it does.
	for changed := true; changed; {
		changed = false
		for name, x := range funcs {
			for c := range x.calls {
				y := funcs[c]
				if y == nil || c == name {
					continue
				}
				if (y.parallel && !x.parallel) || (y.seam && !x.seam) {
					x.parallel, x.seam = x.parallel || y.parallel, x.seam || y.seam
					changed = true
				}
			}
		}
	}
	for _, name := range tests {
		x := funcs[name]
		if !x.parallel && !x.seam {
			t.Errorf("%s is not parallel and touches no process-wide seam\nfix: make t.Parallel() the first line of %s (a seam is t.Setenv, t.Chdir, os.Setenv, or an assignment to one of seamVars in parallel_guard_test.go)", name, name)
		}
		if x.parallel && x.seam {
			t.Errorf("%s calls t.Parallel and also changes a process-wide seam: the Go testing package panics on t.Setenv, and the others race\nfix: drop t.Parallel() from %s", name, name)
		}
	}
}
