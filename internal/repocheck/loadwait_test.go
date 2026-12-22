package repocheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// r141ny: no test and no script waits on the load average. On macOS it counts
// threads waiting on I/O: on 2026-12-22 a terminal test waited for load 556 to
// fall below 120 until it was killed, with no end of its own. A wait for a free
// CPU goes through internal/cpuidle, which has a bound. internal/cond is hug's
// "when load below N" feature and reads the load on purpose.
func TestNoTestOrScriptWaitsOnLoad(t *testing.T) {
	root := repoRoot(t)
	out, err := exec.Command("git", "-C", root, "ls-files", "*_test.go", "scripts", "muninn/scripts", ".github").Output()
	if err != nil {
		t.Fatal(err)
	}
	reads := regexp.MustCompile(`vm\.loadavg|/proc/loadavg`)
	seen := 0
	for _, f := range strings.Fields(string(out)) {
		if strings.HasPrefix(f, "internal/cond/") || f == "internal/repocheck/loadwait_test.go" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue // a tracked file this tree deleted
		}
		seen++
		for i, l := range strings.Split(string(b), "\n") {
			if m := reads.FindString(l); m != "" {
				t.Errorf("%s:%d reads the load average (%s)\nfix: cpuidle.Wait from internal/cpuidle, or scripts/pretest's idle()", f, i+1, m)
			}
		}
	}
	if seen < 100 {
		t.Fatalf("the guard read only %d files", seen)
	}
}
