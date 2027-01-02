package repocheck

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// kbtgaf: /dev/null is a character device too. Whether a file is a terminal
// is asked one way in all of hug: term.IsTerminal (charmbracelet/x/term).
func TestNoCharDeviceModeIsAskedForATerminal(t *testing.T) {
	root := repoRoot(t)
	ls := exec.Command("git", "ls-files", "-z", "--", "*.go")
	ls.Dir = root
	out, err := ls.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	for _, rel := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if rel == "" || strings.HasSuffix(rel, "_test.go") || strings.HasPrefix(rel, "internal/repocheck/") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		for i, l := range bytes.Split(b, []byte("\n")) {
			if bytes.Contains(l, []byte("ModeCharDevice")) {
				t.Errorf("%s:%d asks os.ModeCharDevice: /dev/null has it too, so with output thrown away hug believes it has a terminal\nfix: term.IsTerminal(f.Fd()) (github.com/charmbracelet/x/term), as huginn/internal/cli/draft.go does", rel, i+1)
			}
		}
	}
}
