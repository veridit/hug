package msg

import (
	"os"
	"strings"
	"testing"
)

// 7e3zv3 (1 January, sheep): hug task take --as NAME from a member's PiG
// session renamed the session (cli.agentTaker -> NameAgent), so hug msg knew
// it as profmember and the foreman's messages to sheep were filed for a
// member "that is starting". The name hug team run gave the session stands
// until hug msg name changes it; a take says who writes, not who the session is.
func TestTaskAsNameDoesNotRenameAMembersSession(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	alice := w.sessions["alice"]
	p := w.pig(w.repoA)
	w.userRun(p, "sheep")
	if r, code, out := w.cli(alice, "who"); code != 0 || whoHas(r, "sheep") == nil {
		t.Fatalf("who before: sheep is not listed, exit %d\n%s", code, out)
	}
	p.cli("who") // its first contact: hug records the name sheep
	e := w.env(w.repoA)
	if _, err := e.NameAgent("pig", p.id, "profmember"); err != nil {
		t.Fatalf("a take as profmember was refused: %v", err)
	}
	r, code, out := w.cli(alice, "who")
	if s := whoHas(r, "sheep"); code != 0 || s == nil || str(s, "session") != p.id {
		t.Errorf("who after a take --as profmember: sheep is not the session %s, exit %d\n%s", p.id, code, out)
	}
	if s := whoHas(r, "profmember"); s != nil {
		t.Errorf("who lists the member's session as profmember:\n%s", out)
	}
	if got := e.AgentName("pig", p.id); got != "sheep" {
		t.Errorf("AgentName = %q, want sheep", got)
	}
	// A message to sheep reaches the session.
	r, code, out = w.cli(alice, "send", "sheep", "from the foreman")
	if code != 0 || str(r, "to", "session") != p.id || str(r, "pushed") != "true" {
		t.Errorf("alice -> sheep: want pushed to %s, exit %d\n%s", p.id, code, out)
	}
	// hug msg name is the one command that renames.
	if r, code, out := p.cli("name", "woolly"); code != 0 || str(r, "name") != "woolly" {
		t.Errorf("hug msg name woolly: exit %d\n%s", code, out)
	}
}

// 7e3zv3 check 2: sheep's hug team run is live, and its PiG session runs under
// another name (renamed by hug msg name, or by an older hug). A message to
// sheep is filed "for a member that is starting" and nobody is told: the sender
// must read that a live session of the member did not get it, and the command
// that reaches it.
func TestMessageToAMemberWhoseSessionRunsUnderAnotherNameIsTold(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	w.teamLiveFile("sheep", w.repoA)
	p := w.pig(w.repoA)
	w.parents[p.pid] = os.Getpid() // the session is a child of the member's hug team run
	w.userRun(p, "profmember")
	r, code, out := w.cli(w.sessions["alice"], "send", "sheep", "from the foreman")
	if code != 0 {
		t.Fatalf("send: exit %d\n%s", code, out)
	}
	msg := str(r, "message")
	if strings.Contains(msg, "that is starting") {
		t.Errorf("the sender is told the member is starting, but its session %s runs as profmember:\n%s", p.id, out)
	}
	for _, want := range []string{"profmember", "did not get it", "hug msg send profmember"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the sender's line misses %q:\n%s", want, msg)
		}
	}
	if str(r, "live_under") != "profmember" {
		t.Errorf("live_under = %q, want profmember:\n%s", str(r, "live_under"), out)
	}
}
