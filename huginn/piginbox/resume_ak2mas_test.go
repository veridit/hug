package piginbox

import (
	"path/filepath"
	"testing"
	"time"
)

// ak2mas: hug team restart leaves a marker of its own (HUG_TEAM_RESUME, a
// file beside the restart marker): the foreman's pig is told no restart
// marker, so that a done restarts it nothing, but it is told this one.

func TestAResumeMarkerHasNoTaskAndStillEndsPigAtTheEndOfTheTurn(t *testing.T) {
	t.Parallel()
	d := t.TempDir()
	resume, restart := filepath.Join(d, "resume", "crab.json"), filepath.Join(d, "restart", "crab.json")
	at := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	if already, err := LeaveResume(resume, restart, "crab", at); already || err != nil {
		t.Fatalf("LeaveResume on no marker: already=%v err=%v", already, err)
	}
	if !RestartPending(resume) {
		t.Fatal("a resume marker is not pending: the extension would not end pig")
	}
	if EndNow(resume, true) {
		t.Fatal("pig ends in the middle of work: a queued message (busy) must keep it going")
	}
	if !EndNow(resume, false) {
		t.Fatal("pig does not end at the end of a turn with nothing after it")
	}
	r, ok := TakeRestart(resume)
	if !ok || !r.Resume || r.Task != "" || r.Member != "crab" || !r.At.Equal(at) {
		t.Fatalf("taken marker: %+v ok=%v", r, ok)
	}
	if RestartPending(resume) {
		t.Fatal("the marker stood after it was taken")
	}
}

// A done's or a handover's marker wins: that start is already fresh, and a
// resume marker is never left beside it.
func TestNoResumeMarkerIsLeftBesideADoneMarker(t *testing.T) {
	t.Parallel()
	d := t.TempDir()
	resume, restart := filepath.Join(d, "resume", "crab.json"), filepath.Join(d, "restart", "crab.json")
	at := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := WriteRestart(restart, Restart{Member: "crab", Task: "abc123", At: at}); err != nil {
		t.Fatal(err)
	}
	already, err := LeaveResume(resume, restart, "crab", at.Add(time.Minute))
	if !already || err != nil {
		t.Fatalf("LeaveResume beside a done marker: already=%v err=%v; want already=true", already, err)
	}
	if RestartPending(resume) {
		t.Fatal("a resume marker was left beside the done marker")
	}
	if r, ok := TakeRestart(restart); !ok || r.Resume || r.Task != "abc123" {
		t.Fatalf("the done marker was changed: %+v ok=%v", r, ok)
	}
}

// A second restart while one is on its way changes nothing and says so.
func TestASecondResumeMarkerIsAlready(t *testing.T) {
	t.Parallel()
	d := t.TempDir()
	resume, restart := filepath.Join(d, "resume", "crab.json"), filepath.Join(d, "restart", "crab.json")
	at := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	LeaveResume(resume, restart, "crab", at)
	already, err := LeaveResume(resume, restart, "crab", at.Add(time.Hour))
	if !already || err != nil {
		t.Fatalf("second LeaveResume: already=%v err=%v", already, err)
	}
	if r, _ := TakeRestart(resume); !r.At.Equal(at) {
		t.Fatalf("the first marker was replaced: %+v", r)
	}
}

// A marker with neither a task nor resume is still no marker.
func TestAMarkerWithNoTaskAndNoResumeIsNoMarker(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "crab.json")
	WriteRestart(p, Restart{Member: "crab", At: time.Now()})
	if RestartPending(p) {
		t.Fatal("a marker with no task and no resume is pending")
	}
	if _, ok := TakeRestart(p); ok {
		t.Fatal("a marker with no task and no resume restarts")
	}
}

// The extension is told where to leave it: ResumeEnv exists and differs from RestartEnv.
func TestResumeEnvIsItsOwnVariable(t *testing.T) {
	t.Parallel()
	if ResumeEnv != "HUG_TEAM_RESUME" || ResumeEnv == RestartEnv {
		t.Fatalf("ResumeEnv = %q", ResumeEnv)
	}
}
