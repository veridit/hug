package msg

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/internal/fresh"
)

// zksqhy: hug msg sent lists the caller's own messages with a state read
// from the receipts inbox and read already use.

// sentList is hug msg sent ARGS as session sid: the items of "sent".
func sentList(t *testing.T, w *world, sid string, args ...string) []map[string]any {
	t.Helper()
	r, code, out := w.cli(sid, append([]string{"sent"}, args...)...)
	if code != 0 {
		t.Fatalf("hug msg sent %v: exit %d\n%s", args, code, out)
	}
	var items []map[string]any
	list, _ := r["sent"].([]any)
	for _, it := range list {
		items = append(items, it.(map[string]any))
	}
	return items
}

func sentIDs(items []map[string]any) []string {
	var ids []string
	for _, it := range items {
		ids = append(ids, str(it, "id"))
	}
	return ids
}

// check 1: a read, a delivered and an unread message, each with its state
// and its addressee; another sender's message is not listed; the unread one
// comes first.
func TestSentShowsReadDeliveredAndUnreadWithTheirState(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	alice, bob := w.sessions["alice"], w.sessions["bob"]
	wren := w.pig(w.repoA)
	w.userRun(wren, "wren")
	fox := w.pig(w.repoA)
	w.userRun(fox, "fox")
	w.close(bob)

	rRead, code, out := w.cli(alice, "send", "wren", "read me")
	if code != 0 {
		t.Fatalf("alice -> wren: exit %d\n%s", code, out)
	}
	idRead := str(rRead, "id")
	if _, code, out := w.runAsPig(wren, nil, "read", idRead); code != 0 {
		t.Fatalf("wren read: exit %d\n%s", code, out)
	}
	rDel, code, out := w.cli(alice, "send", "fox", "pushed to fox")
	if code != 0 || rDel["pushed"] != true {
		t.Fatalf("alice -> fox: want pushed, exit %d\n%s", code, out)
	}
	idDel := str(rDel, "id")
	rUn, code, out := w.cli(alice, "send", "bob", "bob is away")
	if code != 0 || rUn["pushed"] == true {
		t.Fatalf("alice -> closed bob: want filed, not pushed, exit %d\n%s", code, out)
	}
	idUn := str(rUn, "id")
	if _, code, out := w.cli(bob, "send", "alice", "not alice's to list"); code != 0 {
		t.Fatalf("bob -> alice: exit %d\n%s", code, out)
	}

	items := sentList(t, w, alice)
	if got, want := sentIDs(items), []string{idUn, idDel, idRead}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("hug msg sent = %v, want the unread %s first, then newest first %v", got, idUn, want)
	}
	if got, want := sentIDs(sentList(t, w, alice, "--unread")), []string{idUn, idDel}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("--unread = %v, want %v: the read one is left out, a delivered one is not read", got, want)
	}
	for i, want := range []struct{ state, to string }{{"unread", "bob"}, {"delivered", "fox"}, {"read", "wren"}} {
		if str(items[i], "state") != want.state || str(items[i], "to") != want.to || str(items[i], "age") == "" {
			t.Errorf("item %d = %v, want state %s to %s with an age", i, items[i], want.state, want.to)
		}
	}
	if got := str(items[0], "text"); !strings.HasPrefix(got, "bob is away") {
		t.Errorf("first words = %q, want the message's text", got)
	}
}

// check 2: the name went to a new member (hug team run picked it): the old
// session never reads it. The fix: line is the command that sends the text
// to the member who holds the task, the coordinator when it named no task.
func TestSentSaysNobodyWillReadAMessageToAnEarlierHolderOfTheName(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alfred")
	setTask(t, w.repoA, "k3p9d2", "wren")
	w.jcodeDaemon()
	alice := w.sessions["alice"]
	old := w.pig(w.repoA)
	w.userRun(old, "wren")
	rTask, code, out := w.cli(alice, "send", "wren", "order for the task", "--task", "k3p9d2")
	if code != 0 {
		t.Fatalf("alice -> wren: exit %d\n%s", code, out)
	}
	rPlain, code, out := w.cli(alice, "send", "wren", "order without a task")
	if code != 0 {
		t.Fatalf("alice -> wren: exit %d\n%s", code, out)
	}
	if got := sentList(t, w, alice); str(got[0], "state") != "delivered" || str(got[1], "state") != "delivered" {
		t.Fatalf("while the old wren runs the orders are delivered, got %v", got)
	}
	rRead, code, out := w.cli(alice, "send", "wren", "read before the end")
	if code != 0 {
		t.Fatalf("alice -> wren: exit %d\n%s", code, out)
	}
	if _, code, out := w.runAsPig(old, nil, "read", str(rRead, "id")); code != 0 {
		t.Fatalf("old wren read: exit %d\n%s", code, out)
	}
	// The name is picked again while the old run still lives: it still
	// reads, so its messages are not lost.
	if err := fresh.Mark(filepath.Join(w.home, "fresh"), "wren", canonical(w.repoA), w.clock.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	for _, it := range sentList(t, w, alice) {
		if str(it, "state") == "nobody will read it" {
			t.Fatalf("the old wren still runs, yet: %v", it)
		}
	}
	// fox's run ends and nobody takes the name: its message waits for the
	// next fox, as ever, so it is not "nobody will read it".
	fox := w.pig(w.repoA)
	w.userRun(fox, "fox")
	rFox, code, out := w.cli(alice, "send", "fox", "for the next fox")
	if code != 0 {
		t.Fatalf("alice -> fox: exit %d\n%s", code, out)
	}
	fox.stopExtension()
	old.stopExtension()
	w.userRun(w.pig(w.repoA), "wren")

	items := sentList(t, w, alice)
	by := map[string]map[string]any{}
	for _, it := range items {
		by[str(it, "id")] = it
	}
	if got := str(by[str(rFox, "id")], "state"); got == "nobody will read it" || got == "" {
		t.Errorf("fox's name was never picked again, so its message still waits: state %q", got)
	}
	if str(by[str(rRead, "id")], "state") != "read" {
		t.Errorf("a message the old wren read stays read: %v", by[str(rRead, "id")])
	}
	for _, id := range []string{str(rTask, "id"), str(rPlain, "id")} {
		if str(by[id], "state") != "nobody will read it" {
			t.Errorf("message %s: state %q, want nobody will read it (%v)", id, str(by[id], "state"), by[id])
		}
	}
	if got, want := str(by[str(rTask, "id")], "fix"), `hug msg send wren 'order for the task' --task k3p9d2`; got != want {
		t.Errorf("fix for the task's message = %q, want %q", got, want)
	}
	if got, want := str(by[str(rPlain, "id")], "fix"), `hug msg send board@coordinator 'order without a task'`; got != want {
		t.Errorf("fix for the message without a task = %q, want %q", got, want)
	}
	// The same in text: a line "fix: COMMAND" after the item.
	var o, e strings.Builder
	w.call(alice, "bash", map[string]any{"command": "hug msg sent"})
	w.getenv["JCODE_SESSION_ID"] = alice
	code = Main(w.env(w.repoA), []string{"sent"}, &o, &e)
	delete(w.getenv, "JCODE_SESSION_ID")
	w.answerAll(alice)
	if code != 0 || !strings.Contains(o.String(), "nobody will read it") || !strings.Contains(o.String(), "fix: hug msg send wren 'order for the task' --task k3p9d2") {
		t.Errorf("text output, exit %d:\n%s%s", code, o.String(), e.String())
	}
}

// --unread lists only what nobody read; the default is the last 20.
func TestSentUnreadAndTheDefaultLimit(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	alice, bob := w.sessions["alice"], w.sessions["bob"]
	wren := w.pig(w.repoA)
	w.userRun(wren, "wren")
	r, code, out := w.cli(alice, "send", "wren", "read me")
	if code != 0 {
		t.Fatalf("alice -> wren: exit %d\n%s", code, out)
	}
	if _, code, out := w.runAsPig(wren, nil, "read", str(r, "id")); code != 0 {
		t.Fatalf("wren read: exit %d\n%s", code, out)
	}
	w.close(bob)
	for i := 0; i < 21; i++ {
		if _, code, out := w.cli(alice, "send", "bob", "waiting"); code != 0 {
			t.Fatalf("alice -> bob: exit %d\n%s", code, out)
		}
	}
	if got := sentList(t, w, alice); len(got) != 20 {
		t.Errorf("default list has %d items, want the last 20", len(got))
	}
}

// A send that files a message for a member that is not live ends with
// next: hug msg sent; a pushed one keeps next: hug msg inbox.
func TestSendToAMemberNotLiveEndsWithNextSent(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	alice, bob := w.sessions["alice"], w.sessions["bob"]
	w.close(bob)
	r, code, out := w.cli(alice, "send", "bob", "hello")
	if code != 0 || str(r, "next") != "hug msg sent" {
		t.Errorf("send to a closed session: next = %q, want hug msg sent (exit %d)\n%s", str(r, "next"), code, out)
	}
	w.userRun(w.pig(w.repoA), "wren")
	r, code, out = w.cli(alice, "send", "wren", "hello")
	if code != 0 || str(r, "next") != "hug msg inbox" {
		t.Errorf("send to a live pig: next = %q, want hug msg inbox (exit %d)\n%s", str(r, "next"), code, out)
	}
}

// setTask commits tasks/ID.md (layout 3: ID's first letter is the folder),
// held by holder, on hug/tasks of repo, next to what is there.
func setTask(t *testing.T, repo, id, holder string) {
	t.Helper()
	file := "---\nid: " + id + "\ntitle: \"t\"\nstate: \"doing\"\nassignee: [\"" + holder + "\"]\n---\n"
	blob := strings.TrimSpace(gitIn(t, repo, file, "hash-object", "-w", "--stdin"))
	dir := strings.TrimSpace(gitIn(t, repo, "100644 blob "+blob+"\t"+id+".md\n", "mktree"))
	toml := strings.TrimSpace(git(t, repo, "rev-parse", "refs/heads/hug/tasks:hug.toml"))
	tree := strings.TrimSpace(gitIn(t, repo, "100644 blob "+toml+"\thug.toml\n040000 tree "+dir+"\t"+id[:1]+"\n", "mktree"))
	commit := strings.TrimSpace(git(t, repo, "commit-tree", tree, "-m", "task "+id))
	git(t, repo, "update-ref", "refs/heads/hug/tasks", commit)
}
