package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// hyexyj: a fix: line is pasted into the shell an agent runs commands in. On
// Windows that is Git Bash, PowerShell 7 (pwsh) or Windows PowerShell 5.1
// (powershell). This test runs the line shellQuote makes in each of them, with
// this test binary as the program that receives the argument, and says what
// arrived. The flag is quoted: PowerShell splits an unquoted -test.run=X at the
// dot (run 51865986276: "flag provided but not defined: -test"). echoArgsMarker is the first non-flag argument of that child run.
const echoArgsMarker = "ECHOARGS"

func posixSingle(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func TestShellQuoteDeliversTheTextToEachShell(t *testing.T) {
	if flag.NArg() > 0 && flag.Arg(0) == echoArgsMarker {
		// Child run: print the arguments that arrived, as JSON, and stop.
		b, _ := json.Marshal(flag.Args()[1:])
		fmt.Println(string(b))
		os.Exit(0)
	}
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	texts := []string{"plain", "a b", "$HOME", "`x`", "$HOME `x`", "it's", `say "x"`, `C:\Users\a b\x`, "50% $env:PATH $(whoami)"}
	type shell struct {
		name string
		argv func(line string) []string
	}
	shells := []shell{
		{"bash", func(line string) []string { return []string{"-c", line} }},
		{"pwsh", func(line string) []string { return []string{"-NoProfile", "-NonInteractive", "-Command", line} }},
		{"powershell", func(line string) []string { return []string{"-NoProfile", "-NonInteractive", "-Command", line} }},
	}
	ran := 0
	for _, sh := range shells {
		path, err := exec.LookPath(sh.name)
		if err != nil {
			// Windows runners have all three: a missing one there is a defect
			// of the runner, not a reason to pass; elsewhere only bash exists.
			if runtime.GOOS == "windows" {
				t.Errorf("%s is not on PATH on Windows: %v", sh.name, err)
			}
			continue
		}
		for _, text := range texts {
			line := "& " + posixSingle(exe) + " '-test.run=^TestShellQuoteDeliversTheTextToEachShell$' " + echoArgsMarker + " " + shellQuote(text)
			if sh.name == "bash" {
				line = posixSingle(exe) + " '-test.run=^TestShellQuoteDeliversTheTextToEachShell$' " + echoArgsMarker + " " + shellQuote(text)
			}
			out, err := exec.Command(path, sh.argv(line)...).CombinedOutput()
			ran++
			var got []string
			jerr := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &got)
			if err != nil || jerr != nil || len(got) != 1 {
				t.Errorf("%s: line %s\n  did not run to an answer (err %v, output %q)", sh.name, line, err, out)
				continue
			}
			t.Logf("%s: %s received %q", sh.name, shellQuote(text), got[0])
			if got[0] != text {
				t.Errorf("%s: shellQuote(%q) = %s arrived as %q", sh.name, text, shellQuote(text), got[0])
			}
		}
	}
	if ran == 0 {
		t.Fatal("no shell ran: bash is missing")
	}
}
