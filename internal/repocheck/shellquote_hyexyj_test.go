package repocheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// hyexyj: text goes into a shell line through internal/shellquote only. A
// second quoting function drifts: the Windows runs 51865986276 and
// 51868499779 showed double quotes expanding $ and the backtick in Git Bash
// and in PowerShell, and four such functions printed them.
// A shell quote is a strings.ReplaceAll whose pattern is a single or a double
// quote: the POSIX escape ('\” or '"'"') or the doubled double quote.
var quotingReplace = regexp.MustCompile("ReplaceAll\\([^,]+,\\s*(\"'\"|`'`|\"\\\\\"\")\\s*,\\s*([^)]*)\\)")

// sqlDoubling is the one other thing that doubles a single quote: SQL text.
var sqlDoubling = map[string]bool{
	"muninn/internal/app/binding.go":  true,
	"muninn/internal/store/layout.go": true,
}

// shellQuotings lists the lines of src that build a shell quote.
func shellQuotings(src string) []int {
	var out []int
	for i, l := range strings.Split(src, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "//") {
			continue
		}
		if quotingReplace.MatchString(l) {
			out = append(out, i+1)
		}
	}
	return out
}

func TestNoShellQuotingOutsideTheSharedPackage(t *testing.T) {
	root := repoRoot(t)
	ls := exec.Command("git", "ls-files", "-z", "--", "*.go")
	ls.Dir = root
	out, err := ls.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	for _, rel := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if rel == "" || strings.HasSuffix(rel, "_test.go") || strings.HasPrefix(rel, "internal/shellquote/") || sqlDoubling[rel] {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue // deleted in the worktree
		}
		for _, n := range shellQuotings(string(b)) {
			t.Errorf("%s:%d quotes text for a shell on its own\nfix: call shellquote.Quote(shellquote.Current(), text) or shellquote.Word (internal/shellquote); SQL text goes in sqlDoubling of internal/repocheck/shellquote_hyexyj_test.go", rel, n)
		}
	}
}

func TestShellQuotingsFindsTheEscapesOnly(t *testing.T) {
	for src, want := range map[string]int{
		"return \"'\" + strings.ReplaceAll(s, \"'\", `'\\''`) + \"'\"":         1,
		"return \"'\" + strings.ReplaceAll(s, \"'\", \"'\\\"'\\\"'\") + \"'\"": 1,
		"strings.ReplaceAll(s, \"\\\"\", \"\\\"\\\"\")":                        1,
		"strings.ReplaceAll(s, `'`, `\\'`)":                                    1,
		"strings.ReplaceAll(s, \"'\", \"''\")":                                 1,
		"// strings.ReplaceAll(s, \"'\", `'\\''`)":                             0,
		"strings.ReplaceAll(s, \"a\", \"b\")":                                  0,
		"strings.ReplaceAll(s, \"\\n\", \" \")":                                0,
	} {
		if got := len(shellQuotings(src)); got != want {
			t.Errorf("%q: %d findings, want %d", src, got, want)
		}
	}
}

// Go's own quoting (strconv.Quote, %q) makes double quotes, which a shell
// expands, so it must not build a command a person pastes. A command is a
// string expression (a + chain or a fmt call) whose literals name one of
// hug's commands, git -C, rm, cp or printf; Go's quoting inside it is a
// finding. (crab's siblings search for hyexyj: land.go, moves.go, layout.go.)
var commandWord = regexp.MustCompile(`(^|[^A-Za-z])(hug (task|mem|msg|team|upgrade|setup|land|mcp|sync|apps)\b|git (-C|add|commit|show|rev-parse|worktree|branch|checkout|fetch|push|log)\b|rm |cp |printf )`)

// goQuotedCommands lists the lines of src where a command is built with
// Go's quoting.
func goQuotedCommands(t *testing.T, name, src string) []int {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, 0)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	lines := map[int]bool{}
	// check reads n in source order: Go's quoting after the words of a
	// command is a finding (prose before the command, "bad %q: run hug task
	// lint", is not).
	check := func(n ast.Node) {
		seenCmd, found := false, false
		ast.Inspect(n, func(m ast.Node) bool {
			switch x := m.(type) {
			case *ast.BasicLit:
				if x.Kind != token.STRING {
					return true
				}
				v, e := strconv.Unquote(x.Value)
				if e != nil {
					return true
				}
				// A %q is in a command when a command word sits before it with
				// no ": " or newline between ("hug apps: unknown argument %q"
				// is prose; "fix: hug task note %s %q" is a command).
				cmds := commandWord.FindAllStringIndex(v, -1)
				live := false
				for _, c := range cmds {
					m := c[0]
					for q := strings.Index(v, "%q"); q >= 0; {
						if seenCmd || (q > m && !strings.ContainsAny(v[m:q], "\n") && !strings.Contains(v[m:q], ": ")) {
							found = true
						}
						next := strings.Index(v[q+2:], "%q")
						if next < 0 {
							break
						}
						q += 2 + next
					}
					live = true
				}
				if len(cmds) == 0 && seenCmd && strings.Contains(v, "%q") {
					found = true
				}
				if live {
					seenCmd = true
				}
			case *ast.Ident:
				// A variable called fix holds the front of a command
				// (fix := "hug task ask ..."; fix+" "+strconv.Quote(x)).
				if strings.HasSuffix(strings.ToLower(x.Name), "fix") {
					seenCmd = true
				}
			case *ast.CallExpr:
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "strconv" && sel.Sel.Name == "Quote" && seenCmd {
						found = true
					}
				}
			}
			return true
		})
		if found {
			lines[fset.Position(n.Pos()).Line] = true
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BinaryExpr:
			if x.Op == token.ADD {
				check(x)
				return false // the whole chain was read
			}
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				// Errorf makes an error text: prose, unless it carries a fix: line.
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "fmt" && strings.HasSuffix(sel.Sel.Name, "f") && (sel.Sel.Name != "Errorf" || strings.Contains(srcOf(src, x), "fix:")) {
					check(x)
				}
			}
		}
		return true
	})
	var out []int
	for l := range lines {
		out = append(out, l)
	}
	sort.Ints(out)
	return out
}

func TestNoCommandIsQuotedWithGoQuoting(t *testing.T) {
	root := repoRoot(t)
	ls := exec.Command("git", "ls-files", "-z", "--", "*.go")
	ls.Dir = root
	out, err := ls.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	for _, rel := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if rel == "" || strings.HasSuffix(rel, "_test.go") || strings.HasPrefix(rel, "internal/shellquote/") || strings.HasPrefix(rel, "internal/fsnotify/") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		for _, n := range goQuotedCommands(t, rel, string(b)) {
			t.Errorf("%s:%d builds a command with strconv.Quote or %%q: a shell expands what is inside double quotes\nfix: shellquote.Quote(shellquote.Current(), text) (internal/shellquote), as the sibling lines do", rel, n)
		}
	}
}

func TestGoQuotedCommandsFindsTheCommandsOnly(t *testing.T) {
	for src, want := range map[string]int{
		`"hug task ask "+id+" --to "+who+" "+strconv.Quote(q)`: 1,
		`fmt.Sprintf("hug task set %s --accept %q", id, x)`:    1,
		`fmt.Sprintf("fix: rm %q (then)", p)`:                  1,
		`fmt.Sprintf("git -C %s commit -m %q", d, m)`:          1,
		`fix + " " + strconv.Quote(x)`:                         1,
		`fix + " " + shq(x)`:                                   0,
		`fmt.Fprintf(w, "hug land: could not write the note on %s: %v\nfix: hug task note %s %q\n", a, b, c, d)`: 1,
		`fmt.Fprintf(os.Stderr, "hug apps: unknown argument %q\nfix: hug apps --help\n", a)`:                     0,
		`fmt.Sprintf("invalid id %q: run hug task lint", id)`:                                                    0,
		`"--ci takes a CI run id, not "+strconv.Quote(run)`:                                                      0,
		`"hug cannot read the translated path "+fmt.Sprintf("%q", to)`:                                           0,
		`fmt.Sprintf("%s stopped at %s %q: fix: %s", op, c, s, f)`:                                               0,
		`"hug task ask "+id+" "+shellquote.Quote(shellquote.Current(), q)`:                                       0,
		`fmt.Sprintf("hug task set %s --accept %s", id, shellquote.Quote(sh, x))`:                                0,
	} {
		file := "package p\nvar _ = " + src + "\n"
		if got := len(goQuotedCommands(t, "x.go", file)); got != want {
			t.Errorf("%s: %d findings, want %d", src, got, want)
		}
	}
}

func srcOf(src string, n ast.Node) string { return src[n.Pos()-1 : n.End()-1] }
