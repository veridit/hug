package msg

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// 0971dm: hug's PiG extension runs in its own process (pig's Go extension
// cell); when that process ends while the pig run goes on (hugr's pkill
// pattern 0 ended it), the session must keep its link: its hug msg from
// the shell and its msg_* over MCP still verify it, and a message to it is
// filed for its inbox with a receipt that says why it was not pushed and
// what restores that (/reload in that pig, or pig --session ID). Before,
// hug removed the run's record and both directions refused.
func TestPigSessionKeepsItsLinkWhenItsExtensionStops(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoA)
	r, code, out := p.cli("name", "kite")
	isNamed(t, r, code, out, "kite")
	p.stopExtension()

	// Sending: from its shell, and over MCP from its hug mcp. Its shell is
	// told what stopped and what restores it (finch's H4).
	if r, code, out = p.cli("who"); code != 0 || str(r, "me", "name") != "kite" {
		t.Errorf("hug msg who from the PiG session whose extension stopped: exit %d, me %q, want kite\n%s", code, str(r, "me", "name"), out)
	} else if n := str(r, "note"); !strings.Contains(n, "/reload") || !strings.Contains(n, "hug msg inbox") {
		t.Errorf("hug msg from that session's shell does not say the extension stopped (/reload, hug msg inbox): note %q", n)
	}
	pm := w.mcpUnder(p.pid)
	if r, isErr, out := p.mcp(pm, "msg_who", map[string]any{"cwd": w.repoA}); isErr || str(r, "me", "name") != "kite" {
		t.Errorf("msg_who over MCP from that session: me %q, want kite\n%s", str(r, "me", "name"), out)
	}

	// Receiving: filed, not pushed, and the reply says why and what restores it.
	r, code, out = w.cli(w.sessions["alice"], "send", "kite", "status?")
	if code != 0 || str(r, "pushed") != "false" {
		t.Fatalf("send to kite: exit %d, pushed %q, want filed and not pushed\n%s", code, str(r, "pushed"), out)
	}
	if m := str(r, "message"); !strings.Contains(m, "/reload") || !strings.Contains(m, "pig --session "+p.id) {
		t.Errorf("the reply does not say what restores pushing (/reload, pig --session %s):\n%s", p.id, out)
	}
	if got := p.received(); len(got) != 0 {
		t.Errorf("something was handed to the stopped extension: %v", got)
	}
	// And kite finds it in its inbox.
	if r, code, out = p.cli("inbox"); code != 0 || !strings.Contains(out, "status?") {
		t.Errorf("kite's inbox does not have the message: exit %d\n%s", code, out)
	}
}

// finch's H5 (0971dm): a PiG session hug cannot verify at all (no run of it
// is recorded: an older extension that stopped, or none loaded) is refused
// from its shell and over MCP alike, and each refusal names what works
// there, never the other route: before, the shell's fix said msg_who and
// msg_who's fix said hug msg in a terminal.
func TestUnverifiablePigSessionRefusalsNameWhatWorks(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoA)
	p.stopExtension()
	os.Remove(filepath.Join(w.pigDir, "hug", "runs", strconv.Itoa(p.ext)+".json")) // no record of the run left
	r, code, out := p.cli("who")
	if code == 0 {
		t.Fatalf("hug msg who from an unverifiable PiG session: exit 0\n%s", out)
	}
	shellFix := str(r, "fix")
	pm := w.mcpUnderPig(p.pid)
	r, isErr, out2 := p.mcp(pm, "msg_who", map[string]any{"cwd": w.repoA})
	if !isErr {
		t.Fatalf("msg_who from an unverifiable PiG session: not refused\n%s", out2)
	}
	mcpFix := str(r, "fix")
	// The shell has the session's id (PI_SESSION_ID), so its fix is the
	// command itself (finch's F19); pig gives its hug mcp no session id.
	if !strings.Contains(shellFix, "pig --session "+p.id) {
		t.Errorf("the shell's refusal does not name its own session (pig --session %s): fix %q", p.id, shellFix)
	}
	for _, c := range []struct{ route, fix, other string }{{"its shell", shellFix, "msg_"}, {"MCP", mcpFix, "hug msg"}} {
		if !strings.Contains(c.fix, "/reload") || !strings.Contains(c.fix, "pig --session") {
			t.Errorf("the refusal from %s does not name what restores the link (/reload, pig --session): fix %q", c.route, c.fix)
		}
		if strings.Contains(c.fix, c.other) {
			t.Errorf("the refusal from %s sends the agent to the other route (%s): fix %q", c.route, c.other, c.fix)
		}
	}
}

// finch's H3 (0971dm): the session a stopped extension recorded is the one
// its pig ran then; a pig that moved to another session since (new,
// resume, fork in the same process) cannot be verified, and the refusal
// names what restores the link, not the shell it came from.
func TestPigThatChangedSessionAfterItsExtensionStopped(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoA)
	p.stopExtension()
	r, code, out := w.runAs(p.pid, p.folder, p.env(map[string]string{"PI_SESSION_ID": "019b0000-0000-7000-8000-999999999999"}), "who")
	if code == 0 {
		t.Fatalf("hug msg who from a pig that changed session after its extension stopped: exit 0, want refused\n%s", out)
	}
	if fix := str(r, "fix"); !strings.Contains(fix, "/reload") || strings.Contains(fix, "msg_") || strings.Contains(fix, "own bash tool") {
		t.Errorf("the refusal does not name /reload, or sends the agent to another route: fix %q", fix)
	}
}

// A session whose extension runs is told nothing.
func TestNoStoppedExtensionNoteWhileItRuns(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	p := w.pig(w.repoA)
	if r, code, out := p.cli("who"); code != 0 || str(r, "note") != "" {
		t.Errorf("hug msg who from a PiG session whose extension runs: exit %d, note %q, want none\n%s", code, str(r, "note"), out)
	}
}

// Without --json the note is a line of its own, before next.
func TestNotePrintedAsText(t *testing.T) {
	var b strings.Builder
	printText(&b, Reply{"message": "sent", "note": "hug's PiG extension stopped", "next": "hug msg inbox"})
	if got, want := b.String(), "sent\nnote: hug's PiG extension stopped\nnext: hug msg inbox\n"; got != want {
		t.Errorf("printText:\n%q\nwant\n%q", got, want)
	}
}
