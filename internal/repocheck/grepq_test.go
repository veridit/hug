package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// bhw8he: under set -o pipefail, `printf "$OUT" | grep -q WORD` fails at random
// when WORD is there: grep leaves at the first match, the writer gets SIGPIPE
// and the pipe's status is 141. On a busy Mac about 1 in 100 (r7pveh's land
// stopped on it). bash -c '...' starts a shell without pipefail and is safe;
// a line that has one is skipped whole, also a pipe outside its quotes.
// The options may be apart (grep -E -q), long, or have a number (grep -A 2 -q).
var pipeIntoEarlyGrep = regexp.MustCompile(`\|\s*grep\s+((-[^\s-]\S*|--\S+)\s+(\d+\s+)?)*(-[a-zA-Z]*[qm]|--(quiet|silent|max-count))`)

// earlyGreps are the lines of a script (1-based) that pipe into a grep that
// leaves early, when the script sets pipefail.
func earlyGreps(script string) []int {
	if !strings.Contains(script, "pipefail") {
		return nil
	}
	var out []int
	for i, l := range strings.Split(script, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") || strings.Contains(l, "bash -c ") {
			continue
		}
		if pipeIntoEarlyGrep.MatchString(l) {
			out = append(out, i+1)
		}
	}
	return out
}

func TestScriptsDoNotPipeIntoGrepQ(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(repoRoot(t), "scripts", "*"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts found: %v", err)
	}
	for _, f := range files {
		if st, err := os.Stat(f); err != nil || st.IsDir() {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range earlyGreps(string(b)) {
			t.Errorf("scripts/%s:%d pipes into grep -q under pipefail: it fails at random when the word is there\nfix: grep -q WORD <<<\"$TEXT\", or a function that reads the rest of its input", filepath.Base(f), n)
		}
	}
}

func TestEarlyGrepsFindsThePipeOnly(t *testing.T) {
	const pf = "set -uo pipefail\n"
	for script, want := range map[string]int{
		pf + `printf "%s\n" "$OUT" | grep -q x`:    1,
		pf + `cmd | grep -qiE x`:                   1,
		pf + `cmd | grep -m1 x`:                    1,
		pf + `cmd | grep -E -q x`:                  1,
		pf + `cmd | grep -i -m1 x`:                 1,
		pf + `cmd | grep -im 1 x`:                  1,
		pf + `cmd | grep -A 2 -q x`:                1,
		pf + `cmd | grep --quiet x`:                1,
		pf + `cmd | grep --max-count=1 x`:          1,
		pf + `cmd | grep -c -- -q`:                 0,
		pf + `cmd | grep -E x-q`:                   0,
		pf + `grep -q x <<<"$OUT"`:                 0,
		pf + `cmd | grep x | wc -l`:                0,
		pf + `# cmd | grep -q x`:                   0,
		pf + `check "a" bash -c "cmd | grep -q x"`: 0,
		`cmd | grep -q x`:                          0, // no pipefail: the status is grep's
	} {
		if got := len(earlyGreps(script)); got != want {
			t.Errorf("%q: %d lines found, want %d", script, got, want)
		}
	}
}
