package msg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/agents"
)

// 85a5ht, crab's review 01:45: the rest of the resolve rule, each case a
// mutant of crab's survived (k3, k5, k10, k12, k13, k14, k17, k19).

// With no live session of the name, what is sent waits for the newest one
// in the sender's (or the board's) repository, never for a newer ended one
// in another repository, and the reply says that session is closed (k3,
// k19).
func TestEndedOnlyFromTheRepo(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoD, "orangutan")
	here := w.addSession("orangutan", w.repoD, w.daemon)
	w.close(here)
	there := w.addSession("orangutan", w.repoE, w.daemon)
	w.close(there)
	for _, to := range []string{"orangutan", "board@coordinator"} {
		r, code, out := w.cli(w.sessions["dave"], "send", to, "status?")
		if code != 0 || str(r, "to", "session") != here || str(r, "office") != "repo" || str(r, "pushed") != "false" {
			t.Fatalf("send %s: to %q office %q pushed %q, want filed for the ended orangutan in repoD %s (not %s in repoE), repo office, not pushed (exit %d)\n%s",
				to, str(r, "to", "session"), str(r, "office"), str(r, "pushed"), here, there, code, out)
		}
		if m := str(r, "message"); !strings.Contains(m, here+" is closed") {
			t.Errorf("send %s: the reply does not say %s is closed:\n%s", to, here, out)
		}
	}
}

// send NAME with only an ended NAME in the sender's repository and one
// live NAME in reach in another: the live one gets it, pushed; the ended
// one does not keep it from being looked for (k10).
func TestNameLiveInReachBeatsEndedInRepo(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	ended := w.addSession("orangutan", w.repoD, w.daemon)
	w.close(ended)
	live := w.addSession("orangutan", w.repoE, w.daemon)
	r, code, out := w.cli(w.sessions["dave"], "send", "orangutan", "status?")
	if code != 0 || str(r, "to", "session") != live || str(r, "pushed") != "true" {
		t.Fatalf("send orangutan: to %q pushed %q, want the live orangutan in repoE %s, pushed, not the ended %s (exit %d)\n%s",
			str(r, "to", "session"), str(r, "pushed"), live, ended, code, out)
	}
	if got := d.to(live); len(got) != 1 {
		t.Errorf("the live orangutan's daemon got %d messages, want 1", len(got))
	}
}

// A session of the name in the repository whose owner jcode did not record
// (not closed): it is the address there, filed for it, before the newest
// session of the name elsewhere in reach (k13).
func TestUnknownOwnerInRepoBeatsNewestElsewhere(t *testing.T) {
	w := newWorld(t)
	unknown := w.addSession("orangutan", w.repoD, 0)
	newer := w.addSession("orangutan", w.loose, w.daemon)
	w.close(newer)
	r, code, out := w.cli(w.sessions["dave"], "send", "orangutan", "status?")
	if code != 0 || str(r, "to", "session") != unknown || str(r, "office") != "repo" {
		t.Fatalf("send orangutan: to %q office %q, want the orangutan in repoD with no recorded owner %s, repo office, not the newer %s outside it (exit %d)\n%s",
			str(r, "to", "session"), str(r, "office"), unknown, newer, code, out)
	}
}

// board@coordinator with no session of the coordinator in the board's
// repository, only a live one in another: refused, and the refusal names
// that one and says board@coordinator never reaches it (k14).
func TestBoardCoordinatorRefusalNamesOtherRepo(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoD, "orangutan")
	there := w.addSession("orangutan", w.repoE, w.daemon)
	r, code, out := w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	refused(t, w, r, code, out, "orangutan has no jcode session in "+w.repoD)
	if e := str(r, "error"); !strings.Contains(e, there) || !strings.Contains(e, "another repository") {
		t.Errorf("the refusal does not name %s in another repository:\n%s", there, out)
	}
	noneFiled(t, w)
}

// send NAME with no session of the name in the sender's repository and
// none live in reach: refused (wftee6, was: filed for the newest in reach,
// k17); the fix names the newest in reach by its id, never one in another
// client.
func TestNameNewestInReachWhenNoneLive(t *testing.T) {
	w := newWorld(t)
	inReach := w.addSession("orangutan", w.repoE, w.daemon)
	w.close(inReach)
	otherClient := w.addSession("orangutan", w.repoC, w.daemon)
	w.close(otherClient)
	r, code, out := w.cli(w.sessions["dave"], "send", "orangutan", "status?")
	refused(t, w, r, code, out, "no orangutan on this board")
	if want := commandLine("hug msg send "+inReach, []string{"status?"}); str(r, "fix") != want {
		t.Errorf("fix %q, want %q (the newest in reach, not %s in client other)", str(r, "fix"), want, otherClient)
	}
	noneFiled(t, w)
	r, code, out = w.cli(w.sessions["dave"], "send", inReach, "status?")
	if code != 0 || str(r, "to", "session") != inReach || str(r, "office") != "global" || str(r, "pushed") != "false" {
		t.Fatalf("send by id: to %q office %q pushed %q, want filed for %s, global office, not pushed (exit %d)\n%s",
			str(r, "to", "session"), str(r, "office"), str(r, "pushed"), inReach, code, out)
	}
}

// A PiG agent that named itself the coordinator's name and is not live
// now: send NAME files for it, but board@coordinator is the coordinator's
// session in the board's repository only, so it is refused (k12).
func TestBoardCoordinatorNeverASelfNamedAgent(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoD, "wolf")
	must(t, agents.Save(w.agentsDir, agents.Agent{Name: "wolf", Harness: agents.Pig, ID: "pig-wolf-gone", PID: deadPID, Folder: w.repoE, At: w.at()}))
	r, code, out := w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	refused(t, w, r, code, out, "wolf has no jcode session in "+w.repoD)
	noneFiled(t, w)
	// wftee6: not a session of this repository, so send NAME refuses and
	// names the ended PiG agent; the command in the fix files it.
	r, code, out = w.cli(w.sessions["dave"], "send", "wolf", "status?")
	refused(t, w, r, code, out, "no wolf on this board")
	if want := commandLine("hug msg send pig-wolf-gone", []string{"status?"}); str(r, "fix") != want {
		t.Errorf("send wolf: fix %q, want %q", str(r, "fix"), want)
	}
}

// A session whose recorded folder is a symlink into the repository works
// in it, and replies name its folder as git does, the same as the
// repository they name (k5: Canonical resolves symlinks).
func TestSessionFolderNamedAsGitDoes(t *testing.T) {
	w := newWorld(t)
	link := filepath.Join(w.root, "link-to-repoD")
	must(t, os.Symlink(w.repoD, link))
	a := w.addSession("orangutan", w.repoD, w.daemon)
	b := w.addSession("orangutan", link, w.daemon)
	r, code, out := w.cli(w.sessions["dave"], "send", "orangutan", "x")
	refused(t, w, r, code, out, "in "+w.repoD)
	e := str(r, "error")
	if !strings.Contains(e, a) || !strings.Contains(e, b+" (in "+w.repoD+")") || strings.Contains(e, link) {
		t.Errorf("the refusal should name both %s and %s in %s, never the symlink %s:\n%s", a, b, w.repoD, link, out)
	}
	noneFiled(t, w)
}

// board@coordinator is strict to the board's repository for every harness
// (crab's ruling 21:26Z; finch's review of a3c278a6): a live PiG agent of
// the coordinator's name working in another repository never gets it. With
// no coordinator session in the board's repository it is refused, naming
// that agent; with a live jcode coordinator there, that session gets it,
// and the agent elsewhere does not make the address two sessions.
func TestBoardCoordinatorNeverALiveAgentInAnotherRepo(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoD, "wolf")
	p := w.pig(w.repoE)
	r, code, out := p.cli("name", "wolf")
	isNamed(t, r, code, out, "wolf")
	r, code, out = w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	refused(t, w, r, code, out, "wolf has no jcode session in "+w.repoD)
	if e := str(r, "error"); !strings.Contains(e, p.id) || !strings.Contains(e, "another repository") {
		t.Errorf("the refusal does not name the PiG wolf %s in another repository:\n%s", p.id, out)
	}
	noneFiled(t, w)
	d := w.jcodeDaemon()
	here := w.addSession("wolf", w.repoD, w.daemon)
	r, code, out = w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	if code != 0 || str(r, "to", "session") != here || str(r, "office") != "repo" || str(r, "pushed") != "true" {
		t.Fatalf("board@coordinator with wolf live in repoD: to %q office %q pushed %q, want the jcode wolf %s, repo office, pushed (exit %d)\n%s",
			str(r, "to", "session"), str(r, "office"), str(r, "pushed"), here, code, out)
	}
	if got := d.to(here); len(got) != 1 {
		t.Errorf("the jcode wolf in repoD got %d messages, want 1", len(got))
	}
	if got := p.received(); len(got) != 0 {
		t.Errorf("the PiG wolf in repoE got %d messages, want none: %v", len(got), got)
	}
}

// The mirror case: the coordinator is a live PiG agent in the board's
// repository, and a live jcode session of its name works in another one.
// board@coordinator reaches the PiG agent; the jcode session elsewhere
// does not make the address two sessions (strict to the board's repo).
func TestBoardCoordinatorAgentInRepoBeatsJcodeElsewhere(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoD, "wolf")
	p := w.pig(w.repoD)
	r, code, out := p.cli("name", "wolf")
	isNamed(t, r, code, out, "wolf")
	there := w.addSession("wolf", w.repoE, w.daemon)
	r, code, out = w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	if code != 0 || str(r, "to", "session") != p.id || str(r, "office") != "repo" {
		t.Fatalf("board@coordinator: to %q office %q, want the PiG wolf %s in repoD, repo office, not refused for the jcode wolf %s in repoE (exit %d)\n%s",
			str(r, "to", "session"), str(r, "office"), p.id, there, code, out)
	}
}

// finch's review of 68795dfb, S1: a session of the coordinator's name
// whose owner jcode did not record, working in another repository, is not
// the board's: board@coordinator is refused, naming it.
func TestBoardCoordinatorNeverUnknownOwnerInAnotherRepo(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoD, "orangutan")
	there := w.addSession("orangutan", w.repoE, 0)
	r, code, out := w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	refused(t, w, r, code, out, "orangutan has no jcode session in "+w.repoD)
	if e := str(r, "error"); !strings.Contains(e, there) || !strings.Contains(e, "another repository") {
		t.Errorf("the refusal does not name %s (owner unknown) in another repository:\n%s", there, out)
	}
	noneFiled(t, w)
}

// S2: the coordinator's name is a live PiG agent and a live jcode session,
// both in the board's repository: two sessions, refused, both named,
// nothing filed or pushed.
func TestBoardCoordinatorAgentAndJcodeInRepoRefused(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoD, "wolf")
	p := w.pig(w.repoD)
	r, code, out := p.cli("name", "wolf")
	isNamed(t, r, code, out, "wolf")
	j := w.addSession("wolf", w.repoD, w.daemon)
	r, code, out = w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	refused(t, w, r, code, out, "wolf names two live sessions")
	if e := str(r, "error"); !strings.Contains(e, j) || !strings.Contains(e, p.id) {
		t.Errorf("the refusal does not name both the jcode wolf %s and the PiG wolf %s:\n%s", j, p.id, out)
	}
	noneFiled(t, w)
	if got := p.received(); len(got) != 0 {
		t.Errorf("the PiG wolf got %d messages, want none: %v", len(got), got)
	}
}

// S3: send NAME to a live PiG agent working under another client's root:
// clients are sealed, so it is refused as crossing, nothing filed.
func TestSendNameAgentInAnotherClientRefused(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoC)
	r, code, out := p.cli("name", "wolf")
	isNamed(t, r, code, out, "wolf")
	r, code, out = w.cli(w.sessions["alice"], "send", "wolf", "hi")
	refused(t, w, r, code, out, "another client")
	noneFiled(t, w)
	if got := p.received(); len(got) != 0 {
		t.Errorf("the PiG wolf in client other got %d messages, want none: %v", len(got), got)
	}
}

// crab's ruling 03:44: board@coordinator whose coordinator is a PiG agent
// that is not live now, working in the board's repository, is filed for
// it there (it waits, as for an ended jcode coordinator), not refused.
func TestBoardCoordinatorAgentNotLiveInRepoFiled(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoD, "wolf")
	must(t, agents.Save(w.agentsDir, agents.Agent{Name: "wolf", Harness: agents.Pig, ID: "pig-wolf-gone", PID: deadPID, Folder: w.repoD, At: w.at()}))
	r, code, out := w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	if code != 0 || str(r, "to", "session") != "pig-wolf-gone" || str(r, "office") != "repo" || str(r, "pushed") != "false" {
		t.Fatalf("board@coordinator: to %q office %q pushed %q, want filed for the PiG wolf (pig-wolf-gone) in repoD, repo office, not pushed (exit %d)\n%s",
			str(r, "to", "session"), str(r, "office"), str(r, "pushed"), code, out)
	}
}
