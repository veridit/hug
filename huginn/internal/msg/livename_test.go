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

// userRun registers run r as hug's PiG extension does for HUG_USER=name.
func (w *world) userRun(r *pigRun, name string) {
	w.t.Helper()
	p := piginbox.Presence{PID: r.ext, Session: r.id, Name: name, Cwd: r.folder, Started: time.Now(), PPID: r.pid, SessionFile: r.file}
	_, err := piginbox.RegisterRun(w.pigDir, p)
	must(w.t, err)
	_, err = piginbox.Register(w.pigDir, p)
	must(w.t, err)
}

// The run record's name gives way: to a live session hug's records name
// so, to a name the session chose itself, and to a second run of the same
// HUG_USER (two are refused as ever, never guessed). And a name a run
// holds by HUG_USER is not free for another agent to take.
func TestHugUserNameGivesWayAndIsNotFree(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]

	// fox chose its name and runs; a newer run started with HUG_USER=fox.
	fox := w.pig(w.repoA)
	r, code, out := fox.cli("name", "fox")
	isNamed(t, r, code, out, "fox")
	w.userRun(w.pig(w.repoA), "fox")
	r, code, out = w.cli(alice, "send", "fox", "to the one that chose it")
	if code != 0 || str(r, "to", "session") != fox.id {
		t.Errorf("alice -> fox: want the live recorded fox %s, exit %d\n%s", fox.id, code, out)
	}

	// owl named itself owl, though started with HUG_USER=kite: it is owl.
	owl := w.pig(w.repoA)
	w.userRun(owl, "kite")
	r, code, out = owl.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	r, code, out = w.cli(alice, "who")
	if s := whoHas(r, "kite"); s != nil {
		t.Errorf("who lists kite for a session named owl\n%s", out)
	}
	if r, code, out = w.cli(alice, "send", "kite", "are you kite?"); str(r, "to", "session") == owl.id {
		t.Errorf("alice -> kite reached owl %s, a session that named itself owl, exit %d\n%s", owl.id, code, out)
	}

	// Two runs with HUG_USER=wren and no record of wren: neither is wren.
	a, b := w.pig(w.repoA), w.pig(w.repoA)
	w.userRun(a, "wren")
	w.userRun(b, "wren")
	r, code, out = w.cli(alice, "who")
	if s := whoHas(r, "wren"); s != nil {
		t.Errorf("who names one of two HUG_USER=wren runs wren\n%s", out)
	}
	if r, code, out = w.cli(alice, "send", "wren", "which one?"); code == 0 && str(r, "pushed") == "true" {
		t.Errorf("alice -> wren with two HUG_USER=wren runs: pushed to %s, want no guess\n%s", str(r, "to", "session"), out)
	}
	if len(a.received())+len(b.received()) != 0 {
		t.Errorf("a HUG_USER=wren run got a message: %q %q", a.received(), b.received())
	}

	// hugr runs by HUG_USER only: another pig cannot take the name.
	hugr := w.pig(w.repoA)
	w.userRun(hugr, "hugr")
	other := w.pig(w.repoB)
	if r, code, out = other.cli("name", "hugr"); code == 0 || !strings.Contains(str(r, "error"), "hugr is the name of a live PiG session "+hugr.id) {
		t.Errorf("another pig names itself hugr while hugr runs: want refused, exit %d\n%s", code, out)
	}
	// hugr sends as hugr, and naming itself hugr is a no-op that records it.
	if r, code, out = hugr.cli("name", "hugr"); code != 0 {
		t.Errorf("hugr names itself hugr: exit %d\n%s", code, out)
	}
	if rec, ok := agents.Load(w.agentsDir, "hugr"); !ok || rec.ID != hugr.id {
		t.Errorf("agents record of hugr = %+v, want session %s", rec, hugr.id)
	}
}
