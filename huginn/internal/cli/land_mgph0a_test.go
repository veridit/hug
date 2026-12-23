package cli

import (
	"strconv"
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
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(strings.Replace(viewMacQueued, macQueued, macStarted, 1))
	if !strings.Contains(viewMacQueued, macQueued) {
		t.Fatal("the fixture's macOS job is not the one this test replaces")
	}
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
	looks := func(f *landFix) int {
		return strings.Count(f.calls(), "run view 701 --json status,conclusion,headSha,updatedAt,jobs")
	}
	base := newLandFix(t, "")
	base.macFix(macGreen, shardsCheck)
	id, _ := base.task("Feature", "feature.txt", "feature\n")
	base.setView(viewMacQueued)
	if code, out := base.land(id); code != 0 {
		t.Fatalf("the baseline land did not land: exit %d\n%s", code, out)
	}
	last := looks(base) // the look that endIdleRun makes is the last one
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ = f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued)
	going := strings.Replace(viewMacQueued, `"name":"test (windows 1/3)","status":"completed","conclusion":"success"`, `"name":"test (windows 1/3)","status":"in_progress","conclusion":""`, 1)
	f.write("view-call-"+strconv.Itoa(last)+".json", going)
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("the land did not land: exit %d\n%s", code, out)
	}
	if looks(f) != last {
		t.Fatalf("the land looked %d times at run 701, the baseline %d: the test no longer aims at the last look", looks(f), last)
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
