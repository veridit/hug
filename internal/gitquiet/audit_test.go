package gitquiet_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// hnax43: a test package that starts git must turn off git's detached auto
// maintenance in its TestMain (gitquiet.Setenv before the m.Run), or a
// repository in a t.TempDir can still be written by `git maintenance run
// --auto --detach` when the test ends ("unlinkat .../.git: directory not
// empty"). The checks read the Go syntax, not the text.

func parse(t *testing.T, src string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "x_test.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse: %v\n%s", err, src)
	}
	return f
}

func isString(e ast.Expr, want string) bool {
	l, ok := e.(*ast.BasicLit)
	if !ok || l.Kind != token.STRING {
		return false
	}
	s, err := strconv.Unquote(l.Value)
	return err == nil && s == want
}

// startsGit: the file calls something with "git" as its program: any call
// whose first argument is "git" (exec.Command, a run("git", ...) helper),
// or exec.CommandContext(ctx, "git", ...).
func startsGit(f *ast.File) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		if isString(c.Args[0], "git") {
			found = true
		}
		if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "CommandContext" && len(c.Args) > 1 && isString(c.Args[1], "git") {
			found = true
		}
		return !found
	})
	return found
}

func isCall(e ast.Node, pkg, name string) bool {
	c, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}

// quietMain: the file's TestMain calls gitquiet.Setenv() before the call
// that runs the tests (m.Run(), homeguard.Run(m), ...: a call passed or
// receiving the *testing.M parameter), and calls one.
func quietMain(f *ast.File) bool {
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name != "TestMain" || fn.Body == nil || len(fn.Type.Params.List) != 1 || len(fn.Type.Params.List[0].Names) != 1 {
			continue
		}
		m := fn.Type.Params.List[0].Names[0].Name
		var setenv, run token.Pos
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				return false // a closure is not run before m.Run
			}
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if isCall(c, "gitquiet", "Setenv") && setenv == 0 {
				setenv = c.Pos()
			}
			runs := false
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == m && sel.Sel.Name == "Run" {
					runs = true
				}
			}
			for _, a := range c.Args {
				if id, ok := a.(*ast.Ident); ok && id.Name == m {
					runs = true
				}
			}
			if runs && run == 0 {
				run = c.Pos()
			}
			return true
		})
		// Setenv must be a statement of the body, not inside a branch that
		// may not run.
		top := false
		for _, st := range fn.Body.List {
			if es, ok := st.(*ast.ExprStmt); ok && isCall(es.X, "gitquiet", "Setenv") {
				top = true
			}
		}
		return top && setenv != 0 && run != 0 && setenv < run
	}
	return false
}

// setsGitConfigCount: the file names GIT_CONFIG_COUNT in a string: a test
// that sets it resets the entries Setenv made.
func setsGitConfigCount(f *ast.File) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING && strings.Contains(l.Value, "GIT_CONFIG_COUNT") {
			found = true
		}
		return !found
	})
	return found
}

func TestAuditCheckers(t *testing.T) {
	for name, c := range map[string]struct {
		src  string
		want bool
	}{
		"exec.Command":        {`package p; func f() { exec.Command("git", "init") }`, true},
		"CommandContext":      {`package p; func f() { exec.CommandContext(ctx, "git", "init") }`, true},
		"run helper":          {`package p; func f() { run("git", "init") }`, true},
		"other program":       {`package p; func f() { exec.Command("tmux", "git") }`, false},
		"git only in a slice": {`package p; var x = []string{"git"}`, false},
		"git in a comment":    {`package p; // exec.Command("git", "init")`, false},
	} {
		if got := startsGit(parse(t, c.src)); got != c.want {
			t.Errorf("startsGit %s = %v, want %v", name, got, c.want)
		}
	}
	for name, c := range map[string]struct {
		src  string
		want bool
	}{
		"m.Run":                     {`package p; func TestMain(m *testing.M) { gitquiet.Setenv(); os.Exit(m.Run()) }`, true},
		"homeguard.Run(m)":          {`package p; func TestMain(m *testing.M) { gitquiet.Setenv(); os.Exit(homeguard.Run(m)) }`, true},
		"other parameter name":      {`package p; func TestMain(tm *testing.M) { x(); gitquiet.Setenv(); code := tm.Run(); os.Exit(code) }`, true},
		"in another function":       {`package p; func quiet() { gitquiet.Setenv() }; func TestMain(m *testing.M) { os.Exit(m.Run()) }`, false},
		"after m.Run":               {`package p; func TestMain(m *testing.M) { code := m.Run(); gitquiet.Setenv(); os.Exit(code) }`, false},
		"in a branch":               {`package p; func TestMain(m *testing.M) { if x { gitquiet.Setenv() }; os.Exit(m.Run()) }`, false},
		"in a closure":              {`package p; func TestMain(m *testing.M) { f := func() { gitquiet.Setenv() }; _ = f; os.Exit(m.Run()) }`, false},
		"commented out":             {`package p; func TestMain(m *testing.M) { // gitquiet.Setenv()` + "\n" + `os.Exit(m.Run()) }`, false},
		"referenced, not called":    {`package p; func TestMain(m *testing.M) { _ = gitquiet.Setenv; os.Exit(m.Run()) }`, false},
		"no TestMain":               {`package p; func TestMainRuns(t *testing.T) { gitquiet.Setenv() }`, false},
		"Setenv of another package": {`package p; func TestMain(m *testing.M) { other.Setenv(); os.Exit(m.Run()) }`, false},
		"TestMain never runs tests": {`package p; func TestMain(m *testing.M) { gitquiet.Setenv() }`, false},
	} {
		if got := quietMain(parse(t, c.src)); got != c.want {
			t.Errorf("quietMain %s = %v, want %v", name, got, c.want)
		}
	}
	if !setsGitConfigCount(parse(t, `package p; func f() { t.Setenv("GIT_CONFIG_COUNT", "1") }`)) || setsGitConfigCount(parse(t, `package p; func f() { t.Setenv("GIT_CONFIG_GLOBAL", "1") }`)) {
		t.Error("setsGitConfigCount: wrong")
	}
}

func TestEveryTestPackageThatRunsGitCallsGitquietSetenv(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	type pkg struct{ git, quiet bool }
	pkgs := map[string]*pkg{}
	var overrides []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == ".hug" || d.Name() == "testdata" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, b, parser.SkipObjectResolution)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			return nil
		}
		dir := filepath.Dir(p)
		if dir == filepath.Join(root, "internal", "gitquiet") {
			return nil
		}
		if pkgs[dir] == nil {
			pkgs[dir] = &pkg{}
		}
		pkgs[dir].git = pkgs[dir].git || startsGit(f)
		pkgs[dir].quiet = pkgs[dir].quiet || quietMain(f)
		if setsGitConfigCount(f) {
			rel, _ := filepath.Rel(root, p)
			overrides = append(overrides, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var missing []string
	for dir, p := range pkgs {
		if p.git && !p.quiet {
			rel, _ := filepath.Rel(root, dir)
			missing = append(missing, rel)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d test packages run git without gitquiet.Setenv() before m.Run in a TestMain:\n%s\nfix: call `gitquiet.Setenv()` as a statement of each package's TestMain before m.Run (internal/gitquiet)", len(missing), strings.Join(missing, "\n"))
	}
	sort.Strings(overrides)
	if len(overrides) > 0 {
		t.Errorf("test files that name GIT_CONFIG_COUNT (a test that sets it drops the entries Setenv made):\n%s\nfix: delete the override; gitquiet.Setenv in TestMain already sets it", strings.Join(overrides, "\n"))
	}
}
