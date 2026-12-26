package shellquote

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// hyexyj: the line Quote makes is run in the real shells, with this test
// binary as the program that receives the argument, and what arrived must be
// the text. Windows runs Git Bash (bash), PowerShell 7 (pwsh) and Windows
// PowerShell 5.1 (powershell), and a missing one there is an error; elsewhere
// only bash runs, because a pwsh found on Linux or macOS is no shell an agent's
// fix line is pasted into.
const echoMarker = "ECHOARGS"

func single(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func TestQuoteArrivesIntactInEachShell(t *testing.T) {
	if flag.NArg() > 0 && flag.Arg(0) == echoMarker {
		// The child run: print each argument that arrived, quoted in ASCII
		// (a shell re-encodes non-ASCII output), one per line, and stop.
		for _, a := range flag.Args()[1:] {
			fmt.Println(strconv.QuoteToASCII(a))
		}
		os.Exit(0)
	}
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	texts := []string{"plain", "a b", "$HOME", "`x`", "$HOME `x`", "it's", `say "x"`, `a'b"c`, "''", `C:\Users\a b\x`, "50% $env:PATH $(whoami)", "‘x’"}
	type shell struct {
		name string
		sh   Shell
		line func(call string) []string
	}
	shells := []shell{{"bash", POSIX, func(c string) []string { return []string{"-c", c} }}}
	if z, err := exec.LookPath("zsh"); err == nil && z != "" {
		// zsh, the Mac's login shell, reads a leading = (=ls is /bin/ls);
		// not required, so only where it is on PATH.
		shells = append(shells, shell{"zsh", POSIX, func(c string) []string { return []string{"-c", c} }})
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
		// The program and its flag are quoted for the shell too: PowerShell
		// splits an unquoted -test.run=X at the dot (run 51865986276).
		prefix := single(exe) + " '-test.run=^TestQuoteArrivesIntactInEachShell$' " + echoMarker + " "
		if sh.sh == PowerShell {
			prefix = "& " + prefix
		}
		type form struct{ how, text, call string }
		var forms []form
		for _, text := range texts {
			forms = append(forms, form{"Quote", text, Quote(sh.sh, text)})
		}
		// Word is bare for plain text, so these show what a bare word reaches.
		for _, text := range append(texts, "a,b", "@x", "-a.b=c", "a=~/x", "=ls", "a=ls", "C:/Users/RUNNER~1/x", "C:/Users/jørgen/bin/hug", "/usr/bin/hug", "--accept") {
			forms = append(forms, form{"Word", text, Word(sh.sh, text)})
		}
		for _, f := range forms {
			call := prefix + f.call
			out, err := exec.Command(path, sh.line(call)...).CombinedOutput()
			lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")), "\n")
			var got []string
			for _, l := range lines {
				u, e := strconv.Unquote(l)
				if e != nil {
					got = nil
					break
				}
				got = append(got, u)
			}
			if err != nil || len(got) != 1 {
				t.Errorf("%s: %s\n  did not run to one argument (err %v, output %q)", sh.name, call, err, out)
				continue
			}
			t.Logf("%s: %s(%q) = %s arrived as %q", sh.name, f.how, f.text, f.call, got[0])
			if sh.name == "powershell" && strings.Contains(f.text, `"`) {
				// Ruled (a): the single-quote line is printed always. Windows
				// PowerShell 5.1 drops a " from a native program's argument
				// (run 51871808612: say "x" arrived as say x); pwsh 7 and
				// Git Bash keep it. The limit is in changelog.d/hyexyj.md.
				continue
			}
			if runtime.GOOS == "windows" && sh.name == "bash" && strings.HasPrefix(f.text, "/") {
				// Git Bash turns an argument that starts with / into a Windows
				// path when it starts a Windows program, quoted or not (run
				// 51885576740: /Users/x arrived as C:/Program Files/Git/Users/x).
				// Pinned: it does not arrive as written, and the text is its tail.
				if got[0] == f.text || !strings.HasSuffix(got[0], f.text) {
					t.Errorf("bash on Windows: %s(%q) arrived as %q, want a Windows path ending in the text (the known Git Bash limit)", f.how, f.text, got[0])
				}
				continue
			}
			if got[0] != f.text {
				t.Errorf("%s: %s(%q) = %s arrived as %q", sh.name, f.how, f.text, f.call, got[0])
			}
		}
	}
}
