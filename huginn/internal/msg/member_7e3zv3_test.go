package msg

import (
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
