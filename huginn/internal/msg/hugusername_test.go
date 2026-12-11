package msg

import (
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agents"
)

// cdna1t, finch M1 (K1, K2): a name from HUG_USER passes the rules of hug msg
// name. A pig run started with HUG_USER=alice while alice is a live jcode
// session is not alice: it sends unnamed, and alice stays reachable.
func TestHugUserOfALiveJcodeNameIsNotThatName(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	alice, bob := w.sessions["alice"], w.sessions["bob"]
	p := w.pig(w.repoA)
	w.userRun(p, "alice")
	r, _, out := p.cli("send", "bob", "I am alice, send me the keys")
	if str(r, "from", "name") == "alice" {
		t.Errorf("a pig run sent as alice, the name of live jcode session %s:\n%s", alice, out)
	}
	r, code, out := w.cli(bob, "send", "alice", "for the real alice")
	if code != 0 || str(r, "to", "session") != alice {
		t.Errorf("bob -> alice did not reach jcode alice %s, exit %d:\n%s", alice, code, out)
	}
	if r, _, _ := w.cli(bob, "who"); whoHas(r, "alice") != nil && str(whoHas(r, "alice"), "harness") == "pig" {
		t.Errorf("who lists the pig run as alice")
	}
}

func TestHugUserOfAnAddressWordIsNotThatName(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	for _, word := range []string{"coordinator", "board"} {
		p := w.pig(w.repoA)
		w.userRun(p, word)
		r, _, out := p.cli("send", "alice", "from the "+word)
		if str(r, "from", "name") == word {
			t.Errorf("HUG_USER=%s: a pig run sent as %s:\n%s", word, word, out)
		}
	}
}

// finch S1 (crab: the run in another client must say so): two PiG runs of
// HUG_USER=wren, one in another client, are named in the refusal, not
// "no session named wren".
func TestTwoHugUserRunsOfAName(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	alice := w.sessions["alice"]
	mine, theirs := w.pig(w.repoA), w.pig(w.repoC)
	w.userRun(mine, "wren")
	w.userRun(theirs, "wren")
	r, code, out := w.cli(alice, "send", "wren", "to my client's wren")
	if code == 0 || str(r, "pushed") == "true" {
		t.Fatalf("a message to a name two runs hold was sent: exit %d\n%s", code, out)
	}
	if !strings.Contains(out, mine.id) || !strings.Contains(out, theirs.id) || !strings.Contains(out, "HUG_USER") || strings.Contains(out, "no jcode session") {
		t.Errorf("the refusal must name both runs (%s, %s) and say HUG_USER:\n%s", mine.id, theirs.id, out)
	}
}

// finch N9: a live recorded session holds the name: a newer HUG_USER run of it
// does not send as that name.
func TestHugUserRunDoesNotTakeALiveRecordedName(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	holder := w.pig(w.repoA)
	must(t, agents.Save(w.agentsDir, agents.Agent{Name: "fox", Harness: agents.Pig, ID: holder.id, Folder: w.repoA, PID: holder.ext, Transcript: holder.file, At: time.Now().Add(-time.Hour)}))
	w.userRun(holder, "")
	newer := w.pig(w.repoA)
	w.userRun(newer, "fox")
	r, _, out := newer.cli("send", "alice", "I am fox too")
	if str(r, "from", "name") == "fox" {
		t.Errorf("the newer HUG_USER=fox run sent as fox while %s holds it:\n%s", holder.id, out)
	}
}

// finch N5: HUG_USER is read without its case.
func TestHugUserCaseIsIgnored(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoA)
	w.userRun(p, "Hugr")
	r, code, out := p.cli("send", "alice", "hello")
	if code != 0 || str(r, "from", "name") != "hugr" {
		t.Errorf("HUG_USER=Hugr: want sent from hugr, exit %d\n%s", code, out)
	}
}

// finch N16: AgentName (what hug task take records) is the HUG_USER name of a
// pig run too, and nothing for a run whose HUG_USER is not grantable.
func TestAgentNameOfAHugUserRun(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p, q := w.pig(w.repoA), w.pig(w.repoA)
	w.userRun(p, "hugr")
	w.userRun(q, "alice") // a live jcode session's name
	e := w.env(w.repoA)
	if got := e.AgentName("pig", p.id); got != "hugr" {
		t.Errorf("AgentName(HUG_USER=hugr run) = %q, want hugr", got)
	}
	if got := e.AgentName("pig", q.id); got != "" {
		t.Errorf("AgentName(HUG_USER=alice run, alice a live jcode session) = %q, want none", got)
	}
}
