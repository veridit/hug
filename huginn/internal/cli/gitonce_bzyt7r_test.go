package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// bzyt7r check 1: a fact that cannot change while a command runs (the top
// folder, the common git dir, the remotes' names, core.sshCommand, git's
// version) is asked of git once within one command, for each folder asked.
// HEAD, refs, the index and status are asked again: those can change.
//
// A fake git first on PATH logs every call, then runs the real one. The log
// holds a "=== step" line before each command; the fixture's own git calls
// (lgit) come under "=== fixture" and are not counted.
var unchangingFact = regexp.MustCompile(`(^| )(rev-parse --path-format=absolute --show-toplevel --git-common-dir|rev-parse --path-format=absolute --git-common-dir|rev-parse --show-toplevel|remote|config --get core\.sshCommand|--version)$`)

func TestNoUnchangingFactIsAskedTwiceWithinOneCommand(t *testing.T) {
	f := newLandFix(t, "")
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(bin, "log")
	script := "#!/bin/sh\necho \"$*\" >> '" + log + "'\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	mark := func(step string) {
		h, e := os.OpenFile(log, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
		if e != nil {
			t.Fatal(e)
		}
		h.WriteString("=== " + step + "\n")
		h.Close()
	}
	a := f.a
	mark("new")
	id := newTicket(t, a, "Once")
	mark("fixture")
	lgit(t, a.Cwd, "checkout", "-q", "-b", id, "main")
	if err := os.WriteFile(filepath.Join(a.Cwd, "once.txt"), []byte("once\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, a.Cwd, "add", "-A")
	lgit(t, a.Cwd, "commit", "-q", "-m", "Once ("+id+")")
	lgit(t, a.Cwd, "push", "-q", "origin", id)
	tip := lgit(t, a.Cwd, "rev-parse", "HEAD")
	lgit(t, a.Cwd, "checkout", "-q", "main")
	steps := [][]string{
		{"take", id, "--model", "test-model", "--as", "wonce", "--branch", id},
		{"note", id, "a note of some length"},
		{"check", id, "1", "ticked with evidence", "--as", "wonce"},
		{"review", id, "--by", "crab", "--as", "wonce"},
		{"answer", id, "APPROVE " + tip[:10] + " (CI 1 3/3)", "--as", "crab"},
	}
	for _, s := range steps {
		mark(s[0])
		execute(t, a, s...)
	}
	mark("land")
	if code, out := f.land(id); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	mark("done")
	execute(t, a, "done", id, "--as", "wonce")
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	step, seen := "", map[string]int{}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "=== ") {
			step, seen = strings.TrimPrefix(line, "=== "), map[string]int{}
			continue
		}
		if step == "fixture" || line == "" || !unchangingFact.MatchString(line) {
			continue
		}
		if seen[line]++; seen[line] == 2 {
			t.Errorf("hug %s asked git %q twice", step, line)
		}
	}
}
