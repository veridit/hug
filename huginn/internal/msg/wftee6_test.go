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
	if fix, want := str(r, "fix"), commandLine("hug msg send "+ended, []string{"hi"}); fix != want {
		t.Errorf("fix %q, want the whole command %q", fix, want)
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

// wftee6: hug land's message to its caller names the caller by name; a holder
// here with an ended namesake elsewhere is not refused by it.
func TestLandMessageToAHolderWithAnEndedNamesakeElsewhereIsNotRefused(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	setTask(t, w.repoA, "abc123", "panda")
	w.close(w.addSession("panda", w.repoB, w.daemon))
	if err := w.env(w.repoA).SendLand(w.repoA, "panda", "abc123", "landed"); err != nil {
		t.Fatalf("SendLand to panda: %v", err)
	}
}

// setTaskState is setTask with a state.
func setTaskState(t *testing.T, repo, id, holder, state string) {
	t.Helper()
	file := "---\nid: " + id + "\ntitle: \"t\"\nstate: \"" + state + "\"\nassignee: [\"" + holder + "\"]\n---\n"
	blob := strings.TrimSpace(gitIn(t, repo, file, "hash-object", "-w", "--stdin"))
	dir := strings.TrimSpace(gitIn(t, repo, "100644 blob "+blob+"\t"+id+".md\n", "mktree"))
	toml := strings.TrimSpace(git(t, repo, "rev-parse", "refs/heads/hug/tasks:hug.toml"))
	tree := strings.TrimSpace(gitIn(t, repo, "100644 blob "+toml+"\thug.toml\n040000 tree "+dir+"\t"+id[:1]+"\n", "mktree"))
	commit := strings.TrimSpace(git(t, repo, "commit-tree", tree, "-m", "task "+id))
	git(t, repo, "update-ref", "refs/heads/hug/tasks", commit)
}

// wftee6: only a todo or doing task makes a holder; the assignee's name is
// matched whole and without case. Each of these is refused as an ended
// namesake elsewhere, none is filed for this board.
func TestOnlyAnOpenTaskOfTheNameMakesAHolder(t *testing.T) {
	for _, c := range []struct{ state, holder string }{
		{"done", "panda"},
		{"dropped", "panda"},
		{"doing", "pandas"},
	} {
		w := newWorld(t)
		setCoordinator(t, w.repoA, "alice")
		setTaskState(t, w.repoA, "abc123", c.holder, c.state)
		ended := w.addSession("panda", w.repoB, w.daemon)
		w.close(ended)
		r, code, out := w.cli(w.sessions["alice"], "send", "panda", "hi")
		refused(t, w, r, code, out, "no panda on this board")
		if got := str(r, "fix"); !strings.Contains(got, ended) {
			t.Errorf("%s/%s: fix %q does not name %s", c.state, c.holder, got, ended)
		}
	}
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	setTaskState(t, w.repoA, "abc123", "Panda", "todo")
	w.close(w.addSession("panda", w.repoB, w.daemon))
	if r, code, out := w.cli(w.sessions["alice"], "send", "panda", "hi"); code != 0 || str(r, "to", "harness") != "team" {
		t.Fatalf("a todo task of Panda: exit %d to %q\n%s", code, str(r, "to", "harness"), out)
	}
}

// wftee6: a holder with an ended session of its own repository (a worktree
// of it) keeps the old wait for that session; holderHere only fills the gap
// of a name with no session here at all.
func TestHolderWithAnEndedSessionInMyRepoStillWaitsForIt(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	setTask(t, w.repoA, "abc123", "panda")
	ended := w.addSession("panda", w.worktreeA, w.daemon)
	w.close(ended)
	r, code, out := w.cli(w.sessions["alice"], "send", "panda", "hi")
	if code != 0 || str(r, "to", "session") != ended {
		t.Fatalf("to %q exit %d, want the ended panda %s in repoA's worktree\n%s", str(r, "to", "session"), code, ended, out)
	}
}

// wftee6, the trial's case: the ended namesake is a PiG session of another
// repository. A holder here still gets it on this board; a name that holds
// nothing is refused with the pig's id.
func TestEndedPigNamesakeElsewhere(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	old := w.pig(w.repoB)
	if _, code, out := old.cli("name", "wren"); code != 0 {
		t.Fatalf("name wren: exit %d\n%s", code, out)
	}
	old.stopExtension()
	fakeProcsMu.Lock()
	delete(fakeProcs, old.pid) // pig itself is gone too: the session has ended
	fakeProcsMu.Unlock()
	r, code, out := w.cli(w.sessions["alice"], "send", "wren", "hi")
	refused(t, w, r, code, out, "no wren on this board")
	if want := commandLine("hug msg send "+old.id, []string{"hi"}); str(r, "fix") != want {
		t.Errorf("fix %q, want %q", str(r, "fix"), want)
	}
	noneFiled(t, w)
	setTask(t, w.repoA, "abc123", "wren")
	r, code, out = w.cli(w.sessions["alice"], "send", "wren", "hi")
	if code != 0 || str(r, "to", "harness") != "team" || str(r, "to", "session") == old.id {
		t.Fatalf("a holder wren: exit %d to %q/%q\n%s", code, str(r, "to", "harness"), str(r, "to", "session"), out)
	}
}
