package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 3qqbwm: on a Mac the local macOS run asks, before each shard, which one to
// run: the next whose GitHub job has not started a step and is not run here.
// A shard GitHub has started is left to GitHub, and its ran-/all- files come
// from the job's artifact shard-macos-K. Same proof as before, earlier.

// macJob is one GitHub job "test (macos K/3)" in a state: "queued" (no
// runner yet), "running" (a step going), "green" (finished, ran a step),
// "nomachine" (cancelled, ran no step: GitHub gave it no runner).
func macJob(k int, state string) string {
	name := `"test (macos ` + string(rune('0'+k)) + `/3)"`
	id := `"databaseId":` + string(rune('0'+k)) + `00`
	switch state {
	case "queued":
		return `{` + id + `,"name":` + name + `,"status":"queued","conclusion":"","steps":[]}`
	case "running":
		return `{` + id + `,"name":` + name + `,"status":"in_progress","conclusion":"","steps":[{"name":"Test","status":"in_progress","conclusion":""}]}`
	case "green":
		return `{` + id + `,"name":` + name + `,"status":"completed","conclusion":"success","steps":[{"name":"Test","status":"completed","conclusion":"success"}]}`
	case "timedout": // started a step, then GitHub ended it (the job's time limit)
		return `{` + id + `,"name":` + name + `,"status":"completed","conclusion":"timed_out","steps":[{"name":"Test","status":"completed","conclusion":"cancelled"}]}`
	case "nomachine":
		return `{` + id + `,"name":` + name + `,"status":"completed","conclusion":"cancelled","steps":[]}`
	}
	panic("macJob: unknown state " + state)
}

// macView is a CI run still open: ubuntu and windows green, test-shards
// waiting, and the three macOS jobs in the given states.
func macView(s1, s2, s3 string) string {
	return `{"status":"in_progress","conclusion":"","headSha":"@SHA@","jobs":[` +
		`{"databaseId":9002,"name":"test (ubuntu 1/3)","status":"completed","conclusion":"success","steps":[{"name":"Test","status":"completed","conclusion":"success"}]},` +
		`{"databaseId":9003,"name":"test (windows 1/3)","status":"completed","conclusion":"success","steps":[{"name":"Test","status":"completed","conclusion":"success"}]},` +
		macJob(1, s1) + `,` + macJob(2, s2) + `,` + macJob(3, s3) + `,` +
		`{"databaseId":9004,"name":"test-shards","status":"queued","conclusion":"","steps":[]}]}`
}

// The local command gets the shard number as its second argument, writes the
// files of that shard, and logs which shard it ran.
const macShardBody = `echo "$2" >> "FAKE/mac-shards"
echo "pkg a" > "$1/ran-macos-$2.txt"
if [ "$2" = 1 ]; then echo "pkg a" > "$1/all-macos.txt"; fi`

const shardsCheck3 = `for f in ran-ubuntu-1 all-ubuntu ran-windows-1 all-windows ran-macos-1 ran-macos-2 ran-macos-3 all-macos; do
  [ -s "$1/$f.txt" ] || { echo "FAIL missing $f.txt"; exit 1; }
done`

// macShards makes the fixture a Mac with three macOS shards.
func (f *landFix) macShards() {
	f.macFix(strings.ReplaceAll(macShardBody, "FAKE", f.fake), shardsCheck3)
}

// ghMacArtifact is the artifact of a macOS job that ran on GitHub.
func (f *landFix) ghMacArtifact(k int) {
	f.t.Helper()
	n := "shard-macos-" + string(rune('0'+k))
	if err := os.MkdirAll(filepath.Join(f.fake, "artifacts-gh", n), 0o755); err != nil {
		f.t.Fatal(err)
	}
	f.write(filepath.Join("artifacts-gh", n, "ran-macos-"+string(rune('0'+k))+".txt"), "pkg a\n")
	if k == 1 {
		f.write(filepath.Join("artifacts-gh", n, "all-macos.txt"), "pkg a\n")
	}
}

func (f *landFix) macShardsRun() string {
	b, _ := os.ReadFile(filepath.Join(f.fake, "mac-shards"))
	return strings.Join(strings.Fields(string(b)), ",")
}

// Check 1: shards 2 and 3 are green on GitHub, shard 1 is queued: the local
// command runs shard 1 only, and the land fetches the artifacts of 2 and 3.
func TestLandMacRunsOnlyTheShardGitHubHasNotStarted(t *testing.T) {
	f := newLandFix(t, "")
	f.macShards()
	f.ghMacArtifact(2)
	f.ghMacArtifact(3)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(macView("queued", "green", "green"))
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("shards 2, 3 green on GitHub and 1 run here did not land: exit %d\n%s", code, out)
	}
	if f.mainSHA() == before {
		t.Fatal("main did not move")
	}
	if got := f.macShardsRun(); got != "1" {
		t.Fatalf("the local macOS command ran shards %q, want only 1 (2 and 3 are green on GitHub)", got)
	}
	calls := f.calls()
	if !strings.Contains(calls, "-p shard-macos-2") || !strings.Contains(calls, "-p shard-macos-3") || strings.Contains(calls, "shard-macos-1") {
		t.Fatalf("want the artifacts of shards 2 and 3 downloaded and not of 1 (run here):\n%s", calls)
	}
}

// Check 2: a GitHub job that was cancelled with no step (no machine) gets its
// shard run here; the shards that ran on GitHub are left to it.
func TestLandMacShardThatGotNoMachineIsRunHere(t *testing.T) {
	f := newLandFix(t, "")
	f.macShards()
	f.ghMacArtifact(1)
	f.ghMacArtifact(3)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(macView("green", "nomachine", "green"))
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("a shard GitHub gave no machine, run here, did not land: exit %d\n%s", code, out)
	}
	if got := f.macShardsRun(); got != "2" {
		t.Fatalf("the local macOS command ran shards %q, want only 2", got)
	}
}

// Check 5: every macOS job runs on GitHub: nothing runs on this Mac, and the
// land waits until the last job has ended green, then fetches all three.
func TestLandMacRunsNothingWhenGitHubHasAllMachines(t *testing.T) {
	f := newLandFix(t, "")
	f.macShards()
	f.onWait = func(int) {} // no local run ends here: no round waits for it
	for k := 1; k <= 3; k++ {
		f.ghMacArtifact(k)
	}
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.write("view-call-1.json", macView("running", "green", "running"))
	f.write("view-call-2.json", macView("running", "green", "green"))
	f.setView(macView("green", "green", "green"))
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("a land whose macOS jobs all ran on GitHub did not land: exit %d\n%s", code, out)
	}
	if got := f.macShardsRun(); got != "" {
		t.Fatalf("the local macOS command ran shards %q, want none", got)
	}
	if f.ranCount("mac-ran") != 0 {
		t.Fatalf("the macOS command was started %d times, want 0", f.ranCount("mac-ran"))
	}
	calls := f.calls()
	for _, k := range []string{"1", "2", "3"} {
		if !strings.Contains(calls, "-p shard-macos-"+k) {
			t.Fatalf("shard %s ran on GitHub: its artifact must be downloaded:\n%s", k, calls)
		}
	}
}

// Check 4 (mutant): a shard green on GitHub whose artifact is missing stops
// the land: nothing proves its units ran.
func TestLandMacGreenShardWithoutItsArtifactDoesNotLand(t *testing.T) {
	f := newLandFix(t, "")
	f.macShards()
	f.ghMacArtifact(2) // shard 3 is green on GitHub, but has no artifact
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(macView("queued", "green", "green"))
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "could not be downloaded") || !strings.Contains(out, "fix: ") {
		t.Fatalf("a green GitHub shard without an artifact did not stop the land: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
	if f.ranCount("shards-ran") != 0 {
		t.Fatal("test-shards' checks ran without all macOS files")
	}
}

// Check 3: a land that stopped red and is started again on a new commit does
// not count a shard run on the older one: the macOS command runs again.
func TestLandMacShardGreenOnAnOlderCommitIsRunAgain(t *testing.T) {
	f := newLandFix(t, pretestLog("")) // the view turns red once macos and extras are recorded green
	f.macShards()
	f.ghMacArtifact(2)
	f.ghMacArtifact(3)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(macView("queued", "green", "green"))
	// Red from the moment the local shard is recorded green.
	f.write("view-after-greens.json", strings.Replace(macView("queued", "green", "green"), `{"databaseId":9002,"name":"test (ubuntu 1/3)","status":"completed","conclusion":"success"`, `{"databaseId":9002,"name":"test (ubuntu 1/3)","status":"completed","conclusion":"failure"`, 1))
	if code, out := f.land(id); code == 0 {
		t.Fatalf("the first land should stop on the red ubuntu job: exit %d\n%s", code, out)
	}
	if got := f.macShardsRun(); got != "1" {
		t.Fatalf("first land: shards run %q, want 1", got)
	}
	if err := os.Remove(filepath.Join(f.fake, "view-after-greens.json")); err != nil {
		t.Fatal(err)
	}
	f.moveMain("other.txt", "moved\n") // the replay now has another SHA
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("the second land, on a new commit, did not land: exit %d\n%s", code, out)
	}
	if got := f.macShardsRun(); got != "1,1" {
		t.Fatalf("shards run in both lands: %q, want 1,1 (the first run's shard is of an older commit)", got)
	}
}

// macViewEnded is a CI run that has ended red: no job got a machine, and
// test-shards failed for want of the shard files.
func macViewEnded(s1, s2, s3 string) string {
	return strings.Replace(strings.Replace(macView(s1, s2, s3), `"status":"in_progress","conclusion":""`, `"status":"completed","conclusion":"failure"`, 1),
		`{"databaseId":9004,"name":"test-shards","status":"queued","conclusion":"","steps":[]}`,
		`{"databaseId":9004,"name":"test-shards","status":"completed","conclusion":"failure","steps":[{"name":"Check","status":"completed","conclusion":"failure"}]}`, 1)
}

// A macOS job that ran a step on GitHub and then ended timed out is not
// waited for and not run here: the land stops and names the job.
func TestLandMacJobThatStartedAndTimedOutStopsTheLand(t *testing.T) {
	f := newLandFix(t, "")
	f.macShards()
	f.ghMacArtifact(1)
	f.ghMacArtifact(3)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(macView("green", "timedout", "green"))
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "test (macos 2/3)=timed_out") || !strings.Contains(out, "fix: ") {
		t.Fatalf("a macOS job that timed out after a step did not stop the land, naming it: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before {
		t.Fatal("main moved")
	}
	if got := f.macShardsRun(); got != "" {
		t.Fatalf("the local macOS command ran shards %q for a land that is red on GitHub", got)
	}
}

// The real case: GitHub gave no machine to any macOS job and the run has
// already ended. Every shard runs here, one after the other, and it lands.
func TestLandMacAllShardsRunHereWhenGitHubsRunEndedWithoutMachines(t *testing.T) {
	f := newLandFix(t, "")
	f.macShards()
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(macViewEnded("nomachine", "nomachine", "nomachine"))
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("three shards run here for a run that ended with no machines did not land: exit %d\n%s", code, out)
	}
	if f.mainSHA() == before {
		t.Fatal("main did not move")
	}
	if got := f.macShardsRun(); got != "1,2,3" {
		t.Fatalf("the local macOS command ran shards %q, want 1,2,3", got)
	}
}

// The question is asked again before each shard: all three are queued, and
// while shard 1 runs here GitHub starts shard 2 and ends it green. Shards 1
// and 3 run here; 2 comes from its artifact.
func TestLandMacAsksAgainBeforeEachShard(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(strings.ReplaceAll(macShardBody, "FAKE", f.fake)+`
if [ "$2" = 1 ]; then cp "`+f.fake+`/view-later.json" "`+f.fake+`/view.json"; fi`, shardsCheck3)
	f.ghMacArtifact(2)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.write("view-later.json", macView("queued", "green", "queued"))
	f.setView(macView("queued", "queued", "queued"))
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if got := f.macShardsRun(); got != "1,3" {
		t.Fatalf("the local macOS command ran shards %q, want 1,3 (GitHub took 2 while 1 ran here)", got)
	}
	if !strings.Contains(f.calls(), "-p shard-macos-2") {
		t.Fatalf("shard 2 ran on GitHub: its artifact must be downloaded:\n%s", f.calls())
	}
}
