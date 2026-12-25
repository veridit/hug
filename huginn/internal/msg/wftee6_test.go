package msg

import (
	"os"

	"github.com/veridit/hug/huginn/agents"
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

// setTaskRaw commits tasks/ID.md with exactly this content on hug/tasks.
func setTaskRaw(t *testing.T, repo, id, file string) {
	t.Helper()
	blob := strings.TrimSpace(gitIn(t, repo, file, "hash-object", "-w", "--stdin"))
	dir := strings.TrimSpace(gitIn(t, repo, "100644 blob "+blob+"\t"+id+".md\n", "mktree"))
	toml := strings.TrimSpace(git(t, repo, "rev-parse", "refs/heads/hug/tasks:hug.toml"))
	tree := strings.TrimSpace(gitIn(t, repo, "100644 blob "+toml+"\thug.toml\n040000 tree "+dir+"\t"+id[:1]+"\n", "mktree"))
	commit := strings.TrimSpace(git(t, repo, "commit-tree", tree, "-m", "task "+id))
	git(t, repo, "update-ref", "refs/heads/hug/tasks", commit)
}

// wftee6 review 1: what was filed for a holder with no session is handed over
// at the first turn of a session of that name in every harness hug names:
// jcode here, and a Claude Code, a Codex and an Antigravity record.
func TestHolderGetsItAtTheFirstHookOfEveryHarness(t *testing.T) {
	for _, h := range []string{"jcode", agents.Claude, agents.Codex, agents.Antigravity, agents.Pig} {
		t.Run(h, func(t *testing.T) {
			w := newWorld(t)
			setCoordinator(t, w.repoA, "alice")
			setTask(t, w.repoA, "abc123", "kestrel")
			r, code, out := w.cli(w.sessions["alice"], "send", "kestrel", "your task")
			if code != 0 || str(r, "to", "harness") != "team" {
				t.Fatalf("send: exit %d\n%s", code, out)
			}
			id := str(r, "id")
			sid := "sess-" + h
			switch h {
			case "jcode":
				sid = w.addSession("kestrel", w.repoA, w.daemon)
			case agents.Pig:
				p := w.pig(w.repoA)
				w.userRun(p, "kestrel")
				sid = p.id
			default:
				must(t, agents.Save(w.agentsDir, agents.Agent{Name: "kestrel", Harness: h, ID: sid, PID: os.Getpid(), Folder: w.repoA, At: w.at()}))
			}
			got, err := w.env(w.repoA).DeliverHolder(h, sid, "", w.repoA)
			if err != nil || len(got) != 1 || !strings.Contains(got[0], "your task") || !strings.Contains(got[0], id) {
				t.Fatalf("first hook of %s: %q, %v; want the message once", h, got, err)
			}
			if got, err := w.env(w.repoA).DeliverHolder(h, sid, "", w.repoA); err != nil || len(got) != 0 {
				t.Fatalf("second hook: %q, %v; want nothing", got, err)
			}
		})
	}
}

// wftee6 review 1: a jcode session of that name sees it in its inbox.
func TestHolderSeesItInItsJcodeInbox(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	setTask(t, w.repoA, "abc123", "kestrel")
	r, code, out := w.cli(w.sessions["alice"], "send", "kestrel", "your task")
	if code != 0 {
		t.Fatalf("send: exit %d\n%s", code, out)
	}
	k := w.addSession("kestrel", w.repoA, w.daemon)
	r2, code, out := w.cli(k, "inbox", "--all")
	if code != 0 || len(list(r2, "messages")) != 1 || str(list(r2, "messages")[0], "id") != str(r, "id") {
		t.Fatalf("kestrel's inbox: exit %d\n%s", code, out)
	}
}

// wftee6 review 2: a LIVE namesake elsewhere did not get it, and the receipt
// says so with the command that sends to it.
func TestReceiptNamesTheLiveNamesakeElsewhere(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	setTask(t, w.repoA, "abc123", "kestrel")
	live := w.addSession("kestrel", w.repoB, w.daemon)
	r, code, out := w.cli(w.sessions["alice"], "send", "kestrel", "your task")
	if code != 0 || str(r, "to", "harness") != "team" || str(r, "to", "session") == live {
		t.Fatalf("exit %d, to %q/%q\n%s", code, str(r, "to", "harness"), str(r, "to", "session"), out)
	}
	msg := str(r, "message")
	want := "a live kestrel is in " + w.repoB + " and did not get it: " + commandLine("hug msg send "+live, []string{"your task"})
	if !strings.Contains(msg, want) || str(r, "live_elsewhere") != live {
		t.Fatalf("message %q lacks %q (live_elsewhere %q)", msg, want, str(r, "live_elsewhere"))
	}
}

// wftee6 review 4: only the front matter counts. A body line that opens with
// state: or assignee: neither makes a holder nor hides one.
func TestOnlyTheFrontMatterMakesAHolder(t *testing.T) {
	cases := []struct {
		name, file string
		holds      bool
	}{
		{"body state over a done task", "---\nid: abc123\nstate: \"done\"\nassignee: [\"panda\"]\n---\nnote\nstate: doing\n", false},
		{"body assignee on another's task", "---\nid: abc123\nstate: \"doing\"\nassignee: [\"lynx\"]\n---\nassignee: [\"panda\"]\n", false},
		{"a note 'state: taken by panda' after a doing task", "---\nid: abc123\nstate: \"doing\"\nassignee: [\"panda\"]\n---\nstate: taken by panda\n", true},
		{"no front matter", "state: doing\nassignee: [\"panda\"]\n", false},
	}
	for _, c := range cases {
		w := newWorld(t)
		setCoordinator(t, w.repoA, "alice")
		setTaskRaw(t, w.repoA, "abc123", c.file)
		if got := holdsHere(git(t, w.repoA, "rev-parse", "--absolute-git-dir")[:len(git(t, w.repoA, "rev-parse", "--absolute-git-dir"))-1], "panda"); got != c.holds {
			t.Errorf("%s: holdsHere = %v, want %v", c.name, got, c.holds)
		}
	}
}

// wftee6 review: hug team run's poke by name (SendAsMember) to a member that
// hug team run started on this board, with an ended namesake elsewhere, goes
// to the board's member and is never refused.
func TestPokeByNameToAMemberWithAnEndedNamesakeElsewhere(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	ended := w.addSession("panda", w.repoB, w.daemon)
	w.close(ended)
	w.teamLiveFile("panda", w.repoA)
	r, err := w.env(w.repoA).SendAsMember("ci", w.repoA, "panda", "still waiting")
	if err != nil {
		t.Fatalf("poke: %v", err)
	}
	to, _ := r["to"].(Party)
	if to.Harness != "team" || to.Session == ended {
		t.Fatalf("poke went to %q/%q, want the board's member", to.Harness, to.Session)
	}
}

// wftee6 review 3: the git grep over every task of the board is the last
// question holderHere asks: a send to a name that works in this repository
// runs none.
func TestSendToANameHereRunsNoTaskGrep(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	setTask(t, w.repoA, "abc123", "alfred")
	var grep int
	trace := func(args []string) {
		if len(args) > 0 && args[0] == "grep" {
			grep++
		}
	}
	gitTrace.Store(&trace)
	t.Cleanup(func() { gitTrace.Store(nil) })
	if _, code, out := w.cli(w.sessions["alice"], "send", "alfred", "hi"); code != 0 {
		t.Fatalf("send alfred: exit %d\n%s", code, out)
	}
	if grep != 0 {
		t.Fatalf("a send to a live session here ran git grep %d times, want 0", grep)
	}
}

// wftee6 review: the receipt tells a starting member from a holder with no
// session: the second must not promise a turn that may not come soon.
func TestReceiptTellsAStartingMemberFromAHolderWithNoSession(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alice")
	setTask(t, w.repoA, "abc123", "kestrel")
	r, code, out := w.cli(w.sessions["alice"], "send", "kestrel", "hi")
	if code != 0 {
		t.Fatalf("send kestrel: exit %d\n%s", code, out)
	}
	if m := str(r, "message"); strings.Contains(m, "is starting") || !strings.HasPrefix(m, "filed for kestrel, who holds a task on this board and has no session here; it gets it at the first turn of its next session here") {
		t.Errorf("holder: message %q", m)
	}
	w.teamLiveFile("panda", w.repoA)
	r, code, out = w.cli(w.sessions["alice"], "send", "panda", "hi")
	if code != 0 {
		t.Fatalf("send panda: exit %d\n%s", code, out)
	}
	if m := str(r, "message"); !strings.HasPrefix(m, "filed for panda, a team member that is starting; it gets it at its first turn") {
		t.Errorf("starting member: message %q", m)
	}
}
