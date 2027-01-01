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
// t.Setenv, t.Chdir, os.Setenv, os.Unsetenv, os.Chdir, a call of task.SetWorld, an assignment to a
// variable of an imported package (task.Now, gitbranch.BeforeRebase, whatever
// the name), and an assignment to a package-level variable of cli itself that
// no local variable shadows. The guard finds them itself; nobody keeps a list.
// A call of task.SetWorld is a seam too: what waits are read against is one
// variable for the process until v7yz67 is fixed, so a test that reads a
// branch or a run sets it and puts it back (t.Cleanup(func() { task.SetWorld(nil) })).
// A serial test runs while no parallel one does, so changing a seam is safe
// there and nowhere else. A helper that writes shared state under its own lock
// (landTreeFor, boardWithTasks) has "not a seam" in its doc comment.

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
	// The package-level variables of cli, from every file.
	pkgVars := map[string]bool{}
	files := map[string]*ast.File{}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, e.Name(), nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = f
		for _, d := range f.Decls {
			if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.VAR {
				for _, sp := range gd.Specs {
					for _, n := range sp.(*ast.ValueSpec).Names {
						pkgVars[n.Name] = true
					}
				}
			}
		}
	}
	for name, f := range files {
		if !strings.HasSuffix(name, "_test.go") {
			continue
		}
		imports := map[string]bool{}
		for _, im := range f.Imports {
			p := strings.Trim(im.Path.Value, `"`)
			n := p[strings.LastIndex(p, "/")+1:]
			if im.Name != nil {
				n = im.Name.Name
			}
			imports[n] = true
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			x := &fn{calls: map[string]bool{}}
			// A helper that writes shared state under its own lock says so in
			// its doc comment ("not a seam"): its writes are not scanned.
			notSeam := fd.Doc != nil && strings.Contains(fd.Doc.Text(), "not a seam")
			// Names this function declares itself: they shadow the package's.
			local := map[string]bool{}
			declare := func(fl *ast.FieldList) {
				if fl != nil {
					for _, f := range fl.List {
						for _, n := range f.Names {
							local[n.Name] = true
						}
					}
				}
			}
			declare(fd.Type.Params)
			declare(fd.Type.Results)
			declare(fd.Recv)
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FuncLit:
					declare(n.Type.Params)
					declare(n.Type.Results)
				case *ast.ValueSpec:
					for _, id := range n.Names {
						local[id.Name] = true
					}
				case *ast.RangeStmt:
					for _, e := range []ast.Expr{n.Key, n.Value} {
						if id, ok := e.(*ast.Ident); ok {
							local[id.Name] = true
						}
					}
				case *ast.AssignStmt:
					if n.Tok == token.DEFINE {
						for _, l := range n.Lhs {
							if id, ok := l.(*ast.Ident); ok {
								local[id.Name] = true
							}
						}
					}
				}
				return true
			})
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
						case "Setenv", "Unsetenv", "Chdir", "SetWorld":
							x.seam = true
						}
					}
				case *ast.AssignStmt:
					if n.Tok == token.DEFINE || notSeam {
						break
					}
					for _, l := range n.Lhs {
						// The variable an assignment writes: the root of a.b.c[i].
						root := l
					walk:
						for {
							switch r := root.(type) {
							case *ast.SelectorExpr:
								if id, ok := r.X.(*ast.Ident); ok && imports[id.Name] && !local[id.Name] {
									x.seam = true // pkg.Name = ..., whatever the name
								}
								root = r.X
							case *ast.IndexExpr:
								root = r.X
							case *ast.StarExpr:
								root = r.X
							case *ast.ParenExpr:
								root = r.X
							default:
								break walk
							}
						}
						if id, ok := root.(*ast.Ident); ok && pkgVars[id.Name] && !local[id.Name] {
							x.seam = true // a package-level variable of cli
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
			t.Errorf("%s is not parallel and touches no process-wide seam\nfix: make t.Parallel() the first line of %s (a seam is t.Setenv, t.Chdir, os.Setenv, or an assignment to an imported package's variable or to a package-level variable of cli)", name, name)
		}
		if x.parallel && x.seam {
			t.Errorf("%s calls t.Parallel and also changes a process-wide seam: the Go testing package panics on t.Setenv, and the others race\nfix: drop t.Parallel() from %s", name, name)
		}
	}
}
