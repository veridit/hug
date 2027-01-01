package team

import (
	"fmt"
	"strings"
	"testing"
)

// srnb1s: a board that did not change is not read again. The rig counts what
// each pass reads; the stamp is the test's.
type quietRig struct {
	*ciRig
	stamp                                    string
	stamps, waitReads, rowReads, reviewReads int
	fired                                    int
}

func newQuietRig(t *testing.T) *quietRig {
	r := &quietRig{ciRig: newCIRig(t), stamp: "s1"}
	oldS, oldW, oldR, oldV, oldF := BoardStamp, CIWaits, DoingRows, ReviewResend, WakesFire
	BoardStamp = func(name, dir string) (string, error) { r.stamps++; return r.stamp, nil }
	CIWaits = func(name, dir string) ([]CIWait, error) { r.waitReads++; return r.waits, nil }
	DoingRows = func(name, dir string) ([]byte, error) { r.rowReads++; return []byte(r.rows), nil }
	ReviewResend = func(name, dir string) ([]string, error) { r.reviewReads++; return nil, nil }
	WakesFire = func() { r.fired++ }
	t.Cleanup(func() { BoardStamp, CIWaits, DoingRows, ReviewResend, WakesFire = oldS, oldW, oldR, oldV, oldF })
	r.answer(`{"status":"in_progress","conclusion":"","headSha":"1a2b3c4d5e6f"}`)
	return r
}

// beat is one CIPoll later, one tick.
func (r *quietRig) beat() { r.now = r.now.Add(CIPoll); r.step() }

// check 2: ten beats with the same stamp read the member's waits once, its
// doing rows once and its reviews once; gh is still asked on every beat.
func TestWatcherReadsNoTaskWhileTheBoardIsUnchanged(t *testing.T) {
	r := newQuietRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.step()
		for i := 0; i < 9; i++ {
			r.beat()
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if r.waitReads != 1 || r.rowReads != 1 || r.reviewReads != 1 {
		t.Errorf("ten beats on an unchanged board read waits %d, rows %d, reviews %d times; want 1, 1, 1", r.waitReads, r.rowReads, r.reviewReads)
	}
	if r.ghCalls() != 10 {
		t.Errorf("gh asked %d times in ten beats, want 10: the CI poll does not wait for a board change", r.ghCalls())
	}
	if r.fired != 10 {
		t.Errorf("due wakes looked at %d times in ten beats, want 10", r.fired)
	}
	if r.stamps > 10 {
		t.Errorf("the stamp was taken %d times in ten beats, want at most once per beat", r.stamps)
	}
}

// check 4: a changed stamp is read at the very next poll of each pass, and a
// CI end on an unchanged board wakes at its poll, as before.
func TestWatcherReadsAChangedBoardAtTheNextPoll(t *testing.T) {
	r := newQuietRig(t)
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.step()
		r.beat()
		if r.waitReads != 1 || r.rowReads != 1 {
			t.Errorf("unchanged: waits %d rows %d, want 1, 1", r.waitReads, r.rowReads)
		}
		r.stamp = "s2"
		r.beat()
		if r.waitReads != 2 || r.rowReads != 2 || r.reviewReads != 2 {
			t.Errorf("a write between beats: waits %d rows %d reviews %d, want 2, 2, 2", r.waitReads, r.rowReads, r.reviewReads)
		}
		// the run ends with the board unchanged: woken at this beat
		r.answer(`{"status":"completed","conclusion":"success","headSha":"1a2b3c4d5e6f"}`)
		r.beat()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.woke) != 1 {
		t.Fatalf("a CI end on an unchanged board woke %q, want one wake at its beat", r.woke)
	}
}

// A wait hug checks itself (a branch, a tag, the machine's load) can end
// without a write: the doing rows are read on every LivePoll while one
// stands. A review comes due by the clock: read after ReviewRecheck.
func TestWatcherRereadsWhatTheClockOrTheWorldCanChange(t *testing.T) {
	r := newQuietRig(t)
	r.rows = `{"id":"abc123","state":"doing","stage":"waiting","waits":[{"text":"when branch x merged","met":false}]}` + "\n"
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.step()
		r.now = r.now.Add(LivePoll)
		r.step()
		if r.rowReads != 2 {
			t.Errorf("a wait on the world and a LivePoll later: rows read %d times, want 2", r.rowReads)
		}
		r.now = r.now.Add(ReviewRecheck)
		r.step()
		if r.reviewReads != 2 {
			t.Errorf("reviews read %d times after ReviewRecheck on an unchanged board, want 2", r.reviewReads)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
}

// crab's AMEND 1: review_cover and review_tip come from git, not from a file
// of the board. A member that commits after its approval writes nothing, so
// the stamp stays; the poke that says "a commit is newer than the last
// review" must come from rows read fresh, not from the memo.
func TestStalledPokeReadsTheRowsFreshPastTheMemo(t *testing.T) {
	r := newLiveRig(t)
	r.waits = nil
	const row = `{"id":"abc123","state":"doing","stage":"active","notes":"check 1: SHA abc","review_cover":%q,"review_tip":"0123456789abcdef","acceptance":[{"text":"one","state":"ticked","checked":true}]}` + "\n"
	r.rows = fmt.Sprintf(row, "covered")
	oldS, oldR := BoardStamp, DoingRows
	BoardStamp = func(name, dir string) (string, error) { return "same", nil }
	reads := 0
	DoingRows = func(name, dir string) ([]byte, error) { reads++; return []byte(r.rows), nil }
	t.Cleanup(func() { BoardStamp, DoingRows = oldS, oldR })
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now) // working: the rows are read and memoised
		r.step()
		if len(r.pokes) != 0 || reads != 1 {
			t.Errorf("a working member: pokes %q, reads %d; want none, 1", r.pokes, reads)
		}
		r.rows = fmt.Sprintf(row, "older") // a commit after the approval: git says so, no board file changed
		r.now = r.now.Add(StallGrace + LivePoll)
		r.step()
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.pokes) != 1 || !strings.Contains(r.pokes[0], "newer than the last review") {
		t.Fatalf("pokes %q; want one naming the commit newer than the last review (the memo said covered)", r.pokes)
	}
}
