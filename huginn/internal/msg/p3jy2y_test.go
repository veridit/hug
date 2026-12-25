package msg

import (
	"bytes"
	"strings"
	"testing"
)

// p3jy2y: one hug msg send reaches several names (a,b,c) or every live member
// of the board (board@team), one message each, one receipt line each; a
// refusal is per recipient and never silent.

func receipts(r map[string]any, key string) []map[string]any {
	var out []map[string]any
	vs, _ := r[key].([]any)
	for _, v := range vs {
		if m, ok := v.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// Check 1: send a,b,c: one message and one receipt per recipient.
func TestSendToSeveralNamesFilesOneMessageEach(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	bob, alfred := w.sessions["bob"], w.sessions["alfred"]
	r, code, out := w.cli(w.sessions["alice"], "send", "bob,alfred", "standup at ten")
	if code != 0 {
		t.Fatalf("send bob,alfred: exit %d\n%s", code, out)
	}
	sent := list(r, "sent")
	if len(sent) != 2 || str(sent[0], "to", "name") != "bob" || str(sent[1], "to", "name") != "alfred" || str(sent[0], "id") == str(sent[1], "id") || str(sent[0], "id") == "" {
		t.Fatalf("sent = %v, want two receipts (bob, alfred) with their own ids\n%s", sent, out)
	}
	if len(list(r, "refused")) != 0 {
		t.Fatalf("refused = %v, want none\n%s", list(r, "refused"), out)
	}
	if got := d.to(bob); len(got) != 1 {
		t.Errorf("bob's session got %d messages, want 1", len(got))
	}
	if got := d.to(alfred); len(got) != 1 {
		t.Errorf("alfred's session got %d messages, want 1", len(got))
	}
}

// One refusal in three: the other two are sent, the refusal is named with its
// own fix, and the exit code is 1.
func TestSendToSeveralWithOneRefusedStillSendsTheOthers(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	r, code, out := w.cli(w.sessions["alice"], "send", "bob,carol,alfred", "standup at ten")
	if code != 1 {
		t.Fatalf("exit %d, want 1 (carol is refused)\n%s", code, out)
	}
	sent, refused := list(r, "sent"), list(r, "refused")
	if len(sent) != 2 || len(refused) != 1 {
		t.Fatalf("sent %d, refused %d, want 2 and 1\n%s", len(sent), len(refused), out)
	}
	if str(refused[0], "to") != "carol" || !strings.Contains(str(refused[0], "error"), "another client") || str(refused[0], "fix") == "" {
		t.Fatalf("refused[0] = %v, want carol, another client, with a fix\n%s", refused[0], out)
	}
	if len(d.to(w.sessions["bob"])) != 1 || len(d.to(w.sessions["alfred"])) != 1 || len(d.to(w.sessions["carol"])) != 0 {
		t.Errorf("deliveries bob %d alfred %d carol %d, want 1 1 0", len(d.to(w.sessions["bob"])), len(d.to(w.sessions["alfred"])), len(d.to(w.sessions["carol"])))
	}
}

// A name twice is one message, and the receipt says so.
func TestSendToSeveralNamesSendsAnAddresseeOnce(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	r, code, out := w.cli(w.sessions["alice"], "send", "bob,bob", "once")
	if code != 0 || len(list(r, "sent")) != 1 || len(d.to(w.sessions["bob"])) != 1 {
		t.Fatalf("send bob,bob: exit %d, %d receipts, %d deliveries, want 0, 1, 1\n%s", code, len(list(r, "sent")), len(d.to(w.sessions["bob"])), out)
	}
	if !strings.Contains(str(r, "message"), "bob twice") {
		t.Errorf("the receipt does not say bob was named twice: %q", str(r, "message"))
	}
}

// An empty element (a trailing comma) is a mistake in the call: exit 2, nothing sent.
func TestSendToSeveralWithAnEmptyElementIsRefusedWholeAsAUsageError(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	_, code, out := w.cli(w.sessions["alice"], "send", "bob,,alfred", "x")
	if code != 2 || len(d.to(w.sessions["bob"]))+len(d.to(w.sessions["alfred"])) != 0 {
		t.Fatalf("exit %d, want 2 and nothing sent\n%s", code, out)
	}
}

// Check 2: board@team reaches each live member of this board once, a member
// that is just starting included, never the sender, never another board's.
func TestSendToTheBoardReachesEachLiveMemberOnce(t *testing.T) {
	w := newWorld(t)
	w.teamLiveFile("panda", w.repoA)
	w.teamLiveFile("wren", w.repoA)
	w.teamLiveFile("alice", w.repoA) // the sender's own run
	w.teamLiveFile("zed", w.repoB)   // another board
	r, code, out := w.cli(w.sessions["alice"], "send", "board@team", "release freeze")
	if code != 0 {
		t.Fatalf("send board@team: exit %d\n%s", code, out)
	}
	var names []string
	for _, s := range list(r, "sent") {
		names = append(names, str(s, "to", "name"))
	}
	if strings.Join(names, ",") != "panda,wren" {
		t.Fatalf("reached %v, want [panda wren] (not alice, not zed)\n%s", names, out)
	}
	for _, s := range list(r, "sent") {
		if str(s, "to", "harness") != "team" || !strings.HasPrefix(str(s, "message"), "filed for ") {
			t.Errorf("receipt %v: want a starting team member, filed for it", s)
		}
	}
}

// No live member on the board: refused with the fix, nothing filed.
func TestSendToTheBoardWithNoLiveMemberIsRefused(t *testing.T) {
	w := newWorld(t)
	w.teamLiveFile("zed", w.repoB)
	before := w.commits(w.repoOffice(w.repoA))
	_, code, out := w.cli(w.sessions["alice"], "send", "board@team", "anyone?")
	if code != 1 || !strings.Contains(out, "no live member") || !strings.Contains(out, "hug team ls") {
		t.Fatalf("exit %d, want 1 naming no live member and hug team ls\n%s", code, out)
	}
	if after := w.commits(w.repoOffice(w.repoA)); after != before {
		t.Fatalf("a message was filed: commits %d -> %d", before, after)
	}
}

// The board and a name together: a name that is also on the board is sent once.
func TestSendToANameAndTheBoardSendsOncePerMember(t *testing.T) {
	w := newWorld(t)
	w.teamLiveFile("panda", w.repoA)
	r, code, out := w.cli(w.sessions["alice"], "send", "panda,board@team", "hi")
	if code != 0 || len(list(r, "sent")) != 1 {
		t.Fatalf("exit %d, %d receipts, want 0 and 1\n%s", code, len(list(r, "sent")), out)
	}
}

// The text form: a first line with the count, one line per recipient, the
// refused with their fix.
func TestSendToSeveralPrintsOneLinePerRecipient(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	sid := w.sessions["alice"]
	w.call(sid, "bash", map[string]any{"command": "cd " + w.folder[sid] + " && hug msg send", "intent": "msg"})
	defer w.answerAll(sid)
	w.getenv["JCODE_SESSION_ID"] = sid
	defer delete(w.getenv, "JCODE_SESSION_ID")
	var out, errw bytes.Buffer
	code := Main(w.env(w.folder[sid]), []string{"send", "bob,carol,alfred", "hello"}, &out, &errw)
	text := out.String()
	for _, want := range []string{"sent 2 of 3", "bob", "alfred", "refused carol", "fix: "} {
		if !strings.Contains(text, want) {
			t.Errorf("the text receipt lacks %q:\n%s", want, text)
		}
	}
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
}
