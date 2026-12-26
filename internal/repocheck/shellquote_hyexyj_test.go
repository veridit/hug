package repocheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
