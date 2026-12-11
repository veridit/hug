package msg

import (
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/piginbox"
)

// cdna1t (2026-12-11 00:47Z): a fresh pig run started with HUG_USER=hugr
// whose naming hook lost the race (its run record had no session yet), so
// agents/hugr.json still names hugr's previous session, which has ended.
// The live run record is the truth for a running session: who lists it as
// hugr, a message to hugr reaches it, and it sends as hugr.
func TestFreshPigSessionOfANameWithAStaleRecordIsThatName(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	alice := w.sessions["alice"]
	// hugr's previous session: named, and no run of it is left.
	must(t, agents.Save(w.agentsDir, agents.Agent{Name: "hugr", Harness: agents.Pig, ID: "019a0000-0000-7000-8000-000000000001",
		Folder: w.repoA, PID: 999999, At: time.Now().Add(-10 * time.Hour)}))
	// The fresh run, as hug's PiG extension registers it with HUG_USER=hugr.
	fresh := w.pig(w.repoA)
	p := piginbox.Presence{PID: fresh.ext, Session: fresh.id, Name: "hugr", Cwd: w.repoA, Started: time.Now(), PPID: fresh.pid, SessionFile: fresh.file}
	_, err := piginbox.RegisterRun(w.pigDir, p)
	must(t, err)
	_, err = piginbox.Register(w.pigDir, p)
	must(t, err)

	r, code, out := w.cli(alice, "who")
	if s := whoHas(r, "hugr"); code != 0 || s == nil || str(s, "harness") != "pig" || str(s, "session") != fresh.id {
		t.Errorf("who: want hugr = pig session %s (the live run), exit %d\n%s", fresh.id, code, out)
	}
	r, code, out = w.cli(alice, "send", "hugr", "the atbme8 AMEND")
	if code != 0 || str(r, "to", "session") != fresh.id || str(r, "pushed") != "true" {
		t.Fatalf("alice -> hugr: want pushed to the fresh pig %s, exit %d\n%s", fresh.id, code, out)
	}
	if got := fresh.received(); len(got) != 1 || !strings.Contains(got[0], "the atbme8 AMEND") {
		t.Errorf("the fresh run got %q, want the message once", got)
	}
	r, code, out = fresh.cli("send", "alice", "on it")
	if code != 0 || str(r, "from", "name") != "hugr" {
		t.Fatalf("hugr -> alice: want sent from hugr, exit %d\n%s", code, out)
	}
	if got := d.to(alice); len(got) != 1 || !strings.Contains(got[0], "on it") {
		t.Errorf("pushed to alice: %q, want hugr's message once", got)
	}
}
