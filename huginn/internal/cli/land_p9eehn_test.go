package cli

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// p9eehn: hug land ID ID [...] lands the tasks together: one replay chain
// (one 'Land ID on main (ID)' commit each), one pretest, one ci/ push, one CI
// run, one push to main. A conflict or a red test names the task(s) and
// lands nothing. Against the fake gh of land_tcarja_test.go.

// countingPretest is a scripts/pretest body that logs each run to a file
// outside the repository, and fails when a file named fail-on exists in the
// replay (a 'red test').
func (f *landFix) countingPretest(failOn string) string {
	log := filepath.Join(f.root, "pretest.log")
	body := `echo run >> "` + log + `"`
	if failOn != "" {
		body += "\n" + `if [ -f "` + failOn + `" ]; then echo "FAIL TestBatch (` + failOn + ` present)"; exit 1; fi`
	}
	return body
}

// boardPretest sets land.pretest in hug.toml on the board.
func (f *landFix) boardPretest(cmd string) {
	f.t.Helper()
	body := "[land]\npretest = " + strconv.Quote(cmd) + "\n"
	if err := os.WriteFile(filepath.Join(f.a.Cwd, ".hug", "tasks", "hug.toml"), []byte(body), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *landFix) pretestRuns() int {
	b, _ := os.ReadFile(filepath.Join(f.root, "pretest.log"))
	return strings.Count(string(b), "run\n")
}

// Check 1: two approved tasks land with one pretest, one ci/ ref, one CI
// run, and one land commit each, in the order given.
func TestLandBatchOneRunOneCommitEach(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	x, tipX := f.task("First", "x.txt", "x\n")
	y, tipY := f.task("Second", "y.txt", "y\n")
	// The pretest is on the board's land.pretest so it need not be on main.
	f.boardPretest(f.countingPretest(""))
	before := f.mainSHA()
	code, out := f.land(x, y)
	if code != 0 {
		t.Fatalf("land %s %s: exit %d\n%s", x, y, code, out)
	}
	after := f.mainSHA()
	if got := lgit(t, f.origin, "log", "--first-parent", "--format=%s", before+".."+after); got != "Land "+y+" on main ("+y+")\nLand "+x+" on main ("+x+")" {
		t.Fatalf("first-parent history since the old main:\n%s\nwant one 'Land ID on main (ID)' commit per task, newest first", got)
	}
	landX := lgit(t, f.origin, "rev-parse", after+"^1")
	if got := lgit(t, f.origin, "rev-parse", landX+"^1", landX+"^2", after+"^2"); got != before+"\n"+tipX+"\n"+tipY {
		t.Fatalf("parents: land %s is a merge of the old main and %s, land %s a merge of it and %s; got\n%s", x, tipX, y, tipY, got)
	}
	if n := len(strings.Fields(mustRead(t, filepath.Join(f.fake, "shas")))); n != 1 {
		t.Fatalf("CI was asked about %d SHAs, want 1 (one run for the batch)", n)
	}
	if n := f.pretestRuns(); n != 1 {
		t.Fatalf("pretest ran %d times, want 1", n)
	}
	// The land's ci/ branch is removed once main has it (qv0wy1): count the pushes.
	if n := strings.Count(out, "pushed "); n != 1 {
		t.Fatalf("%d ci/ refs pushed, want 1:\n%s", n, out)
	}
	for id, sha := range map[string]string{x: landX, y: after} {
		if want := "on main " + sha + " (CI RUN 701 3/3)"; !strings.Contains(notesOf(t, f.a, id), want) {
			t.Fatalf("notes of %s lack %q:\n%s", id, want, notesOf(t, f.a, id))
		}
	}
}

// Check 2: a conflict in the second task of a batch names that task, and
// nothing is pushed: not the first task's replay, not main.
func TestLandBatchConflictNamesTheTaskAndLandsNothing(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	x, _ := f.task("First", "x.txt", "x\n")
	y, _ := f.task("Edits base", "base.txt", "branch\n")
	f.moveMain("base.txt", "main\n")
	before := f.mainSHA()
	code, out := f.land(x, y)
	if code == 0 || !strings.Contains(out, y+" not landed") || !strings.Contains(out, "conflict in base.txt") || !strings.Contains(out, "fix: ") {
		t.Fatalf("a conflict in %s was not reported naming it: exit %d\n%s", y, code, out)
	}
	if f.mainSHA() != before || f.ciRefs() != "" {
		t.Fatalf("a conflicting batch pushed something: main %s, ci %q", f.mainSHA(), f.ciRefs())
	}
	if strings.Contains(f.calls(), "run ") {
		t.Fatalf("CI was asked about after a conflict:\n%s", f.calls())
	}
	if n := notesOf(t, f.a, y); !strings.Contains(n, "conflict in base.txt") {
		t.Fatalf("note of %s lacks the conflict:\n%s", y, n)
	}
	if n := notesOf(t, f.a, x); !strings.Contains(n, "not landed") || !strings.Contains(n, y) {
		t.Fatalf("note of %s does not say the batch stopped at %s:\n%s", x, y, n)
	}
}

// Check 2: a red pretest on the batch names every task in it and pushes
// nothing; a red CI run names them too, and main is unchanged.
func TestLandBatchRedPretestNamesTheTasksAndLandsNothing(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	x, _ := f.task("First", "x.txt", "x\n")
	y, _ := f.task("Second", "y.txt", "y\n")
	f.boardPretest("test ! -f y.txt || { echo 'FAIL TestY'; exit 1; }")
	before := f.mainSHA()
	code, out := f.land(x, y)
	if code == 0 || !strings.Contains(out, "FAIL TestY") || !strings.Contains(out, x+" not landed: batch "+x+", "+y+": ") {
		t.Fatalf("a red pretest did not stop the batch naming both tasks: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before || f.ciRefs() != "" {
		t.Fatalf("a red pretest pushed something: main %s, ci %q", f.mainSHA(), f.ciRefs())
	}
	for _, id := range []string{x, y} {
		if n := notesOf(t, f.a, id); !strings.Contains(n, "FAIL TestY") {
			t.Fatalf("note of %s lacks the failure:\n%s", id, n)
		}
	}
}

func TestLandBatchRedCINamesTheTasksAndLandsNothing(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	x, _ := f.task("First", "x.txt", "x\n")
	y, _ := f.task("Second", "y.txt", "y\n")
	f.setView(viewRed)
	before := f.mainSHA()
	code, out := f.land(x, y)
	if code == 0 || !strings.Contains(out, "test (ubuntu)") || !strings.Contains(out, x+" not landed: batch "+x+", "+y+": ") {
		t.Fatalf("a red run did not stop the batch naming both tasks: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved on a red run")
	}
	if strings.Contains(f.calls(), "rerun") {
		t.Fatalf("gh was asked to rerun:\n%s", f.calls())
	}
}

// Check 3: on a Mac, macOS jobs GitHub never started are run here, and a
// green local run lands the batch while GitHub's run is still open.

const viewMacQueued = `{"status":"in_progress","conclusion":"","headSha":"@SHA@","jobs":[` +
	`{"databaseId":9000,"name":"lint","status":"completed","conclusion":"success","steps":[{"name":"Run lint","status":"completed","conclusion":"success"}]},` +
	`{"databaseId":9002,"name":"test (ubuntu 1/3)","status":"completed","conclusion":"success","steps":[{"name":"Test","status":"completed","conclusion":"success"}]},` +
	`{"databaseId":9003,"name":"test (windows 1/3)","status":"completed","conclusion":"success","steps":[{"name":"Test","status":"completed","conclusion":"success"}]},` +
	`{"databaseId":9001,"name":"test (macos 1/3)","status":"queued","conclusion":"","steps":[]},` +
	`{"databaseId":9004,"name":"test-shards","status":"queued","conclusion":"","steps":[]}]}`

// viewMacRanRed: the macOS shard ran a step on GitHub and failed.
const viewMacRanRed = `{"status":"in_progress","conclusion":"","headSha":"@SHA@","jobs":[` +
	`{"databaseId":9002,"name":"test (ubuntu 1/3)","status":"completed","conclusion":"success","steps":[{"name":"Test","status":"completed","conclusion":"success"}]},` +
	`{"databaseId":9001,"name":"test (macos 1/3)","status":"completed","conclusion":"failure","steps":[{"name":"Test","status":"completed","conclusion":"failure"}]},` +
	`{"databaseId":9004,"name":"test-shards","status":"queued","conclusion":"","steps":[]}]}`

// macFix makes the fixture a Mac: the land believes it is darwin, the macOS
// shards' command and test-shards' command are scripts of its own that log
// each run to fake/ and write what the real ones write. mac and shards are
// their bodies; $1 is the directory of the ran-/all- files.
func (f *landFix) macFix(mac, shards string) {
	t := f.t
	f.fakeCaffeinate()
	f.a.LandOS = "darwin"
	// sbbwt5: the land reads GitHub's run each round while the local run
	// works. A round that finds the local run still going waits here for its
	// end (the macOS command's EXIT trap writes the fifo), so the number of
	// rounds never depends on how fast the machine is. A test that holds the
	// run sets its own onWait.
	fifo := filepath.Join(f.root, "mac-done.fifo")
	if err := exec.Command("mkfifo", fifo).Run(); err != nil {
		t.Skipf("no mkfifo: %v", err)
	}
	// The test holds the fifo open read-write, so the trap's write never
	// blocks and its byte waits in the pipe until a round asks for it.
	hold, err := os.OpenFile(fifo, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { hold.Close() })
	ended := false
	f.onWait = func(n int) {
		if ended {
			return
		}
		// 3qqbwm: the macOS command starts when the land has read a run with
		// jobs; a round that read none (f.pending) has nothing to wait for.
		if b, _ := os.ReadFile(filepath.Join(f.fake, "viewcalls")); len(b) == 0 {
			return
		}
		ended = true
		var one [1]byte
		if _, err := hold.Read(one[:]); err != nil {
			t.Fatal(err)
		}
	}
	script := func(name, body string) string {
		p := filepath.Join(f.root, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	f.a.LandMacCommand = script("mac.sh", `trap 'echo done > "`+fifo+`"' EXIT
echo "$PWD" >> "`+f.fake+`/mac-ran"
`+mac)
	f.a.LandShardsCommand = script("shards.sh", `echo "$PWD" >> "`+f.fake+`/shards-ran"
`+shards)
	if err := os.MkdirAll(filepath.Join(f.fake, "artifacts"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.write("artifacts/ran-ubuntu-1.txt", "pkg a\n")
	f.write("artifacts/all-ubuntu.txt", "pkg a\n")
	f.write("artifacts/ran-windows-1.txt", "pkg a\n")
	f.write("artifacts/all-windows.txt", "pkg a\n")
}

const macGreen = `echo "pkg a" > "$1/ran-macos-1.txt"; echo "pkg a" > "$1/all-macos.txt"`
const shardsCheck = `for f in ran-ubuntu-1 all-ubuntu ran-windows-1 all-windows ran-macos-1 all-macos; do
  [ -s "$1/$f.txt" ] || { echo "FAIL missing $f.txt"; exit 1; }
done`

func (f *landFix) ranCount(name string) int {
	b, _ := os.ReadFile(filepath.Join(f.fake, name))
	return len(strings.Fields(string(b)))
}

func TestLandMacJobsNeverStartedLocalGreenLands(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	f.pending(701, 2) // two looks at a run with no job known yet: waits, lands nothing
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("a green local macOS run with GitHub's macOS jobs queued did not land: exit %d\n%s", code, out)
	}
	if f.mainSHA() == before {
		t.Fatal("main did not move")
	}
	if f.ranCount("mac-ran") != 1 || f.ranCount("shards-ran") != 1 {
		t.Fatalf("the macOS command ran %d times and test-shards' command %d, want 1 each", f.ranCount("mac-ran"), f.ranCount("shards-ran"))
	}
	if !strings.Contains(f.calls(), "run download 701") || strings.Contains(f.calls(), "rerun") {
		t.Fatalf("want the ubuntu and windows artifacts downloaded and no rerun:\n%s", f.calls())
	}
	host, _ := os.Hostname()
	if n := notesOf(t, f.a, id); !strings.Contains(n, "macOS tests ran on "+host) || !strings.Contains(n, "on main "+f.mainSHA()) {
		t.Fatalf("the land note does not say where the macOS tests ran (check 4):\n%s", n)
	}
}

func TestLandMacLocalRedDoesNotLand(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(`echo "--- FAIL: TestMacOnly (0.00s)"; echo "FAIL"; exit 1`, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "FAIL TestMacOnly") && !strings.Contains(out, "--- FAIL: TestMacOnly") || !strings.Contains(out, "fix: ") {
		t.Fatalf("a red local macOS run did not stop the land naming the failure: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved on a red local macOS run")
	}
	if f.ranCount("shards-ran") != 0 {
		t.Fatal("test-shards' checks ran after the macOS tests failed")
	}
	// The log the fix: line names lives after the land ended (crab's amend 2).
	m := regexp.MustCompile(`the macOS log: ([^) \n]+)\)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("the fix: line names no macOS log:\n%s", out)
	}
	if b, err := os.ReadFile(m[1]); err != nil || !strings.Contains(string(b), "TestMacOnly") {
		t.Fatalf("the log %s named in the fix: line is gone or lacks the failure after the land ended: %v\n%s", m[1], err, b)
	}
}

func TestLandMacJobThatRanOnGitHubAndFailedDoesNotLand(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck) // local green: GitHub's real failure still stops it
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacRanRed)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "test (macos 1/3)=failure") || !strings.Contains(out, "it ran on GitHub") {
		t.Fatalf("a macOS job that ran on GitHub and failed did not stop the land: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
}

func TestLandMissingShardArtifactDoesNotLand(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	if err := os.Remove(filepath.Join(f.fake, "artifacts", "ran-windows-1.txt")); err != nil {
		t.Fatal(err)
	}
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "FAIL missing ran-windows-1.txt") || !strings.Contains(out, "test-shards' checks failed") {
		t.Fatalf("a missing windows artifact did not stop the land: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
}

// A non-macOS job that failed stops it, whatever the local run says.
func TestLandMacOtherRedJobDoesNotLand(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(strings.Replace(viewMacQueued, `"name":"test (windows 1/3)","status":"completed","conclusion":"success"`, `"name":"test (windows 1/3)","status":"completed","conclusion":"failure"`, 1))
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "test (windows 1/3)=failure") {
		t.Fatalf("a red windows job did not stop the land: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
}

// Resume works for a batch: a land that stopped while CI ran is run again for
// the same tasks and re-reads the recorded run: no new replay, no new push,
// no new run list; main gets the very commits that were tested.
func TestLandBatchResumesTheRecordedRun(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	x, _ := f.task("First", "x.txt", "x\n")
	y, _ := f.task("Second", "y.txt", "y\n")
	f.clock()
	f.ghWrapper()
	f.failViews(100000, "error connecting to api.github.com")
	before := f.mainSHA()
	if code, out := f.land(x, y); code == 0 || !strings.Contains(out, "error connecting to api.github.com") {
		t.Fatalf("the first land should stop on gh not connecting: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved on the stopped land")
	}
	tested := lgit(t, f.origin, "rev-parse", "refs/heads/ci/"+x+"-"+y+"-land")
	f.write("viewfail", "0")
	code, out := f.land(x, y)
	if code != 0 || !strings.Contains(out, "resuming CI run 701") {
		t.Fatalf("the second land did not resume run 701: exit %d\n%s", code, out)
	}
	if f.mainSHA() != tested {
		t.Fatalf("main is %s, want the commit that was tested, %s", f.mainSHA(), tested)
	}
	if n := len(strings.Fields(mustRead(t, filepath.Join(f.fake, "shas")))); n != 1 {
		t.Fatalf("CI was asked about %d SHAs, want 1: a resumed batch looks the run up again", n)
	}
	if got := lgit(t, f.origin, "log", "--first-parent", "--format=%s", before+".."+tested); got != "Land "+y+" on main ("+y+")\nLand "+x+" on main ("+x+")" {
		t.Fatalf("history:\n%s", got)
	}
}

// A run on another SHA is not the land's run, on a Mac too.
func TestLandMacRunOfAnotherShaIsRefused(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(strings.ReplaceAll(viewMacQueued, "@SHA@", "0000000000000000000000000000000000000000"))
	before := f.mainSHA()
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "0000000") {
		t.Fatalf("a run on another SHA landed: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
}

// Crab's amend 4: GitHub's run was read before the local macOS run ended. A
// macOS job that was queued then and has run and failed since stops the land
// (sbbwt5: at the next round's read; the read after the local run's end stays as a guard).
func TestLandMacRereadsTheRunAfterTheLocalRun(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	f.write("view-call-2.json", viewMacRanRed) // the read after the local run
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "test (macos 1/3)=failure") {
		t.Fatalf("a macOS job that failed on GitHub while the local run went did not stop the land: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
	if f.ranCount("shards-ran") != 0 {
		t.Fatal("test-shards' checks ran on a run that had failed")
	}
}

// Crab's amend 3: a land that stops early ends the whole process group of the
// local run, not only its first process. The macOS command starts a child that
// holds a fifo open; the fifo reaches EOF only when the child is dead.
func TestLandStopEndsTheWholeLocalRun(t *testing.T) {
	f := newLandFix(t, "")
	fifo := filepath.Join(f.root, "child.fifo")
	if err := exec.Command("mkfifo", fifo).Run(); err != nil {
		t.Skipf("no mkfifo: %v", err)
	}
	// The local run is still going while GitHub's windows job fails.
	f.macFix(`sleep 3600 > "`+fifo+`" &
wait`, shardsCheck)
	var reader *os.File
	f.onWait = func(n int) {
		if n == 1 {
			// Blocks until the child has opened the fifo: it is running.
			r, err := os.Open(fifo)
			if err != nil {
				t.Fatal(err)
			}
			reader = r
			f.setView(strings.Replace(viewMacQueued, `"name":"test (windows 1/3)","status":"completed","conclusion":"success"`, `"name":"test (windows 1/3)","status":"completed","conclusion":"failure"`, 1))
		}
	}
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.write("view.json", strings.Replace(viewMacQueued, `"name":"test (windows 1/3)","status":"completed","conclusion":"success"`, `"name":"test (windows 1/3)","status":"in_progress","conclusion":""`, 1))
	code, out := f.land(id)
	if code == 0 || reader == nil {
		t.Fatalf("the land should stop on the red windows job: exit %d\n%s", code, out)
	}
	defer reader.Close()
	// EOF: every holder of the fifo is gone. Never reached when the child lives
	// (the test then hangs until go test's timeout: that is the failure).
	if _, err := io.ReadAll(reader); err != nil {
		t.Fatal(err)
	}
}
