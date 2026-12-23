package repocheck

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 7phakt: a golden that holds the day a test read from the real clock goes
// red the next day (TestTagVerbGolden, hthb2n, was caught only because CI
// crossed midnight UTC). Running the golden packages with the clock a week
// ahead is not possible: there is no clock every test shares. So the check
// is on the file: no testdata file holds the day of the commit that last
// changed it, unless it is on goldenSnapshots with the reason.

// goldenSnapshots are testdata files that hold their commit's day by
// coincidence, by path, never by pattern.
var goldenSnapshots = map[string]string{
	"huginn/internal/cache/testdata/schema/9/9s0vj3.md":                     "a copy of a real task file; its dates are text",
	"huginn/internal/cache/testdata/schema/README.md":                       "says when the schema fixtures were copied",
	"huginn/internal/cache/testdata/schema/x/x0both.md":                     "a fixture task file with fixed dates",
	"huginn/internal/task/testdata/zknz8h_history.md":                       "a copy of a real task's history",
	"huginn/internal/tui/testdata/qcq3tm-board/h/hjbfzd/capture-wording.md": "a quoted owner message with its date",
	"huginn/internal/tui/testdata/yp3c09/before.md":                         "a copy of a real task file; its dates are text",
	"internal/repocheck/testdata/ci-goldens/failed.log":                     "a CI log as gh printed it",
	"muninn/run/testdata/v136/golden/tidy-dupes.json":                       "a snapshot of a real store, taken that day",
	"muninn/run/testdata/v136/golden/tidy-scan.json":                        "a snapshot of a real store, taken that day",
	"muninn/run/testdata/v136/memories.json":                                "a snapshot of a real store, taken that day",
}

// goldenDayHits lists the tracked files under any testdata/ in the git repo
// at root that hold the day (UTC, or the committer's own) of the commit that
// last changed them, minus allow. Nil, nil when the history is shallow.
func goldenDayHits(root string, allow map[string]string) ([]string, error) {
	gitOut := func(args ...string) (string, error) {
		out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
		return string(out), err
	}
	if out, err := gitOut("rev-parse", "--is-shallow-repository"); err != nil || strings.TrimSpace(out) != "false" {
		return nil, err // a shallow clone dates every file with its tip
	}
	// Newest commit first: a file's first line is the commit that last changed it.
	out, err := gitOut("log", "--name-only", "--no-renames", "--format=@%ct %cI", "--", ":(glob)**/testdata/**")
	if err != nil {
		return nil, err
	}
	days := map[string][]string{} // file -> the commit's day in UTC and in the committer's zone
	var cur []string
	for _, line := range strings.Split(out, "\n") {
		switch {
		case line == "":
		case strings.HasPrefix(line, "@"):
			f := strings.Fields(line[1:])
			sec, err := strconv.ParseInt(f[0], 10, 64)
			if err != nil || len(f[1]) < 10 {
				return nil, fmt.Errorf("git log line %q", line)
			}
			cur = []string{time.Unix(sec, 0).UTC().Format("2006-01-02"), f[1][:10]}
		default:
			if _, seen := days[line]; !seen {
				days[line] = cur
			}
		}
	}
	var hits []string
	for file, ds := range days {
		if _, ok := allow[file]; ok {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			continue // deleted since
		}
		for _, d := range ds {
			if strings.Contains(string(b), d) {
				hits = append(hits, file)
				break
			}
		}
	}
	sort.Strings(hits)
	return hits, nil
}

func TestGoldenDayHitsFlagsACommitDay(t *testing.T) {
	root := t.TempDir()
	git := func(date string, args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", root, "-c", "user.name=T", "-c", "user.email=t@example.invalid"}, args...)...)
		c.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+date, "GIT_AUTHOR_DATE="+date)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", args, out, err)
		}
	}
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("2026-03-05T12:00:00Z", "init", "-q")
	write("a/testdata/today.golden", "created: 2026-03-05\n")
	write("a/testdata/old.golden", "created: 2026-01-01\n")
	write("a/testdata/snap.golden", "taken 2026-03-05\n")
	write("a/notgolden.txt", "2026-03-05\n")
	git("2026-03-05T12:00:00Z", "add", "-A")
	git("2026-03-05T12:00:00Z", "commit", "-q", "-m", "one")
	// A later commit changes old.golden to a new date: the day it holds is
	// still not the commit's.
	write("a/testdata/old.golden", "created: 2026-01-02\n")
	git("2026-03-06T12:00:00Z", "commit", "-q", "-a", "-m", "two")
	got, err := goldenDayHits(root, map[string]string{"a/testdata/snap.golden": "fixed text"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a/testdata/today.golden"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("hits %v, want %v", got, want)
	}
}

func TestRepoGoldensHoldNoCommitDay(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	hits, err := goldenDayHits(root, goldenSnapshots)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hits {
		t.Errorf("%s holds the day of the commit that last changed it: a test that read that day from the clock makes the golden go red tomorrow\nfix: give that test its own clock (task.Now, fixNow, Env.Now) and rewrite %s, or list it on goldenSnapshots in internal/repocheck/goldendays_test.go with the reason", h, h)
	}
}
