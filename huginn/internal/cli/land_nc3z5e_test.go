package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// nc3z5e: a land whose own replay folder lost files says so, rebuilds the
// folder at the same commit and runs again the local step that failed, once;
// it never tells a worker to fix a branch for it. Against the fake gh of
// land_tcarja_test.go and the Mac fixture of land_p9eehn_test.go.

// emptyReplay is a macOS command body that empties the replay folder it runs
// in (everything but .git) and fails as a missing script does: exit 127.
// once: only the first run does it (a marker in fake/), later runs are green.
func (f *landFix) emptyReplay(once bool, how string) string {
	marker := filepath.Join(f.fake, "emptied")
	empty := `find . -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} +`
	if how == "gone" {
		empty = `d="$PWD"; cd /; rm -rf "$d"`
	}
	body := empty + "\n" + `echo "sh: scripts/ci-local-macos: No such file or directory"; exit 127`
	if !once {
		return body
	}
	return `if [ ! -e "` + marker + `" ]; then : > "` + marker + `"
` + body + `
fi
` + macGreen
}

var lostFiles = regexp.MustCompile(`lost (\d+) tracked files?`)

// Check 1: emptied before the macOS command ran on: the land says which
// files were gone, rebuilds the folder, runs the macOS command again and lands.
func TestLandEmptiedReplayFolderIsRebuiltAndLands(t *testing.T) {
	for _, how := range []string{"emptied", "gone"} {
		t.Run(how, func(t *testing.T) {
			f := newLandFix(t, "")
			f.macFix(f.emptyReplay(true, how), shardsCheck)
			id, _ := f.task("Feature", "feature.txt", "feature\n")
			f.setView(viewMacQueued)
			f.pending(701, 2)
			before := f.mainSHA()
			code, out := f.land(id)
			if code != 0 {
				t.Fatalf("a land whose replay folder was emptied once did not land: exit %d\n%s", code, out)
			}
			if f.mainSHA() == before {
				t.Fatal("main did not move")
			}
			if n := f.ranCount("mac-ran"); n != 2 {
				t.Fatalf("the macOS command ran %d times, want 2 (the emptied run, then once again)", n)
			}
			if strings.Contains(out, "fix the failure on the branch") {
				t.Fatalf("the land blamed the branch for its own folder:\n%s", out)
			}
			m := lostFiles.FindStringSubmatch(out)
			if m == nil {
				t.Fatalf("the land does not say how many tracked files its folder lost:\n%s", out)
			}
			if !strings.Contains(out, "rebuilt") || !strings.Contains(out, "hug-land") {
				t.Fatalf("the land does not name the folder it rebuilt:\n%s", out)
			}
			list := regexp.MustCompile(`lost \d+ tracked files? \(([^)]*)\)`).FindStringSubmatch(out)
			if list == nil || len(strings.Split(strings.Split(list[1], " and ")[0], ", ")) > 5 {
				t.Fatalf("want at most 5 file names, then a count, in parentheses:\n%s", out)
			}
			// The land's own log says who was in the folder when it was found damaged.
			lm := regexp.MustCompile(`\(log: ([^)]+)\)`).FindStringSubmatch(out)
			if lm == nil {
				t.Fatalf("the message names no folder log:\n%s", out)
			}
			if b, err := os.ReadFile(lm[1]); err != nil || !strings.Contains(string(b), "--- ls -la") || !strings.Contains(string(b), "--- processes with a working folder") {
				t.Fatalf("the folder log %s lacks the listings and the processes: %v\n%s", lm[1], err, b)
			}
			// Only the local checks run in the replay folder: no gh call is made from it,
			// whatever the timing (the folder may be gone or rebuilt meanwhile).
			cwds, _ := os.ReadFile(filepath.Join(f.fake, "cwds"))
			if !strings.Contains(string(cwds), "\n") || strings.Contains(string(cwds), filepath.Join("hug-land", "replay")) {
				t.Fatalf("gh was called from the replay folder (or never):\n%s", cwds)
			}
			if f.ranCount("shards-ran") != 1 {
				t.Fatalf("test-shards' checks ran %d times, want 1", f.ranCount("shards-ran"))
			}
			// After the land, endIdleRun cancels the never-started jobs: only a
			// cancel before test-shards' artifacts were fetched is the folder's.
			if c := f.calls(); strings.Contains(c[:strings.Index(c, "run download")], "run cancel") {
				t.Fatalf("the CI run was cancelled for the land's own folder:\n%s", c)
			}
		})
	}
}

// Check 2: the macOS command fails with the folder whole: refused as today,
// and run once.
func TestLandMacRedWithFolderWholeRunsOnce(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(`echo "--- FAIL: TestMacOnly (0.00s)"; exit 1`, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "TestMacOnly") || !strings.Contains(out, "fix the failure on the branch of "+id) {
		t.Fatalf("a red macOS run with the folder whole was not refused as before: exit %d\n%s", code, out)
	}
	if n := f.ranCount("mac-ran"); n != 1 {
		t.Fatalf("a real failure ran %d times, want 1 (never rerun)", n)
	}
	if strings.Contains(out, "rebuilt") || lostFiles.MatchString(out) {
		t.Fatalf("the land said its folder lost files, but it was whole:\n%s", out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
}

// Check 3: emptied again on the second run: the land stops, names the folder
// and its fix: is hug land again, never a change of the branch.
func TestLandEmptiedTwiceStopsNamingTheFolder(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(f.emptyReplay(false, "emptied"), shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 {
		t.Fatalf("a land whose folder was emptied twice landed:\n%s", out)
	}
	if n := f.ranCount("mac-ran"); n != 2 {
		t.Fatalf("the macOS command ran %d times, want 2 (once, then once again)", n)
	}
	if !strings.Contains(out, "emptied twice") || !strings.Contains(out, filepath.Join("hug-land", "replay")) {
		t.Fatalf("the stop does not say 'emptied twice' and name the folder:\n%s", out)
	}
	if !regexp.MustCompile(`(?m)^fix: hug land `+id+`\b`).MatchString(out) || strings.Contains(out, "branch of") {
		t.Fatalf("the fix: must be hug land %s again, not a change of the branch:\n%s", id, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
	if strings.Contains(f.calls(), "run cancel") {
		t.Fatalf("the CI run was cancelled for the land's own folder:\n%s", f.calls())
	}
}

// Crab's change 2: only CHANGED tracked files, none missing: rebuilt and run
// once more; failing again it is an ordinary failure naming the files the
// step changes, not 'hug land again' for ever.
func TestLandStepThatChangesATrackedFileIsJudgedOrdinary(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(`echo changed >> base.txt; echo "--- FAIL: TestRewrites (0.00s)"; exit 1`, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || f.mainSHA() != before {
		t.Fatalf("a failing step landed: exit %d\n%s", code, out)
	}
	if n := f.ranCount("mac-ran"); n != 2 {
		t.Fatalf("the macOS command ran %d times, want 2 (rebuilt once, run once more)", n)
	}
	if !strings.Contains(out, "fix the failure on the branch of "+id) || !strings.Contains(out, "base.txt") || strings.Contains(out, "emptied twice") {
		t.Fatalf("want an ordinary failure naming base.txt as changed by the step:\n%s", out)
	}
}

// Crab's change 3: test-shards' checks run in the folder too.
func TestLandEmptiedFolderUnderTheShardsCheckIsRebuilt(t *testing.T) {
	f := newLandFix(t, "")
	marker := filepath.Join(f.fake, "shards-emptied")
	f.macFix(macGreen, `if [ ! -e "`+marker+`" ]; then : > "`+marker+`"
find . -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} +
echo "sh: scripts/ci-local-shards: No such file or directory"; exit 127
fi
`+shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 || f.mainSHA() == before {
		t.Fatalf("a land whose folder was emptied under test-shards' checks did not land: exit %d\n%s", code, out)
	}
	if n := f.ranCount("shards-ran"); n != 2 {
		t.Fatalf("test-shards' command ran %d times, want 2", n)
	}
	if !lostFiles.MatchString(out) || strings.Contains(out, "fix the failure on the branch") {
		t.Fatalf("the land does not say what its folder lost, or blamed the branch:\n%s", out)
	}
}

// Crab's change 4: a green step is no evidence when its folder lost files by
// the end: go test ./... passes over packages that are gone.
func TestLandGreenStepOverAnEmptiedFolderRunsAgain(t *testing.T) {
	f := newLandFix(t, "")
	marker := filepath.Join(f.fake, "emptied")
	f.macFix(`if [ ! -e "`+marker+`" ]; then : > "`+marker+`"
find . -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} +
`+macGreen+`
exit 0
fi
`+macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if n := f.ranCount("mac-ran"); n != 2 {
		t.Fatalf("a green macOS run that left its folder emptied ran %d times, want 2:\n%s", n, out)
	}
	if !lostFiles.MatchString(out) || !strings.Contains(out, "passed") {
		t.Fatalf("the land does not say the green run was no evidence:\n%s", out)
	}
}

// Crab's change 5: the first run's log is kept beside the second's, and the
// folder log names it.
func TestLandEmptiedFolderKeepsTheFirstRunsLog(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(f.emptyReplay(true, "emptied"), shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	lm := regexp.MustCompile(`\(log: ([^)]+)\)`).FindStringSubmatch(out)
	if lm == nil {
		t.Fatalf("no folder log named:\n%s", out)
	}
	b, _ := os.ReadFile(lm[1])
	m := regexp.MustCompile(`first run's log: (\S+)`).FindStringSubmatch(string(b))
	if m == nil {
		t.Fatalf("the folder log does not name the first run's log:\n%s", b)
	}
	if first, err := os.ReadFile(m[1]); err != nil || !strings.Contains(string(first), "No such file or directory") {
		t.Fatalf("the first run's log %s is gone or lacks its output: %v\n%s", m[1], err, first)
	}
}
