package repocheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// ycsy7f: a command line hug prints joins its commands through
// shellquote.Join, never with a literal " && ": Windows PowerShell 5.1 has no
// &&. joinedLiterals are the string literals of src that hold " && ".
func joinedLiterals(name, src string) ([]string, error) {
	f, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
	if err != nil {
		return nil, err
	}
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
			if s, err := strconv.Unquote(l.Value); err == nil && strings.Contains(s, " && ") {
				out = append(out, joinKey(s))
			}
		}
		return true
	})
	return out, nil
}

// joinKey is a literal as the allow-list holds it: whole up to 80 runes, else
// its first 80 (help text and scripts are long and not worth quoting twice).
func joinKey(s string) string {
	if r := []rune(s); len(r) > 80 {
		return string(r[:80])
	}
	return s
}

// joinAllowed are the literals that may still hold " && ": file and text,
// never a line number. Each is a line to move to shellquote.Join (the list
// empties in the one commit that does it) or text no shell reads.
var joinAllowed = map[string][]string{
	"huginn/gitbranch/catchup.go": {
		" && ",
	},
	"huginn/gitbranch/gitbranch.go": {
		" && ",
		"git config --global user.name \"Your Name\" && git config --global user.email \"you",
		" && git -C ",
		" worktree prune && git -C ",
		"sudo apt-get update && sudo apt-get install git && git --version",
		"brew install git && git --version",
		" && ",
		" add --all && git -C ",
		" && hug upgrade",
		" && hug upgrade",
		" && hug upgrade",
		" && hug upgrade",
	},
	"huginn/gitbranch/unborn.go": {
		" add --all && git -C ",
		" && hug upgrade",
		" && hug upgrade",
	},
	"huginn/internal/cli/backlogcheck.go": {
		" && hug task setup",
	},
	"huginn/internal/cli/cleanup.go": {
		"cd /path/to/your/git/repo && hug task import backlog DIR",
		" && ",
		" && git -C ",
	},
	"huginn/internal/cli/cli.go": {
		"this board is newer than this hug: the board has layout %d (hug.toml on branch %",
		"cd /path/to/your/git/repo && hug task init",
		" && hug task done ",
		" && ",
	},
	"huginn/internal/cli/commitmsg.go": {
		"\n# Installed by hug task install commit-msg; hug task uninstall commit-msg\n# rem",
		"\" '\n\t$0 == \"@@hug-trailers@@\" { t = 1; next }\n\t!t {\n\t\tline = $0; sub(/#.*/, \"\", ",
		"cd /path/to/your/git/repo && hug task install commit-msg",
	},
	"huginn/internal/cli/defects.go": {
		"cd /path/to/your/git/repo && hug task defects",
	},
	"huginn/internal/cli/help.go": {
		"Pulls, checks dependencies and ownership, sets doing, commits and pushes as a lo",
	},
	"huginn/internal/cli/memory_layout.go": {
		" && hug upgrade",
	},
	"huginn/internal/cli/people.go": {
		" && hug task people add ",
	},
	"huginn/internal/cli/setup.go": {
		"cd /path/to/your/git/repo && hug task setup",
		" --dry-run && hug task import backlog ",
		" --dry-run && hug task import files ",
		" && hug task lint; afterwards cite files as file:NAME (this task) or task:ID/NAM",
		" && git -C ",
		" && git -C ",
		" && hug task lint --code forbidden-citation",
		"hug apps install --dry-run && hug apps install, then restart those apps",
		"hug apps install --dry-run && hug apps install, then restart pig",
		"hug apps install --dry-run && hug apps install, then start a new agy session",
	},
	"huginn/internal/land/cleanup.go": {
		"git fetch %s %s && git log --oneline %s/main..FETCH_HEAD",
		"git fetch %s %s && git log --oneline %s/main..FETCH_HEAD",
		"git fetch %s %s && git log --oneline %s/main..FETCH_HEAD",
		" && ",
	},
	"huginn/internal/task/busy.go": {
		" --state todo && hug task note ",
		" --state todo && hug task note ",
		" && hug task note ",
	},
	"huginn/internal/team/stop.go": {
		" && hug team stop ",
	},
	"huginn/internal/team/team.go": {
		" && ",
		" fetch origin && if ",
		" fetch origin && if ",
	},
	"huginn/internal/tui/reload.go": {
		"git clone https://github.com/veridit/hug && cd hug && go install ./cmd/hug",
	},
	"muninn/internal/app/binding.go": {
		" scope %q is not visible from %s: a memory stored there would be hidden from thi",
		"cwd %s: %v\nfix: cd %s && hug mem status",
	},
}

func TestJoinedCommandsGoThroughShellquoteJoin(t *testing.T) {
	root := repoRoot(t)
	ls := exec.Command("git", "ls-files", "-z", "--", "*.go")
	ls.Dir = root
	out, err := ls.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	found := map[string][]string{}
	for _, rel := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if rel == "" || strings.HasSuffix(rel, "_test.go") || strings.HasPrefix(rel, "internal/shellquote/") || strings.HasPrefix(rel, "cmd/hug/_pigext/") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue // deleted in the worktree
		}
		lits, err := joinedLiterals(rel, string(b))
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			continue
		}
		found[rel] = lits
	}
	if os.Getenv("YCSY7F_DUMP") != "" {
		var files []string
		for f, l := range found {
			if len(l) > 0 {
				files = append(files, f)
			}
		}
		sort.Strings(files)
		for _, f := range files {
			for _, l := range found[f] {
				t.Logf("ALLOW %s %q", f, l)
			}
		}
	}
	// A multiset: an entry stands for one literal, so a second " && " in a file
	// that has one is a finding.
	for rel, lits := range found {
		left := append([]string(nil), joinAllowed[rel]...)
		for _, l := range lits {
			if i := indexOf(left, l); i >= 0 {
				left = append(left[:i], left[i+1:]...)
				continue
			}
			t.Errorf("%s joins commands with a literal \" && \": %q\nfix: build it with shellquote.Join(shellquote.Current(), first, second) (internal/shellquote); Windows PowerShell 5.1 has no &&", rel, l)
		}
	}
	for rel, want := range joinAllowed {
		left := append([]string(nil), found[rel]...)
		for _, w := range want {
			if i := indexOf(left, w); i >= 0 {
				left = append(left[:i], left[i+1:]...)
				continue
			}
			t.Errorf("joinAllowed has an entry that no longer matches: %s: %q\nfix: delete it from joinAllowed in internal/repocheck/join_ycsy7f_test.go", rel, w)
		}
	}
}

func indexOf(list []string, s string) int {
	for i, x := range list {
		if x == s {
			return i
		}
	}
	return -1
}

func TestJoinedLiteralsFindsStringsOnly(t *testing.T) {
	src := "package p\nfunc f() { _ = a && b; _ = \"x && y\"; _ = `p && q`; _ = \"a&&b\"; _ = \"a \" + \" && \" + \"b\" }\nvar a, b bool"
	got, err := joinedLiterals("p.go", src)
	if err != nil || len(got) != 3 {
		t.Fatalf("%q %v; want the three literals with ' && '", got, err)
	}
}
