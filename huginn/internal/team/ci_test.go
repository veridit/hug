package team

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ciRig is idleRig with a fake gh: its answer is the file the test writes
// (FAKE_GH_OUT), or a failure when there is none. gh runs are counted.
type ciRig struct {
	*idleRig
	ans   string
	calls string
	woke  []string
	waits []CIWait
}

func newCIRig(t *testing.T) *ciRig {
	r := &ciRig{idleRig: newIdleRig(t)}
	dir := t.TempDir()
	r.ans, r.calls = filepath.Join(dir, "answer"), filepath.Join(dir, "calls")
	gh := filepath.Join(dir, "gh")
	script := "#!/bin/sh\necho \"$*\" >> '" + r.calls + "'\n[ -f '" + r.ans + "' ] || { echo 'HTTP 404: Not Found' >&2; exit 1; }\ncat '" + r.ans + "'\n"
	if err := os.WriteFile(gh, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	r.c.GH = gh
	r.waits = []CIWait{{Task: "abc123", Run: "777"}}
	oldW, oldK := CIWaits, CIWake
	CIWaits = func(name, dir string) ([]CIWait, error) { return r.waits, nil }
	CIWake = func(name, dir string, w CIWait, text string) error {
		r.woke = append(r.woke, name+"|"+w.Task+"|"+text)
		r.waits = nil // resume ended the wait
		return nil
	}
	t.Cleanup(func() { CIWaits, CIWake = oldW, oldK })
	return r
}

func (r *ciRig) answer(s string) { os.WriteFile(r.ans, []byte(s), 0o644) }

func (r *ciRig) ghCalls() int {
	b, _ := os.ReadFile(r.calls)
	return strings.Count(string(b), "\n")
}

// h31csj check 2: a member that waits on a CI run is woken when gh says the
// run has completed: not before, not at once on the first look at an
// unfinished run, and gh is asked once per CIPoll, not once per tick.
func TestRunWakesAMemberWhoseCIRunFinished(t *testing.T) {
	r := newCIRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.answer(`{"status":"in_progress","conclusion":"","headSha":"1a2b3c4d5e6f"}`)
		r.step()
		if len(r.woke) != 0 || r.ghCalls() != 1 {
			t.Errorf("unfinished run: woke %q after %d gh calls, want none after 1", r.woke, r.ghCalls())
		}
		r.now = r.now.Add(CIPoll - 1)
		r.answer(`{"status":"completed","conclusion":"success","headSha":"1a2b3c4d5e6f"}`)
		r.step()
		if len(r.woke) != 0 || r.ghCalls() != 1 {
			t.Errorf("before the poll interval: woke %q, gh calls %d; want none, 1", r.woke, r.ghCalls())
		}
		r.now = r.now.Add(1)
		r.step()
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.woke) != 1 || !strings.HasPrefix(r.woke[0], "wren|abc123|hug: CI run 777 finished (completed: success on 1a2b3c4d5)") || !strings.Contains(r.woke[0], "hug task show abc123") {
		t.Fatalf("woke %q; want one wake for wren on abc123 naming run 777, its conclusion and the next command", r.woke)
	}
}

// A wait gh cannot answer for 10 minutes is told to the coordinator once;
// before that, nothing; when gh answers again the member is woken as usual.
func TestRunTellsTheCoordinatorOfACIWaitThatStaysUnknown(t *testing.T) {
	r := newCIRig(t)
	unknownTold := func() (n int, last string) {
		for _, s := range r.sent {
			if strings.Contains(s, "CI run 777") {
				n, last = n+1, s
			}
		}
		return
	}
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.step() // no answer file: gh fails
		r.now = r.now.Add(CIUnknownGrace - CIPoll)
		r.step()
		if n, _ := unknownTold(); n != 0 {
			t.Errorf("told %q before %s", r.sent, CIUnknownGrace)
		}
		r.now = r.now.Add(CIPoll)
		r.step()
		r.now = r.now.Add(time.Hour)
		r.step() // once
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	n, msg := unknownTold()
	if n != 1 || !strings.Contains(msg, "wren") || !strings.Contains(msg, "abc123") || !strings.Contains(msg, "HTTP 404") || !strings.Contains(msg, "\nfix: gh run view 777") {
		t.Fatalf("told %q; want one message naming wren, abc123, what gh said and a fix: line", r.sent)
	}
	if len(r.woke) != 0 {
		t.Fatalf("woke %q on a run nobody could read", r.woke)
	}
}

// 1qy8cq: a wake that fails is told to the coordinator once, with the error
// and a fix: line, not only as a line in the pane; polling again does not
// tell it again.
func TestRunTellsTheCoordinatorOnceOfAWakeThatFailed(t *testing.T) {
	r := newCIRig(t)
	CIWake = func(name, dir string, w CIWait, text string) error {
		return errors.New("hug task resume abc123: exit 2: not-allowed")
	}
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.answer(`{"status":"completed","conclusion":"success","headSha":"1a2b3c4d5e6f"}`)
		r.step()
		r.now = r.now.Add(CIPoll)
		r.step() // the wait is still there: tried again, not told again
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	n, msg := 0, ""
	for _, s := range r.sent {
		if strings.Contains(s, "CI run 777") {
			n, msg = n+1, s
		}
	}
	if n != 1 || !strings.Contains(msg, "wren") || !strings.Contains(msg, "not-allowed") || !strings.Contains(msg, "\nfix: hug task show abc123") {
		t.Fatalf("told %q; want one message naming wren, run 777, the error and a fix: line", r.sent)
	}
}

// qsv5yk: the team run's 30 s step fires the wakes that came due, once per
// CIPoll like the CI check, whatever member's run it is.
func TestRunFiresDueWakesInItsCIStepOncePerPoll(t *testing.T) {
	r := newCIRig(t)
	n := 0
	old := WakesFire
	WakesFire = func() { n++ }
	t.Cleanup(func() { WakesFire = old })
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.step()
		r.step() // within CIPoll: not again
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("the step fired wakes %d times in one poll, want 1", n)
	}
}

// e3x9kp check 2: a wake that works (the member is told, whatever it is on)
// tells the coordinator nothing; one that fails (the member is gone) does,
// once (TestRunTellsTheCoordinatorOnceOfAWakeThatFailed).
func TestRunTellsTheCoordinatorNothingOfAWakeThatWorked(t *testing.T) {
	r := newCIRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.answer(`{"status":"completed","conclusion":"failure","headSha":"1a2b3c4d5e6f"}`)
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	var about []string
	for _, m := range r.sent {
		if strings.Contains(m, "777") || strings.Contains(m, "wake") {
			about = append(about, m)
		}
	}
	if len(r.woke) != 1 || len(about) != 0 {
		t.Errorf("woke %q, the coordinator was told %q of the run; want one wake and nothing told", r.woke, about)
	}
}

// e3x9kp AMEND: a wake that told the member (CIWake nil) while the wait is
// still on the board (the board refused to end it) is not repeated at every
// poll: the member is told once.
func TestRunWakesOnceAMemberWhoseWaitTheBoardWillNotEnd(t *testing.T) {
	r := newCIRig(t)
	CIWake = func(name, dir string, w CIWait, text string) error {
		r.woke = append(r.woke, name+"|"+w.Task+"|"+text) // the wait stays in r.waits
		return nil
	}
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.answer(`{"status":"completed","conclusion":"failure","headSha":"1a2b3c4d5e6f"}`)
		for i := 0; i < 3; i++ {
			r.step()
			r.now = r.now.Add(CIPoll)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.woke) != 1 {
		t.Errorf("woke %d times: %q; want once", len(r.woke), r.woke)
	}
}
