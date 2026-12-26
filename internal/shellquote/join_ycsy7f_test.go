package shellquote

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ycsy7f: Join puts commands in one line that stops at the first failure, in
// each shell: " && " for POSIX shells, which is what every line was before, and
// "a; if ($?) { b }" for PowerShell, whose 5.1 has no &&.

func TestJoinText(t *testing.T) {
	for _, c := range []struct {
		sh   Shell
		in   []string
		want string
	}{
		{POSIX, nil, ""},
		{POSIX, []string{"a"}, "a"},
		{POSIX, []string{"a", "b"}, "a && b"},
		{POSIX, []string{"a", "b", "c"}, "a && b && c"},
		{PowerShell, nil, ""},
		{PowerShell, []string{"a"}, "a"},
		{PowerShell, []string{"a", "b"}, "a; if ($?) { b }"},
		{PowerShell, []string{"a", "b", "c"}, "a; if ($?) { b; if ($?) { c } }"},
	} {
		if got := Join(c.sh, c.in...); got != c.want {
			t.Errorf("Join(%v, %q) = %q, want %q", c.sh, c.in, got, c.want)
		}
	}
}

func TestRemoveAndMoveText(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{Remove(POSIX, "'a b'", false), "rm 'a b'"},
		{Remove(POSIX, "'a b'", true), "rm -rf 'a b'"},
		{Remove(PowerShell, "'a b'", false), "Remove-Item -ErrorAction Stop -LiteralPath 'a b'"},
		{Remove(PowerShell, "'a b'", true), "Remove-Item -ErrorAction Stop -Recurse -Force -LiteralPath 'a b'"},
		{Move(POSIX, "'a'", "'b'"), "mv 'a' 'b'"},
		{Move(PowerShell, "'a'", "'b'"), "Move-Item -ErrorAction Stop -LiteralPath 'a' 'b'"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

const joinMarker = "JOINSTEP"

// TestJoinStopsAtTheFirstFailureInEachShell runs joined lines in the real
// shells, with this test binary as the program: "say X" prints X, "fail"
// exits 1. Windows runs Git Bash, PowerShell 7 and Windows PowerShell 5.1 (a
// missing one is an error there); elsewhere bash, and zsh when present.
func TestJoinStopsAtTheFirstFailureInEachShell(t *testing.T) {
	if flag.NArg() > 0 && flag.Arg(0) == joinMarker {
		if flag.Arg(1) == "fail" {
			os.Exit(1)
		}
		fmt.Println(flag.Arg(2))
		os.Exit(0)
	}
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	type shell struct {
		name string
		sh   Shell
		line func(string) []string
	}
	dash := func(c string) []string { return []string{"-c", c} }
	shells := []shell{{"bash", POSIX, dash}}
	if _, err := exec.LookPath("zsh"); err == nil {
		shells = append(shells, shell{"zsh", POSIX, dash})
	}
	if runtime.GOOS == "windows" {
		ps := func(c string) []string { return []string{"-NoProfile", "-NonInteractive", "-Command", c} }
		shells = append(shells, shell{"pwsh", PowerShell, ps}, shell{"powershell", PowerShell, ps})
	}
	for _, sh := range shells {
		path, err := exec.LookPath(sh.name)
		if err != nil {
			t.Errorf("%s is not on PATH: %v", sh.name, err)
			continue
		}
		step := func(how, word string) string {
			c := Word(sh.sh, exe) + " '-test.run=^TestJoinStopsAtTheFirstFailureInEachShell$' " + joinMarker + " " + how + " " + word
			if sh.sh == PowerShell {
				c = "& " + Quote(sh.sh, exe) + " '-test.run=^TestJoinStopsAtTheFirstFailureInEachShell$' " + joinMarker + " " + how + " " + word
			}
			return c
		}
		for _, c := range []struct {
			name  string
			steps []string
			want  string
		}{
			{"two that succeed run both", []string{step("say", "one"), step("say", "two")}, "one,two"},
			{"three that succeed run all", []string{step("say", "one"), step("say", "two"), step("say", "three")}, "one,two,three"},
			{"a failing first stops the second", []string{step("fail", "x"), step("say", "two")}, ""},
			{"a failing second stops the third", []string{step("say", "one"), step("fail", "x"), step("say", "three")}, "one"},
		} {
			line := Join(sh.sh, c.steps...)
			out, _ := exec.Command(path, sh.line(line)...).CombinedOutput()
			got := strings.Join(strings.Fields(string(out)), ",")
			if got != c.want {
				t.Errorf("%s: %s: line %q printed %q, want %q", sh.name, c.name, line, got, c.want)
			}
		}
	}
}

// TestRemoveAndMoveRunInEachShell runs the lines Remove and Move print, in the
// shells of the test above, in a folder named with a space, brackets and a
// quote: the disk is looked at after each, and removing what is not there
// stops the next command.
func TestRemoveAndMoveRunInEachShell(t *testing.T) {
	t.Parallel()
	type shell struct {
		name string
		sh   Shell
		args func(string) []string
	}
	dash := func(c string) []string { return []string{"-c", c} }
	shells := []shell{{"bash", POSIX, dash}}
	if _, err := exec.LookPath("zsh"); err == nil {
		shells = append(shells, shell{"zsh", POSIX, dash})
	}
	if runtime.GOOS == "windows" {
		ps := func(c string) []string { return []string{"-NoProfile", "-NonInteractive", "-Command", c} }
		shells = append(shells, shell{"pwsh", PowerShell, ps}, shell{"powershell", PowerShell, ps})
	}
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }
	for _, s := range shells {
		path, err := exec.LookPath(s.name)
		if err != nil {
			t.Errorf("%s is not on PATH: %v", s.name, err)
			continue
		}
		root := filepath.Join(t.TempDir(), "a b [x] it's")
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(root, "f [1].txt")
		dir := filepath.Join(root, "d [2]")
		moved := filepath.Join(root, "m [3]")
		mk := func() {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			for _, f := range []string{file, filepath.Join(dir, "inner.txt")} {
				if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
		say := func(w string) string {
			if s.sh == PowerShell {
				return "Write-Output " + w
			}
			return "echo " + w
		}
		run := func(line string) string {
			out, _ := exec.Command(path, s.args(line)...).CombinedOutput()
			return strings.Join(strings.Fields(string(out)), ",")
		}
		q := func(p string) string { return Quote(s.sh, p) }
		mk()
		if got := run(Join(s.sh, Remove(s.sh, q(file), false), say("one"))); got != "one" || exists(file) || !exists(dir) {
			t.Errorf("%s: remove file: printed %q, file there %v, folder there %v", s.name, got, exists(file), exists(dir))
		}
		if got := run(Join(s.sh, Remove(s.sh, q(dir), true), say("two"))); got != "two" || exists(dir) {
			t.Errorf("%s: remove folder: printed %q, folder there %v", s.name, got, exists(dir))
		}
		mk()
		if got := run(Join(s.sh, Move(s.sh, q(dir), q(moved)), say("three"))); got != "three" || exists(dir) || !exists(filepath.Join(moved, "inner.txt")) {
			t.Errorf("%s: move: printed %q, old there %v, inner moved %v", s.name, got, exists(dir), exists(filepath.Join(moved, "inner.txt")))
		}
		if runtime.GOOS == "windows" {
			// A file held open cannot be deleted there (Go opens without
			// FILE_SHARE_DELETE): the next command must not run.
			held := filepath.Join(root, "held.txt")
			if err := os.WriteFile(held, []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			f, err := os.Open(held)
			if err != nil {
				t.Fatal(err)
			}
			out := run(Join(s.sh, Remove(s.sh, q(held), false), say("AFTERMARK")))
			f.Close()
			if strings.Contains(out, "AFTERMARK") || !exists(held) {
				t.Errorf("%s: a file held open: printed %q, file there %v", s.name, out, exists(held))
			}
		}
		gone := filepath.Join(root, "not there")
		// rm -rf of what is not there succeeds (that is today's POSIX text, kept
		// byte for byte); Remove-Item fails, and so does everything else here.
		for _, c := range []struct {
			what, cmd string
			stops     bool
		}{
			{"remove missing file", Remove(s.sh, q(gone), false), true},
			{"remove missing folder", Remove(s.sh, q(gone), true), s.sh == PowerShell},
			{"move missing", Move(s.sh, q(gone), q(gone+"2")), true},
		} {
			ran := strings.Contains(run(Join(s.sh, c.cmd, say("AFTERMARK"))), "AFTERMARK")
			if ran == c.stops {
				t.Errorf("%s: %s: next command ran = %v, want %v", s.name, c.what, ran, !c.stops)
			}
		}
	}
}
