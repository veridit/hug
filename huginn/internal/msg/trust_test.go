package msg

import (
	"strings"
	"testing"
)

// Acceptance check 3 (4j18k7): the sender shown is the verified session
// and folder, never a passed name; a send to another client is refused
// with a fix line.

// TestSenderIsVerifiedNotClaimed: hug msg from a bash tool names its
// session in JCODE_SESSION_ID, which any process can set. It counts only
// when that session's daemon is an ancestor of hug and the session is
// running hug msg now (its open tool call). A claim of another session is
// refused; the folder shown is the session's own, not where hug was run.
func TestSenderIsVerifiedNotClaimed(t *testing.T) {
	w := newWorld(t)
	alice, bob := w.sessions["alice"], w.sessions["bob"]

	// alice runs hug msg from repoB's folder: the sender is alice, in
	// alice's folder (repoA), and the office is the client's.
	w.call(alice, "bash", map[string]any{"command": "cd " + w.repoB + " && hug msg send alfred hi"})
	w.getenv["JCODE_SESSION_ID"] = alice
	r, code, out := w.run(w.env(w.repoB), "send", "alfred", "hi")
	w.answerAll(alice)
	if code != 0 {
		t.Fatalf("send: %s", out)
	}
	if str(r, "from", "session") != alice || str(r, "from", "folder") != w.repoA || str(r, "office") != "repo" {
		t.Errorf("sender %q in %q via %q office, want alice %q in %q via repo (her session's folder, not hug's cwd)\n%s",
			str(r, "from", "session"), str(r, "from", "folder"), str(r, "office"), alice, w.repoA, out)
	}

	// alice's bash runs hug msg claiming to be bob: bob is not running hug
	// msg, so the claim is refused and nothing is filed.
	before := w.commits(w.clientOffice())
	w.call(alice, "bash", map[string]any{"command": "JCODE_SESSION_ID=" + bob + " hug msg send alfred 'from bob'"})
	w.getenv["JCODE_SESSION_ID"] = bob
	r, code, out = w.run(w.env(w.repoA), "send", "alfred", "from bob")
	w.answerAll(alice)
	refused(t, w, r, code, out, "not running hug msg")
	if got := w.commits(w.clientOffice()) + w.commits(w.repoOffice(w.repoA)); got != before+1 {
		t.Errorf("a claimed sender was filed")
	}
	if r, _, _ := w.cli(w.sessions["alfred"], "inbox"); len(list(r, "messages")) != 1 {
		t.Errorf("alfred's inbox: want only alice's verified message, got %v", r)
	}

	// A session of another daemon (not hug's ancestor) is refused too,
	// even while it runs hug msg.
	stranger := w.addSession("stranger", w.repoB, deadPID)
	w.call(stranger, "bash", map[string]any{"command": "hug msg send alice hi"})
	w.getenv["JCODE_SESSION_ID"] = stranger
	r, code, out = w.run(w.env(w.repoB), "send", "alice", "hi")
	refused(t, w, r, code, out, "daemon")

	// Under a jcode daemon with no session named: not a terminal user.
	delete(w.getenv, "JCODE_SESSION_ID")
	r, code, out = w.run(w.env(w.repoB), "send", "alice", "hi")
	refused(t, w, r, code, out, "JCODE_SESSION_ID")
}

// TestTerminalSender: hug msg run by a person in a terminal (no jcode
// daemon above it) sends as the OS user at the real folder; it cannot
// claim a session.
func TestTerminalSender(t *testing.T) {
	w := newWorld(t)
	e := w.env(w.repoB)
	e.ParentPID = func(int) int { return 0 }
	r, code, out := w.run(e, "send", "alice", "from the terminal")
	if code != 0 {
		t.Fatalf("terminal send: %s", out)
	}
	if str(r, "from", "harness") != "terminal" || str(r, "from", "session") != "" || str(r, "from", "folder") != w.repoB || str(r, "office") != "client" {
		t.Errorf("terminal sender: %s", out)
	}
	r, _, out = w.cli(w.sessions["alice"], "inbox")
	if ms := list(r, "messages"); len(ms) != 1 || str(ms[0], "from", "harness") != "terminal" {
		t.Errorf("alice's inbox: %s", out)
	}
}

// TestCrossClientRefused: phase 1 keeps each client sealed: a send to a
// session in another client, from a client to outside any client, or from
// outside into a client is refused with a fix line, and nothing is filed.
func TestCrossClientRefused(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoC, "carol")
	for _, tc := range []struct{ from, to, want string }{
		{"alice", "carol", "another client"},
		{"alice", "repoC@coordinator", "repoC"},
		{"alice", "dave", "another client"},
		{"dave", "alice", "another client"},
		{"carol", "bob", "another client"},
	} {
		r, code, out := w.cli(w.sessions[tc.from], "send", tc.to, "across")
		refused(t, w, r, code, out, tc.want)
	}
	noneFiled(t, w)
	// The fix says what to do instead, in hug msg's words.
	r, _, _ := w.cli(w.sessions["alice"], "send", "carol", "across")
	if fix := str(r, "fix"); !strings.HasPrefix(fix, "hug msg who") {
		t.Errorf("cross-client fix %q, want hug msg who (who you can reach)", fix)
	}
	// A carol in my own client wins over the one in another client.
	mine := w.addSession("carol", w.repoB, w.daemon)
	w.addSession("carol", w.repoC, w.daemon)
	r, code, out := w.cli(w.sessions["alice"], "send", "carol", "in my client")
	if code != 0 || str(r, "to", "session") != mine {
		t.Errorf("send to carol: want acme's carol %s\n%s", mine, out)
	}
}
