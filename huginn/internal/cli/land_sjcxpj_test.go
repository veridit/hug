package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// sjcxpj: on a Mac the land pushes ci/ID-land first and runs the local checks
// beside GitHub's run: the macOS run covers every package, so scripts/pretest
// runs only its extra parts (--extras), once. A red local check cancels the CI
// run. What was green on a commit is recorded by SHA; a resumed land reruns
// only what has no green record.

// ciSeen is a shell word: how many ci/ refs origin has at that moment.
const ciSeen = `$(git ls-remote origin 'refs/heads/ci/*' | wc -l | tr -d ' ')`

// pretestLog is a scripts/pretest body that logs its arguments and the ci/
// refs origin had when it started, to the repository's common dir. It names
// --extras, so the land knows it can be asked for that part only.
func pretestLog(extra string) string {
	return `# supports --extras
echo "args=[$*] ci=` + ciSeen + `" >> "$(git rev-parse --path-format=absolute --git-common-dir)/pretest-calls.log"
` + extra
}

func (f *landFix) pretestCalls() []string {
	b, _ := os.ReadFile(filepath.Join(f.a.Cwd, ".git", "pretest-calls.log"))
	return strings.Fields(strings.ReplaceAll(string(b), "\n", " \n"))
}

func (f *landFix) pretestLines() []string {
	b, _ := os.ReadFile(filepath.Join(f.a.Cwd, ".git", "pretest-calls.log"))
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

// Check 1: ci/ID-land is on origin before either local check starts, and the
// pretest's Go part (the macOS run's work) does not run a second time.
func TestLandMacPushesCIBeforeLocalChecksAndRunsNoPackageTwice(t *testing.T) {
	f := newLandFix(t, pretestLog(""))
	f.macFix(`echo "ci=`+ciSeen+`" > "`+f.fake+`/mac-ci"
`+macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if got := strings.TrimSpace(mustRead(t, filepath.Join(f.fake, "mac-ci"))); got != "ci=1" {
		t.Fatalf("the macOS run started with %s, want ci=1: ci/%s-land must be pushed before it starts", got, id)
	}
	lines := f.pretestLines()
	if len(lines) != 1 || lines[0] != "args=[--extras] ci=1" {
		t.Fatalf("scripts/pretest ran %q, want once, as 'args=[--extras] ci=1': after the push, and without the Go packages the macOS run covers", lines)
	}
}

// land.pretest set by a project: run whole, as today, but beside the CI run.
func TestLandMacBoardPretestRunsWholeBesideCI(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	f.boardPretest(`echo "args=[$*] ci=` + ciSeen + `" >> "$(git rev-parse --path-format=absolute --git-common-dir)/pretest-calls.log"`)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	if code, out := f.land(id); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if lines := f.pretestLines(); len(lines) != 1 || lines[0] != "args=[] ci=1" {
		t.Fatalf("land.pretest ran %q, want once, whole, with ci/ pushed: 'args=[] ci=1'", lines)
	}
}

// A scripts/pretest that does not name --extras is run whole, beside CI.
func TestLandMacPretestWithoutExtrasFlagRunsWhole(t *testing.T) {
	f := newLandFix(t, `echo "args=[$*] ci=`+ciSeen+`" >> "$(git rev-parse --path-format=absolute --git-common-dir)/pretest-calls.log"`)
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	if code, out := f.land(id); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if lines := f.pretestLines(); len(lines) != 1 || lines[0] != "args=[] ci=1" {
		t.Fatalf("a pretest that cannot do --extras ran %q, want once, whole, beside CI: 'args=[] ci=1'", lines)
	}
}

// Where the macOS run is not used the order stays: pretest whole, then push.
func TestLandNotMacPretestRunsWholeBeforeThePush(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, pretestLog(""))
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	if code, out := f.land(id); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if lines := f.pretestLines(); len(lines) != 1 || lines[0] != "args=[] ci=0" {
		t.Fatalf("on Linux scripts/pretest ran %q, want once, whole, before the push: 'args=[] ci=0'", lines)
	}
}

// Check 2: a red macOS run cancels the CI run, names the task, the step and
// its log; main is unchanged.
func TestLandMacRedLocalRunCancelsTheCIRun(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(`echo "--- FAIL: TestMacOnly (0.00s)"; echo "FAIL"; exit 1`, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, id+" not landed") || !strings.Contains(out, "TestMacOnly") {
		t.Fatalf("a red macOS run did not stop the land naming the task and the test: exit %d\n%s", code, out)
	}
	if !strings.Contains(f.calls(), "run cancel 701") {
		t.Fatalf("the CI run 701 was not cancelled after a red local run:\n%s", f.calls())
	}
	if !strings.Contains(out, "cancelled CI run 701") {
		t.Fatalf("the land does not say it cancelled run 701:\n%s", out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved on a red local run")
	}
}

func TestLandMacRedPretestExtrasCancelsTheCIRunAndNamesStepAndLog(t *testing.T) {
	f := newLandFix(t, pretestLog(`case "$*" in *--extras*) echo "FAIL scripts/test-land.sh"; exit 1;; esac`))
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, id+" not landed") || !strings.Contains(out, "FAIL scripts/test-land.sh") {
		t.Fatalf("a red pretest --extras did not stop the land naming the task and the failure: exit %d\n%s", code, out)
	}
	if !strings.Contains(f.calls(), "run cancel 701") {
		t.Fatalf("the CI run 701 was not cancelled:\n%s", f.calls())
	}
	m := regexp.MustCompile(`the pretest log: ([^) \n]+)\)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("the fix: line names no pretest log:\n%s", out)
	}
	if b, err := os.ReadFile(m[1]); err != nil || !strings.Contains(string(b), "FAIL scripts/test-land.sh") {
		t.Fatalf("the log %s is gone or lacks the failure: %v\n%s", m[1], err, b)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
}

// redWhile is a pretest body that fails --extras while the file pretest-red
// exists in the repository's common dir (the test removes it).
const redWhile = `[ -f "$(git rev-parse --path-format=absolute --git-common-dir)/pretest-red" ] && { echo "FAIL scripts/test-land.sh"; exit 1; }; exit 0`

// The trap (6rb08b): with the push first, a recorded CI run no longer means
// 'pretest ok'. A land that stopped on a red pretest --extras, run again on
// the same tips, resumes the recorded run and reruns what was red.
func TestLandMacResumeRerunsAPretestThatWasRed(t *testing.T) {
	f := newLandFix(t, pretestLog(redWhile))
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	red := filepath.Join(f.a.Cwd, ".git", "pretest-red")
	if err := os.WriteFile(red, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "FAIL scripts/test-land.sh") {
		t.Fatalf("the first land should stop on the red pretest: exit %d\n%s", code, out)
	}
	if err := os.Remove(red); err != nil {
		t.Fatal(err)
	}
	code, out := f.land(id)
	if code != 0 || !strings.Contains(out, "CI run 702 on ") {
		t.Fatalf("the second land did not start run 702 and land: exit %d\n%s", code, out)
	}
	if lines := f.pretestLines(); len(lines) != 2 {
		t.Fatalf("scripts/pretest ran %d times (%q), want 2: the red run has no green record, so the resumed land runs it again", len(lines), lines)
	}
}

// And the other way: what has a green record on the commit is not run again.
// The first land ends red on GitHub's side after both local checks were
// green; the second reads the same commit's run, runs nothing here but
// test-shards' checks, over the saved macOS files.
func TestLandMacResumeSkipsWhatIsGreen(t *testing.T) {
	f := newLandFix(t, pretestLog(""))
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	// Red from the moment both local greens are recorded: the read after the
	// local checks, however many rounds the land made before it (sbbwt5).
	f.write("view-after-greens.json", viewMacRanRed)
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "read again after the macOS tests") {
		t.Fatalf("the first land should stop on GitHub's red macOS job: exit %d\n%s", code, out)
	}
	n := notesOf(t, f.a, id)
	for _, key := range []string{" macos", " extras"} {
		if !regexp.MustCompile(`step: local green [0-9a-f]{40}` + key).MatchString(n) {
			t.Fatalf("the notes lack 'step: local green SHA%s':\n%s", key, n)
		}
	}
	if err := os.Remove(filepath.Join(f.fake, "view-after-greens.json")); err != nil {
		t.Fatal(err)
	}
	code, out := f.land(id)
	if code != 0 || !strings.Contains(out, "resuming CI run 701") {
		t.Fatalf("the second land did not resume run 701 and land: exit %d\n%s", code, out)
	}
	if f.ranCount("mac-ran") != 1 || len(f.pretestLines()) != 1 {
		t.Fatalf("macOS command ran %d times, pretest %d: a green record on the commit means it is not run again", f.ranCount("mac-ran"), len(f.pretestLines()))
	}
	if f.ranCount("shards-ran") != 1 {
		t.Fatalf("test-shards' checks ran %d times, want 1 (over the saved macOS files)", f.ranCount("shards-ran"))
	}
}

// The local checks start at 20% idle or after 3 minutes (30 s waits).
func TestLandMacBusyCPUWaitsThreeMinutesThenStarts(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	f.a.LandIdle = func() (float64, error) { return 5, nil }
	f.onWait = nil // the first looks are the idle waits, before the macOS run exists
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	code, out := f.land(id)
	if code != 0 || !strings.Contains(out, "CPU 5.0% idle") || !strings.Contains(out, "running anyway") {
		t.Fatalf("a busy CPU did not wait and then run anyway: exit %d\n%s", code, out)
	}
	if got := count(out, "waiting ("); got != 6 {
		t.Fatalf("%d idle waits, want 6 of 30 s (3 minutes):\n%s", got, out)
	}
}

// GitHub's run green does not excuse the pretest part: it has not been run
// anywhere else.
func TestLandMacGreenGitHubStillWaitsForAGreenPretest(t *testing.T) {
	f := newLandFix(t, pretestLog(`echo "FAIL scripts/test-land.sh"; exit 1`))
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	before := f.mainSHA() // the view stays viewGreen: every job green on GitHub
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "FAIL scripts/test-land.sh") || f.mainSHA() != before {
		t.Fatalf("a red pretest --extras landed on a green GitHub run: exit %d\n%s", code, out)
	}
}

// A land that cancelled its own CI run (a red local check) is not resumed
// from that run: it reads as cancelled, so as red. Run again on the same
// tips, the land replays, pushes and gets a new run (nc3z5e: a local run can
// fail for no fault of the branch, and hug land again is the answer).
func TestLandMacAfterItCancelledItsRunTheNextLandStartsANewOne(t *testing.T) {
	f := newLandFix(t, pretestLog(redWhile))
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	red := filepath.Join(f.a.Cwd, ".git", "pretest-red")
	if err := os.WriteFile(red, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "CI run 701 cancelled") {
		t.Fatalf("the first land should stop on the red pretest and cancel run 701: exit %d\n%s", code, out)
	}
	if err := os.Remove(red); err != nil {
		t.Fatal(err)
	}
	code, out := f.land(id)
	if code != 0 || strings.Contains(out, "resuming CI run 701") || !strings.Contains(out, "CI run 702 on ") {
		t.Fatalf("the second land resumed the cancelled run 701 instead of starting run 702: exit %d\n%s", code, out)
	}
}

// When the cancel itself failed, run N still goes on and may be resumed.
func TestLandMacCancelThatFailedLeavesTheRunResumable(t *testing.T) {
	f := newLandFix(t, pretestLog(redWhile))
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	f.cancelFails()
	f.write("cancelfail", "1")
	red := filepath.Join(f.a.Cwd, ".git", "pretest-red")
	if err := os.WriteFile(red, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out := f.land(id); code == 0 || !strings.Contains(out, "could not cancel CI run 701") {
		t.Fatalf("the first land should stop on the red pretest, its cancel failing: exit %d\n%s", code, out)
	}
	if err := os.Remove(red); err != nil {
		t.Fatal(err)
	}
	f.write("cancelfail", "0")
	if code, out := f.land(id); code != 0 || !strings.Contains(out, "resuming CI run 701") {
		t.Fatalf("a run whose cancel failed was not resumed: exit %d\n%s", code, out)
	}
}

// cancelFails wraps gh: 'run cancel' fails while the file cancelfail holds 1.
func (f *landFix) cancelFails() {
	t := f.t
	wrap := filepath.Join(f.root, "bin3", "gh")
	script := "#!/bin/sh\nif [ \"$1 $2\" = \"run cancel\" ] && [ \"$(cat '" + f.fake + "/cancelfail' 2>/dev/null)\" = 1 ]; then echo 'HTTP 500' >&2; exit 1; fi\nexec \"" + f.a.GH + "\" \"$@\"\n"
	if err := os.MkdirAll(filepath.Dir(wrap), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wrap, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	f.a.GH = wrap
}
