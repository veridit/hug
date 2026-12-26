package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/internal/shellquote"
)

// ycsy7f: the command that appends forbid_cite runs in each shell hug prints
// it for, and leaves a hug.toml that hug's own reader accepts. Windows runs
// Git Bash, pwsh and Windows PowerShell 5.1 (a missing one is an error there:
// its Add-Content writes the ANSI code page with CRLF); elsewhere bash.
func TestForbidCiteAppendRunsInEachShell(t *testing.T) {
	t.Parallel()
	type shell struct {
		name string
		sh   shellquote.Shell
		args func(string) []string
	}
	dash := func(c string) []string { return []string{"-c", c} }
	shells := []shell{{"bash", shellquote.POSIX, dash}}
	if runtime.GOOS == "windows" {
		ps := func(c string) []string { return []string{"-NoProfile", "-NonInteractive", "-Command", c} }
		shells = append(shells, shell{"pwsh", shellquote.PowerShell, ps}, shell{"powershell", shellquote.PowerShell, ps})
	}
	const old = "layout = 3\n"
	for _, sh := range shells {
		path, err := exec.LookPath(sh.name)
		if err != nil {
			t.Errorf("%s is not on PATH: %v", sh.name, err)
			continue
		}
		dir := t.TempDir()
		board := filepath.Join(dir, filepath.FromSlash(TaskDir))
		if err := os.MkdirAll(board, 0o755); err != nil {
			t.Fatal(err)
		}
		conf := filepath.Join(board, task.ConfigName)
		if err := os.WriteFile(conf, []byte(old), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(path, sh.args(forbidCiteAppend(sh.sh, ".jcode/scratch/"))...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s: %v: %s", sh.name, err, out)
			continue
		}
		b, _ := os.ReadFile(conf)
		got := strings.ReplaceAll(string(b), "\r\n", "\n")
		if !strings.HasPrefix(got, old) || strings.Count(got, "forbid_cite") != 1 {
			t.Errorf("%s: hug.toml is %q, want the old text %q and one forbid_cite line", sh.name, b, old)
		}
		want := `forbid_cite = [".jcode/scratch/"]`
		var lines []string
		for _, l := range strings.Split(got, "\n") {
			if strings.HasPrefix(l, "forbid_cite") {
				lines = append(lines, l)
			}
		}
		if len(lines) != 1 || lines[0] != want {
			t.Errorf("%s: forbid_cite lines %q, want exactly %q", sh.name, lines, want)
		}
		forbid, err := task.ForbidCite(board)
		if err != nil || len(forbid) != 1 || forbid[0] != ".jcode/scratch/" {
			t.Errorf("%s: hug's reader got %q, %v from %q", sh.name, forbid, err, b)
		}
	}
}
