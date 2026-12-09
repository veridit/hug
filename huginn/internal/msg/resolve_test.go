package msg

import (
	"strings"
	"testing"
)

// 85a5ht: a name reaches the right live session: one in the board's
// repository that can receive now, never a dead one, never a same-named
// one in another repository; two candidates are refused, and the sender
// is told which it chose.

// manyDead makes n sessions of name newer than every session before them,
// owned by a daemon that does not run (as jcode left them when daemon
// 68257 went away): a third closed outside any repository, a third still
// Active in repoD, a third still Active outside any repository. It
// returns the newest.
func (w *world) manyDead(name string, n int) string {
	var newest string
	for i := 0; i < n; i++ {
		switch i % 3 {
		case 0:
			newest = w.addSession(name, w.loose, deadPID)
			w.close(newest)
		case 1:
			newest = w.addSession(name, w.repoD, deadPID)
		default:
			newest = w.addSession(name, w.loose, deadPID)
		}
	}
	return newest
}

// Check 1 (PiG in seid-lang, Jørgen 2026-12-09 13:07Z): the live
// orangutan, older than 25 orangutan sessions on a dead daemon, is the
// one hug msg send orangutan pushes to, in its repository's office.
func TestNameLiveBeatsNewerDead(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	live := w.addSession("orangutan", w.repoD, w.daemon)
	newest := w.manyDead("orangutan", 25)
	r, code, out := w.cli(w.sessions["dave"], "send", "orangutan", "status?")
	if code != 0 || str(r, "to", "session") != live {
		t.Fatalf("send orangutan: to %q, want the live orangutan %s (exit %d)\n%s", str(r, "to", "session"), live, code, out)
	}
	if str(r, "office") != "repo" || str(r, "pushed") != "true" {
		t.Errorf("send orangutan: office %q pushed %q, want the repo office, pushed\n%s", str(r, "office"), str(r, "pushed"), out)
	}
	if !strings.Contains(str(r, "message"), live) {
		t.Errorf("the reply does not say which session it chose (%s):\n%s", live, out)
	}
	if got := d.to(live); len(got) != 1 {
		t.Errorf("the live orangutan's daemon got %d messages, want 1", len(got))
	}
	if got := d.to(newest); len(got) != 0 {
		t.Errorf("the dead orangutan %s got %d messages", newest, len(got))
	}
}

// Check 2: board@coordinator resolves the same way.
func TestBoardCoordinatorLiveBeatsNewerDead(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	setCoordinator(t, w.repoD, "orangutan")
	live := w.addSession("orangutan", w.repoD, w.daemon)
	w.manyDead("orangutan", 25)
	r, code, out := w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	if code != 0 || str(r, "to", "session") != live || str(r, "office") != "repo" || str(r, "pushed") != "true" {
		t.Fatalf("board@coordinator: to %q office %q pushed %q, want the live orangutan %s, repo office, pushed (exit %d)\n%s",
			str(r, "to", "session"), str(r, "office"), str(r, "pushed"), live, code, out)
	}
	if got := d.to(live); len(got) != 1 {
		t.Errorf("the live orangutan's daemon got %d messages, want 1", len(got))
	}
}

// Two live sessions of the name in the board's repository: the address is
// two sessions, so it is refused, both named, and nothing is filed.
func TestNameTwoLiveInRepoRefused(t *testing.T) {
	w := newWorld(t)
	a := w.addSession("orangutan", w.repoD, w.daemon)
	b := w.addSession("orangutan", w.repoD, w.daemon)
	setCoordinator(t, w.repoD, "orangutan")
	for _, to := range []string{"orangutan", "board@coordinator"} {
		r, code, out := w.cli(w.sessions["dave"], "send", to, "x")
		refused(t, w, r, code, out, "orangutan")
		if e := str(r, "error"); !strings.Contains(e, a) || !strings.Contains(e, b) {
			t.Errorf("send %s: the refusal does not name both live sessions %s and %s:\n%s", to, a, b, out)
		}
	}
	noneFiled(t, w)
}

// The board's coordinator has no live session in the board's repository,
// only a same-named live one in another repository: board@coordinator
// never reaches that one; it is filed for the coordinator's next session
// in the board's repository, not pushed, and the reply says so.
func TestBoardCoordinatorNeverAnotherRepo(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	setCoordinator(t, w.repoD, "orangutan")
	ended := w.addSession("orangutan", w.repoD, w.daemon)
	w.close(ended)
	elsewhere := w.addSession("orangutan", w.repoE, w.daemon)
	r, code, out := w.cli(w.sessions["dave"], "send", "board@coordinator", "status?")
	if code != 0 || str(r, "to", "session") != ended || str(r, "office") != "repo" || str(r, "pushed") != "false" {
		t.Fatalf("board@coordinator: to %q office %q pushed %q, want filed for orangutan in repoD (%s), repo office, not pushed (exit %d)\n%s",
			str(r, "to", "session"), str(r, "office"), str(r, "pushed"), ended, code, out)
	}
	if got := d.to(elsewhere); len(got) != 0 {
		t.Errorf("the orangutan in another repository got %d messages", len(got))
	}
	if m := str(r, "message"); !strings.Contains(m, "not pushed") {
		t.Errorf("the reply does not say it was not pushed:\n%s", out)
	}
}

// crab's ruling 1 (21:26Z): hug msg send NAME is cross-project by design.
// With no NAME in the sender's repository, the one live NAME in reach gets
// it, and the reply names that session's repository; two live ones there
// are refused, each named.
func TestNameOutsideRepoOnlyWhenOne(t *testing.T) {
	w := newWorld(t)
	x := w.addSession("orangutan", w.repoE, w.daemon)
	r, code, out := w.cli(w.sessions["dave"], "send", "orangutan", "hi")
	if code != 0 || str(r, "to", "session") != x || !strings.Contains(str(r, "message"), w.repoE) {
		t.Fatalf("send orangutan: to %q, want %s with its repository %s named (exit %d)\n%s", str(r, "to", "session"), x, w.repoE, code, out)
	}
	before := w.commits(w.globalOffice())
	y := w.addSession("orangutan", w.repoE, w.daemon)
	r, code, out = w.cli(w.sessions["dave"], "send", "orangutan", "hi")
	refused(t, w, r, code, out, "orangutan")
	if e := str(r, "error"); !strings.Contains(e, x) || !strings.Contains(e, y) {
		t.Errorf("the refusal does not name both live orangutans %s and %s:\n%s", x, y, out)
	}
	if n := w.commits(w.globalOffice()); n != before {
		t.Errorf("a refused send filed: %d commits, want %d", n, before)
	}
}
