package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// en01tv: one hug task sync asks git no question twice that cannot have a
// different answer within it: the unchanging facts of bzyt7r (top folder,
// remotes' names, ...) and the tip of origin's main line, which sync reads
// for its deduction pass and does not move. The test counts git's processes
// for the sync and says how many there were.
func TestSyncAsksGitNothingTwiceWithinOnePass(t *testing.T) {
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
	a := f.a
	id := newTicket(t, a, "Syncs")
	// The first pass records where main and the tags are; the second has a
	// note to push. Each is one pass, and neither asks twice.
	for i, prepare := range []func(){func() {}, func() { execute(t, a, "note", id, "something to push") }} {
		prepare()
		if err := os.Remove(log); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		execute(t, a, "sync")
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		seen := map[string]int{}
		for _, line := range lines {
			// The tip of origin's main line is one fact in one pass, however it
			// is asked: with --quiet or without.
			key := strings.Replace(line, "--quiet ", "", 1)
			if unchangingFact.MatchString(line) || strings.Contains(line, "rev-parse --verify") && strings.Contains(line, "refs/remotes/origin/main") {
				if seen[key]++; seen[key] == 2 {
					t.Errorf("sync %d asked git %q twice", i+1, line)
				}
			}
		}
		t.Logf("sync %d started %d git processes", i+1, len(lines))
	}
}
