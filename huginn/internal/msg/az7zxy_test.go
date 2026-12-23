package msg

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/internal/fresh"
)

// az7zxy: wren (a pig run) is sent an order, ends; a new run starts as wren.
// It returns the new run and the id of the order.
func wrenSucceeded(t *testing.T, w *world) (*pigRun, string) {
	t.Helper()
	w.jcodeDaemon()
	old := w.pig(w.repoA)
	w.userRun(old, "wren")
	r, code, out := w.cli(w.sessions["alice"], "send", "wren", "order for the task of the old wren")
	if code != 0 {
		t.Fatalf("alice -> wren: exit %d\n%s", code, out)
	}
	id := str(r, "id")
	old.stopExtension()
	next := w.pig(w.repoA)
	w.userRun(next, "wren")
	return next, id
}

func inboxIDs(t *testing.T, w *world, p *pigRun) []string {
	t.Helper()
	r, code, out := w.runAsPig(p, nil, "inbox", "--all")
	if code != 0 {
		t.Fatalf("inbox: exit %d\n%s", code, out)
	}
	var ids []string
	ms, _ := r["messages"].([]any)
	for _, m := range ms {
		ids = append(ids, str(m.(map[string]any), "id"))
	}
	return ids
}

// check 1 (inbox): a name hug picked starts with an empty inbox; the old
// message stays unread for its sender: no receipt is filed for it.
func TestPickedNameDoesNotInheritTheEarlierHoldersMessages(t *testing.T) {
	w := newWorld(t)
	next, id := wrenSucceeded(t, w)
	if err := fresh.Mark(filepath.Join(w.home, "fresh"), "wren", canonical(w.repoA), w.clock.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := inboxIDs(t, w, next); len(got) != 0 {
		t.Fatalf("the new wren's inbox holds %v: the order %s was for the one before", got, id)
	}
	r, code, out := w.runAsPig(next, nil, "read", id)
	if code != 0 {
		t.Fatalf("read: exit %d\n%s", code, out)
	}
	for _, f := range w.files(w.repoOffice(w.repoA)) {
		if strings.Contains(f, "receipt/"+id+"/read-") {
			t.Fatalf("reading the old order by id marked it read: %s (%v)", f, r)
		}
	}
}

// check 3 (name given): with no mark (--name, a restarted coordinator) the
// next session of the name takes over the unread message, as ever.
func TestNameWithoutMarkTakesOverUnreadMessages(t *testing.T) {
	w := newWorld(t)
	next, id := wrenSucceeded(t, w)
	if got := inboxIDs(t, w, next); len(got) != 1 || got[0] != id {
		t.Fatalf("the returning wren's inbox = %v, want [%s]", got, id)
	}
}

// A message sent after the pick is for the new member.
func TestPickedNameGetsMessagesSentAfterThePick(t *testing.T) {
	w := newWorld(t)
	next, _ := wrenSucceeded(t, w)
	if err := fresh.Mark(filepath.Join(w.home, "fresh"), "wren", canonical(w.repoA), w.clock.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := inboxIDs(t, w, next); len(got) != 1 {
		t.Fatalf("a message sent after the pick: inbox = %v, want it", got)
	}
}

// check 1 (team reply): a reply filed to harness team NAME before the pick
// is not the new member's; one after it is.
func TestTeamReplyBeforeThePickIsNotTheNewMembers(t *testing.T) {
	dir := t.TempDir()
	if err := fresh.Mark(dir, "wren2", "/r", time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	e := Env{FreshDir: dir}
	c := me{Party: Party{Name: "wren2", Harness: hPig, Session: "s1", Repo: "/r"}}
	to := Party{Name: "wren2", Harness: "team", Repo: "/r"}
	if e.mine(c, Message{To: to, At: "2030-01-02T03:04:04Z"}) {
		t.Error("a team reply from before the pick is the new wren2's")
	}
	if !e.mine(c, Message{To: to, At: "2030-01-02T03:04:05Z"}) {
		t.Error("a team reply from the second of the pick is not the new wren2's")
	}
	if !(Env{}).mine(c, Message{To: to, At: "2030-01-02T03:04:04Z"}) {
		t.Error("with no mark, a team reply to wren2 is not its own (takeover as today)")
	}
}

// The mark binds to what was picked: a pig session of the name in that
// repository. A jcode session of the same name, and a pig member of the
// name in another repository, still take over what was sent to the one
// before them.
func TestFreshMarkDoesNotHideMessagesFromJcodeOrAnotherRepository(t *testing.T) {
	dir := t.TempDir()
	if err := fresh.Mark(dir, "otter", "/r", time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	e := Env{FreshDir: dir}
	before := "2030-01-02T03:04:04Z"
	jcodeOld := Message{At: before, To: Party{Name: "otter", Harness: "jcode", Session: "old", Repo: "/r"}}
	jcodeNew := me{Party: Party{Name: "otter", Harness: "jcode", Session: "new", Repo: "/r"}}
	if !e.mine(jcodeNew, jcodeOld) {
		t.Error("a jcode otter in /r does not take over a message to the earlier jcode otter: the pig mark hides it")
	}
	pigOld := Message{At: before, To: Party{Name: "otter", Harness: hPig, Session: "old", Repo: "/other"}}
	pigNew := me{Party: Party{Name: "otter", Harness: hPig, Session: "new", Repo: "/other"}}
	if !e.mine(pigNew, pigOld) {
		t.Error("a pig otter in /other does not take over: the mark is of /r")
	}
	teamOld := Message{At: before, To: Party{Name: "otter", Harness: "team", Repo: "/other"}}
	if !e.mine(pigNew, teamOld) {
		t.Error("a team reply to otter in /other is hidden by the mark of /r")
	}
}
