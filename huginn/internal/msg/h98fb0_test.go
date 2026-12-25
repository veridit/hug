package msg

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// teamLiveFile writes DATA/team/live/NAME.json for a hug team run of the board
// at repo: this test process stands for the run (its pid is alive).
func (w *world) teamLiveFile(name, repo string) {
	w.t.Helper()
	dir := filepath.Join(w.root, "data", "team", "live")
	must(w.t, os.MkdirAll(dir, 0o755))
	b, _ := json.Marshal(map[string]any{"pid": os.Getpid(), "role": "engineer", "board": w.repoOffice(repo), "started": time.Now().UTC().Format(time.RFC3339)})
	must(w.t, os.WriteFile(filepath.Join(dir, name+".json"), b, 0o644))
}

// h98fb0 check 1: hug team run started panda for this board and its PiG run
// has not registered; an older live jcode session called panda works in
// another repository of the client. The message waits for the member.
func TestSendToAStartingMemberDoesNotGoToAnOldSessionOfItsName(t *testing.T) {
	w := newWorld(t)
	old := w.addSession("panda", w.repoB, w.daemon)
	w.teamLiveFile("panda", w.repoA)
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "your work order")
	if code != 0 {
		t.Fatalf("alice -> panda: exit %d\n%s", code, out)
	}
	if got := str(r, "to", "session"); got == old {
		t.Fatalf("the order went to the old session %s in repoB, not to the member of repoA's board\n%s", old, out)
	}
	id := str(r, "id")
	if h := str(r, "to", "harness"); h != "team" {
		t.Fatalf("to.harness = %q, want team\n%s", h, out)
	}
	_ = id
}

// h98fb0 check 1, after the registration: the old session of the name has
// ended, the member's run names itself panda, and its inbox lists the order.
func TestStartingMemberSeesItInItsInboxOnceRegistered(t *testing.T) {
	w := newWorld(t)
	w.addSession("panda", w.repoB, deadPID)
	w.teamLiveFile("panda", w.repoA)
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "your work order")
	if code != 0 {
		t.Fatalf("alice -> panda: exit %d\n%s", code, out)
	}
	id := str(r, "id")
	member := w.pig(w.repoA)
	w.userRun(member, "panda")
	if got := inboxIDs(t, w, member); len(got) != 1 || got[0] != id {
		t.Fatalf("the member's inbox once it registered = %v, want [%s]", got, id)
	}
}

// h98fb0 check 2: no live file of this board: the older session still gets it.
func TestSendToANameWithoutALiveFileOfThisBoardGoesToTheOldSession(t *testing.T) {
	w := newWorld(t)
	old := w.addSession("panda", w.repoB, w.daemon)
	w.teamLiveFile("panda", w.repoB) // another board's member
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "hi")
	if code != 0 || str(r, "to", "session") != old {
		t.Fatalf("alice -> panda: to %q (exit %d), want the session %s\n%s", str(r, "to", "session"), code, old, out)
	}
}

// h98fb0 (1, 3, 4): the sender reads what happened; the member's first hook
// hands the message over without being asked to look; only once, also to the
// member's next fresh session.
func TestStartingMemberGetsItAtItsFirstHookOnce(t *testing.T) {
	w := newWorld(t)
	w.addSession("panda", w.repoB, w.daemon)
	w.teamLiveFile("panda", w.repoA)
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "your work order")
	if code != 0 {
		t.Fatalf("send: exit %d\n%s", code, out)
	}
	want := "filed for panda, a team member that is starting; it gets it at its first turn"
	if got := str(r, "message"); !strings.HasPrefix(got, want) {
		t.Errorf("the sender reads %q, want it to start %q", got, want)
	}
	id := str(r, "id")
	first := w.pig(w.repoA)
	w.userRun(first, "panda")
	got, err := w.env(w.repoA).DeliverTeam(first.id, "panda", w.repoA)
	if err != nil || len(got) != 1 || !strings.Contains(got[0], "your work order") || !strings.Contains(got[0], id) {
		t.Fatalf("first hook: %q, %v; want the order once", got, err)
	}
	if got, err := w.env(w.repoA).DeliverTeam(first.id, "panda", w.repoA); err != nil || len(got) != 0 {
		t.Fatalf("second hook of the same session: %q, %v; want nothing", got, err)
	}
	next := w.pig(w.repoA)
	w.userRun(next, "panda")
	if got, err := w.env(w.repoA).DeliverTeam(next.id, "panda", w.repoA); err != nil || len(got) != 0 {
		t.Fatalf("the member's next session: %q, %v; want nothing: it was delivered", got, err)
	}
	// Another name's hook gets nothing of it.
	other := w.pig(w.repoA)
	w.userRun(other, "lynx")
	if got, _ := w.env(w.repoA).DeliverTeam(other.id, "lynx", w.repoA); len(got) != 0 {
		t.Fatalf("lynx got %q", got)
	}
}

// h98fb0 (2): hug team run's member has ended a session and has not started
// the next one: the live file is still there, the message waits for it.
func TestMessageInTheGapBetweenTwoSessionsOfARunningMember(t *testing.T) {
	w := newWorld(t)
	old := w.addSession("panda", w.repoB, w.daemon)
	w.teamLiveFile("panda", w.repoA)
	ended := w.pig(w.repoA)
	w.userRun(ended, "panda")
	ended.stopExtension()
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "next task")
	if code != 0 || str(r, "to", "session") == old || str(r, "to", "harness") != "team" {
		t.Fatalf("alice -> panda in the gap: to %v (exit %d), want the starting member, not session %s or the ended one\n%s", r["to"], code, old, out)
	}
	next := w.pig(w.repoA)
	w.userRun(next, "panda")
	got, err := w.env(w.repoA).DeliverTeam(next.id, "panda", w.repoA)
	if err != nil || len(got) != 1 || !strings.Contains(got[0], "next task") {
		t.Fatalf("next session's first hook: %q, %v", got, err)
	}
}

// h98fb0: a live session of the name in the board itself still wins, as ever.
func TestLiveJcodeSessionOfTheNameInTheBoardBeatsTheStartingMember(t *testing.T) {
	w := newWorld(t)
	here := w.addSession("panda", w.repoA, w.daemon)
	w.teamLiveFile("panda", w.repoA)
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "hi")
	if code != 0 || str(r, "to", "session") != here {
		t.Fatalf("alice -> panda: to %v (exit %d), want the live session %s in the board\n%s", r["to"], code, here, out)
	}
}

// h98fb0: hug land's message (and a poke), sent by name through the same
// resolve, reaches the starting member too, not the old session.
func TestLandMessageToAStartingMemberWaitsForIt(t *testing.T) {
	w := newWorld(t)
	old := w.addSession("panda", w.repoB, w.daemon)
	w.teamLiveFile("panda", w.repoA)
	e := w.env(w.repoA)
	if err := e.SendLand(w.repoA, "panda", "h98fb0", "landed"); err != nil {
		t.Fatal(err)
	}
	member := w.pig(w.repoA)
	w.userRun(member, "panda")
	got, err := e.DeliverTeam(member.id, "panda", w.repoA)
	if err != nil || len(got) != 1 || !strings.Contains(got[0], "landed") {
		t.Fatalf("first hook: %q, %v (the old session %s must not have it)", got, err, old)
	}
}

// h98fb0: once the member's run has registered, the message goes to that
// session as ever (pushed), not to the waiting place.
func TestRegisteredMemberGetsItPushedAsEver(t *testing.T) {
	w := newWorld(t)
	w.teamLiveFile("panda", w.repoA)
	member := w.pig(w.repoA)
	w.userRun(member, "panda")
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "hi")
	if code != 0 || str(r, "to", "session") != member.id || str(r, "to", "harness") != "pig" {
		t.Fatalf("alice -> panda: to %v (exit %d), want the registered pig session %s\n%s", r["to"], code, member.id, out)
	}
}

// h98fb0 cost: with no marker the hook reads no office; two messages filed
// while the member starts both come at once; a marker of another board
// changes nothing; a lost marker loses no message (it stays in the inbox).
func TestTeamHookReadsNoOfficeWithoutAMarker(t *testing.T) {
	w := newWorld(t)
	w.addSession("panda", w.repoB, deadPID)
	w.teamLiveFile("panda", w.repoA)
	reads := 0
	e := w.env(w.repoA)
	e.onList = func() { reads++ }

	// Nothing filed: no marker, no read.
	if got, err := e.DeliverTeam("session-before-any-send", "panda", w.repoA); err != nil || len(got) != 0 || reads != 0 {
		t.Fatalf("no marker: %q, %v, %d office reads; want nothing and 0", got, err, reads)
	}
	// Two messages while the member starts: one marker, both come.
	for _, text := range []string{"first order", "second order"} {
		if _, code, out := w.cli(w.sessions["alice"], "send", "panda", text); code != 0 {
			t.Fatalf("send: %d\n%s", code, out)
		}
	}
	member := w.pig(w.repoA)
	w.userRun(member, "panda")
	// A marker of another board and the same name changes nothing: remove
	// ours, keep one for repoB.
	mk := e.waitingMarker(w.repoOffice(w.repoA), "panda")
	other := e.waitingMarker(w.repoOffice(w.repoB), "panda")
	if _, err := os.Stat(mk); err != nil {
		t.Fatalf("the send left no marker %s: %v", mk, err)
	}
	if mk == other {
		t.Fatal("two boards share one marker")
	}
	must(t, os.WriteFile(other, []byte("x\n"), 0o644))
	saved, _ := os.ReadFile(mk)
	must(t, os.Remove(mk))
	if got, _ := e.DeliverTeam(member.id, "panda", w.repoA); len(got) != 0 || reads != 0 {
		t.Fatalf("a marker of another board: %q, %d office reads; want nothing and 0", got, reads)
	}
	// The lost marker lost no message: it is in the inbox.
	if got := inboxIDs(t, w, member); len(got) != 2 {
		t.Fatalf("inbox without the marker = %v, want both messages", got)
	}
	must(t, os.WriteFile(mk, saved, 0o644))
	got, err := e.DeliverTeam(member.id, "panda", w.repoA)
	if err != nil || len(got) != 2 || !strings.Contains(got[0], "first order") || !strings.Contains(got[1], "second order") {
		t.Fatalf("with the marker: %q, %v; want both, in order", got, err)
	}
	if _, err := os.Stat(mk); err == nil {
		t.Fatal("the marker is still there after the hand-over")
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("another board's marker was removed")
	}
}
