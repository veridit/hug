package cli

import (
	"strings"
	"testing"
)

// mgph0a: after a land whose macOS tests ran here and main has moved, the CI
// run's macOS jobs that never started are cancelled: nobody needs them and
// runners are scarce. Never when one has run a step, and never a run GitHub
// finished itself. It is one line, never a note 'step: cancelled CI run' (that
// is a red land, sjcxpj), and a failed cancel does not fail the land.

const macStarted = `{"databaseId":9001,"name":"test (macos 1/3)","status":"in_progress","conclusion":"","steps":[{"name":"Set up job","status":"completed","conclusion":"success"}]}`
const macQueued = `{"databaseId":9001,"name":"test (macos 1/3)","status":"queued","conclusion":"","steps":[]}`

func TestLandMacCancelsTheRunWhoseMacJobsNeverStartedAfterMainMoved(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 || f.mainSHA() == before {
		t.Fatalf("the land did not land: exit %d\n%s", code, out)
	}
	if !strings.Contains(f.calls(), "run cancel 701") {
		t.Fatalf("the CI run 701, whose macOS job never started, was not cancelled after main moved:\n%s", f.calls())
	}
	n := 0
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "macOS jobs never started") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("want one line saying run 701's macOS jobs never started, got %d:\n%s", n, out)
	}
	if notes := notesOf(t, f.a, id); strings.Contains(notes, "step: cancelled CI run") {
		t.Fatalf("a land that went through wrote 'step: cancelled CI run' (that means a red land):\n%s", notes)
	}
}

func TestLandMacLeavesTheRunAloneWhenAMacJobStartedOrGitHubRanEverything(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	f.onWait = func(int) {} // 3qqbwm: the macOS job runs on GitHub, nothing runs here to wait for
	f.ghMacArtifact(1)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	// The macOS job has started a step on GitHub: it is left to GitHub (the
	// first look), and ends green at the next.
	if !strings.Contains(viewMacQueued, macQueued) {
		t.Fatal("the fixture's macOS job is not the one this test replaces")
	}
	f.write("view-call-1.json", strings.Replace(viewMacQueued, macQueued, macStarted, 1))
	f.setView(strings.Replace(viewMacQueued, macQueued, macJob(1, "green"), 1))
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 || f.mainSHA() == before {
		t.Fatalf("the land did not land: exit %d\n%s", code, out)
	}
	if strings.Contains(f.calls(), "run cancel") || strings.Contains(out, "never started") {
		t.Fatalf("a run with a macOS job that ran a step was cancelled:\n%s\n%s", f.calls(), out)
	}
}

func TestLandMacACancelThatFailsDoesNotFailTheLand(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	f.write("cancel-fail", "")
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 || f.mainSHA() == before {
		t.Fatalf("a failed cancel stopped the land: exit %d\n%s", code, out)
	}
	if !strings.Contains(out, "could not cancel CI run 701") {
		t.Fatalf("the failed cancel is not said:\n%s", out)
	}
}

// The guard that no other job is going: the run is read once more after
// main moved (the last look at it), and a job that started since leaves it alone.
func TestLandMacLeavesTheRunAloneWhenAnotherJobIsStillGoing(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	// Served once main has moved: the look endIdleRun makes. No count of looks.
	f.write("view-after-main.json", strings.Replace(viewMacQueued, `"name":"test (windows 1/3)","status":"completed","conclusion":"success"`, `"name":"test (windows 1/3)","status":"in_progress","conclusion":""`, 1))
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 || f.mainSHA() == before {
		t.Fatalf("the land did not land: exit %d\n%s", code, out)
	}
	if strings.Contains(f.calls(), "run cancel") {
		t.Fatalf("a run with a windows job still going was cancelled:\n%s", f.calls())
	}
}

// A land where GitHub ran everything cancels nothing: a finished run has
// no job to end, and gh would refuse the cancel.
func TestLandMacCancelsNothingWhenGitHubRanEverything(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	before := f.mainSHA() // the view stays viewGreen: every job green on GitHub
	code, out := f.land(id)
	if code != 0 || f.mainSHA() == before {
		t.Fatalf("the land did not land: exit %d\n%s", code, out)
	}
	if strings.Contains(f.calls(), "run cancel") || strings.Contains(out, "never started") {
		t.Fatalf("a run GitHub finished itself was cancelled:\n%s\n%s", f.calls(), out)
	}
}
