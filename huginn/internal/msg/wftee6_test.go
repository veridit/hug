package msg

import (
	"strings"
	"testing"
)

// wftee6 check 1: panda holds a task on repoA's board and has no session
// there; an ended session called panda works in repoB. The message is filed
// for the board's panda, never for the ended one, and reaches panda at its
// first turn in repoA.
func TestSendToAHolderHereNeverGoesToAnEndedNamesakeElsewhere(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	setTask(t, w.repoA, "abc123", "panda")
	ended := w.addSession("panda", w.repoB, w.daemon)
	w.close(ended)
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "your task")
	if code != 0 {
		t.Fatalf("alice -> panda: exit %d\n%s", code, out)
	}
	if got := str(r, "to", "session"); got == ended {
		t.Fatalf("the message went to the ended panda %s in repoB, not to repoA's panda\n%s", ended, out)
	}
	if h := str(r, "to", "harness"); h != "team" {
		t.Fatalf("to.harness = %q, want team (filed on this board)\n%s", h, out)
	}
	if n := w.commits(w.repoOffice(w.repoB)); n != 0 {
		t.Fatalf("repoB's office has %d commits: the message was filed there", n)
	}
	member := w.pig(w.repoA)
	w.userRun(member, "panda")
	got, err := w.env(w.repoA).DeliverTeam(member.id, "panda", w.repoA)
	if err != nil || len(got) != 1 || !strings.Contains(got[0], "your task") {
		t.Fatalf("panda's first hook in repoA: %q, %v; want the message once", got, err)
	}
}

// wftee6 check 2: nobody called zed holds anything here; the only zed ended
// in repoB. Refused, and the fix is the command that files it there anyway.
func TestSendToAnEndedNamesakeElsewhereIsRefusedWithItsPlace(t *testing.T) {
	w := newWorld(t)
	ended := w.addSession("zed", w.repoB, w.daemon)
	w.close(ended)
	r, code, out := w.cli(w.sessions["alice"], "send", "zed", "hi")
	refused(t, w, r, code, out, "no zed on this board")
	if fix := str(r, "fix"); !strings.Contains(fix, "hug msg send "+ended) || !strings.Contains(fix, `"hi"`) {
		t.Errorf("fix %q must be the whole command that sends to %s", fix, ended)
	}
	if !strings.Contains(str(r, "error"), ended) || !strings.Contains(str(r, "error"), w.repoB) {
		t.Errorf("error %q must name the ended session %s and %s", str(r, "error"), ended, w.repoB)
	}
	noneFiled(t, w)
}

// wftee6: the fix's command does file it there, by id, as before.
func TestSendByIdToTheEndedNamesakeStillFilesIt(t *testing.T) {
	w := newWorld(t)
	ended := w.addSession("zed", w.repoB, w.daemon)
	w.close(ended)
	r, code, out := w.cli(w.sessions["alice"], "send", ended, "hi")
	if code != 0 || str(r, "to", "session") != ended {
		t.Fatalf("send by id: to %q exit %d\n%s", str(r, "to", "session"), code, out)
	}
}

// wftee6: an ended session of this repository (any worktree of it) still
// waits for its next session, as before.
func TestEndedNamesakeInAWorktreeOfMyRepoStillWaits(t *testing.T) {
	w := newWorld(t)
	ended := w.addSession("zed", w.worktreeA, w.daemon)
	w.close(ended)
	r, code, out := w.cli(w.sessions["alice"], "send", "zed", "hi")
	if code != 0 || str(r, "to", "session") != ended {
		t.Fatalf("send zed: to %q exit %d, want the ended zed %s in repoA's worktree filed\n%s", str(r, "to", "session"), code, ended, out)
	}
}

// wftee6: a reply goes to the session that wrote, also in another repository
// and also after it ended.
func TestReplyToAnEndedSessionElsewhereIsNotRefused(t *testing.T) {
	w := newWorld(t)
	bob := w.sessions["bob"]
	r, code, out := w.cli(bob, "send", w.sessions["alice"], "question")
	if code != 0 {
		t.Fatalf("bob -> alice: exit %d\n%s", code, out)
	}
	id := str(r, "id")
	w.close(bob)
	r, code, out = w.cli(w.sessions["alice"], "reply", id, "answer")
	if code != 0 || str(r, "to", "session") != bob {
		t.Fatalf("alice replies to ended bob in repoB: to %q exit %d\n%s", str(r, "to", "session"), code, out)
	}
}
