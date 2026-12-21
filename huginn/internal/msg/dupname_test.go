package msg

import (
	"regexp"
	"strings"
	"testing"
)

var anyID = regexp.MustCompile(`session_[a-z0-9]+_\d+_[0-9a-f]+|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// sqmry3 ruling 2: one live NAME in the sender's repository wins over a live
// NAME elsewhere, whichever harness either is (the help says so).
func TestSendNameInMyRepoBeatsPigNamedElsewhere(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoE) // named first: a PiG session cannot take a live jcode session's name
	r, code, out := p.cli("name", "lion")
	isNamed(t, r, code, out, "lion")
	here := w.addSession("lion", w.repoD, w.daemon)
	r, code, out = w.cli(w.sessions["dave"], "send", "lion", "hi")
	if code != 0 || str(r, "to", "session") != here {
		t.Fatalf("send lion from repoD: to %q (exit %d), want the jcode lion %s in repoD, not a refusal for the PiG lion %s in repoE\n%s", str(r, "to", "session"), code, here, p.id, out)
	}
}

func TestSendNameInMyRepoPigBeatsJcodeElsewhere(t *testing.T) {
	w := newWorld(t)
	p := w.pig(w.repoD)
	r, code, out := p.cli("name", "lion")
	isNamed(t, r, code, out, "lion")
	there := w.addSession("lion", w.repoE, w.daemon)
	r, code, out = w.cli(w.sessions["dave"], "send", "lion", "hi")
	if code != 0 || str(r, "to", "session") != p.id {
		t.Fatalf("send lion from repoD: to %q (exit %d), want the PiG lion %s in repoD, not a refusal for the jcode lion %s in repoE\n%s", str(r, "to", "session"), code, p.id, there, out)
	}
}

// Ruling 3: two live NAME and none in my repository: refused, and the
// refusal's address (NAME@REPO or the session id) delivers.
func TestSendNameTwoElsewhereRefusedWithWorkingAddresses(t *testing.T) {
	w := newWorld(t)
	w.initRepo(w.loose + "/repoF")
	p := w.pig(w.loose + "/repoF")
	r, code, out := p.cli("name", "lion")
	isNamed(t, r, code, out, "lion")
	j := w.addSession("lion", w.repoE, w.daemon)
	r, code, out = w.cli(w.sessions["dave"], "send", "lion", "hi")
	refused(t, w, r, code, out, "lion names two live sessions")
	for _, id := range []string{j, p.id} {
		if !strings.Contains(str(r, "error"), id) {
			t.Errorf("the refusal does not name %s:\n%s", id, out)
		}
	}
	noneFiled(t, w)
	if !strings.Contains(str(r, "fix"), "lion@repoE") && !anyID.MatchString(str(r, "fix")) {
		t.Fatalf("the fix line gives no address (lion@repoE or a session id): %q", str(r, "fix"))
	}
	r, code, out = w.cli(w.sessions["dave"], "send", "lion@repoE", "hi")
	if code != 0 || str(r, "to", "session") != j {
		t.Errorf("send lion@repoE: to %q (exit %d), want the jcode lion %s\n%s", str(r, "to", "session"), code, j, out)
	}
	r, code, out = w.cli(w.sessions["dave"], "send", p.id, "hi")
	if code != 0 || str(r, "to", "session") != p.id {
		t.Errorf("send %s (the PiG lion's id): to %q (exit %d)\n%s", p.id, str(r, "to", "session"), code, out)
	}
	r, code, out = w.cli(w.sessions["dave"], "send", j, "hi")
	if code != 0 || str(r, "to", "session") != j {
		t.Errorf("send %s (the jcode lion's id): to %q (exit %d)\n%s", j, str(r, "to", "session"), code, out)
	}
}

// Two live NAME in my own repository: refused, never guessed; the fix line
// names an id that delivers.
func TestSendNameTwoInMyRepoRefusedWithID(t *testing.T) {
	w := newWorld(t)
	a := w.addSession("lion", w.repoD, w.daemon)
	b := w.addSession("lion", w.repoD, w.daemon)
	r, code, out := w.cli(w.sessions["dave"], "send", "lion", "hi")
	refused(t, w, r, code, out, "lion names 2 live")
	id := anyID.FindString(str(r, "fix"))
	if id != a && id != b {
		t.Fatalf("the fix line gives no id of %s or %s: %q", a, b, str(r, "fix"))
	}
	r, code, out = w.cli(w.sessions["dave"], "send", id, "hi")
	if code != 0 || str(r, "to", "session") != id {
		t.Errorf("send %s: to %q (exit %d)\n%s", id, str(r, "to", "session"), code, out)
	}
}
