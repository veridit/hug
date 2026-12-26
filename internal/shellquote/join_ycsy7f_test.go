package shellquote

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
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
		{Remove(PowerShell, "'a b'", false), "Remove-Item -LiteralPath 'a b'"},
		{Remove(PowerShell, "'a b'", true), "Remove-Item -Recurse -Force -LiteralPath 'a b'"},
		{Move(POSIX, "'a'", "'b'"), "mv 'a' 'b'"},
		{Move(PowerShell, "'a'", "'b'"), "Move-Item -LiteralPath 'a' 'b'"},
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
