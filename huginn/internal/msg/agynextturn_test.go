package msg

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/agylive"
)

// 8bmevh: what an Antigravity conversation is handed at its next turn
// (DeliverAgy): only a message whose push failed for want of its server,
// each once, however many hooks run at once, and what was claimed survives
// a later failure.

// sendWith is hug msg send as session sid, with mod applied to its Env.
func (w *world) sendWith(sid string, mod func(*Env), to, text string) (map[string]any, int, string) {
	w.t.Helper()
	w.getenv["JCODE_SESSION_ID"] = sid
	defer delete(w.getenv, "JCODE_SESSION_ID")
	w.call(sid, "bash", map[string]any{"command": "cd " + w.folder[sid] + " && hug msg send " + to + " " + text, "intent": "msg"})
	defer w.answerAll(sid)
	e := w.env(w.folder[sid])
	mod(&e)
	return w.run(e, "send", to, text)
}

// restarted is a conversation named nick whose agy was restarted: hug's hook
// has seen the new agy, no hug command has run in it, no server is known.
func (w *world) restarted(nick string) *agyConv {
	c := w.agy(w.repoA)
	r, code, out := c.cli("name", nick)
	isNamed(w.t, r, code, out, nick)
	c.resumeOnNewServer()
	must(w.t, agylive.Seen(w.agyBase, c.id, c.pid, c.transcript, w.repoA))
	return c
}

func TestAgyNextTurnOnlyAfterFailedPush(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	deliver := func(c *agyConv) []string {
		t.Helper()
		got, err := w.env(w.repoA).DeliverAgy(c.id, w.repoA)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	// Pushed live: its delivered receipt is there, the turn hands nothing over.
	live := w.agy(w.repoA)
	r, code, out := live.cli("name", "owl")
	isNamed(t, r, code, out, "owl")
	if r, code, out = w.cli(alice, "send", "owl", "live one"); code != 0 || str(r, "pushed") != "true" {
		t.Fatalf("send to a live conversation: want pushed, exit %d\n%s", code, out)
	}
	if got := deliver(live); len(got) != 0 {
		t.Errorf("a message pushed live was handed over again at the next turn: %q", got)
	}

	// Archived: the push fails for another reason than an unknown server:
	// not marked waiting, so not handed over.
	arch := w.agy(w.repoA)
	r, code, out = arch.cli("name", "elk")
	isNamed(t, r, code, out, "elk")
	arch.ls.Set(arch.id, "RUN_STATE_IDLE", true)
	if r, code, out = w.cli(alice, "send", "elk", "archived one"); code != 0 || str(r, "pushed") != "false" {
		t.Fatalf("send to an archived conversation: want filed, exit %d\n%s", code, out)
	}
	if got := deliver(arch); len(got) != 0 {
		t.Errorf("a message whose push failed for another reason was handed over at the next turn: %q", got)
	}

	// Restarted: while the send is between filing and pushing, a turn's hook
	// hands nothing over; after the failed push it hands the message over.
	lynx := w.restarted("lynx")
	var during []string
	var derr error
	r, code, out = w.sendWith(alice, func(e *Env) {
		e.afterFile = func() { during, derr = w.env(w.repoA).DeliverAgy(lynx.id, w.repoA) }
	}, "lynx", "restarted one")
	if code != 0 || str(r, "pushed") != "false" || !strings.Contains(str(r, "message"), "filed for its next turn") {
		t.Fatalf("send to a restarted conversation: exit %d\n%s", code, out)
	}
	if derr != nil || len(during) != 0 {
		t.Errorf("a hook between the send's filing and its push handed over %q (err %v): it could hand over a message that then goes live", during, derr)
	}
	if got := deliver(lynx); len(got) != 1 || !strings.Contains(got[0], "restarted one") {
		t.Errorf("next turn of the restarted conversation: %q, want the message", got)
	}
}

func TestAgyNextTurnClaimedOnce(t *testing.T) {
	w := newWorld(t)
	lynx := w.restarted("lynx")
	if r, code, out := w.cli(w.sessions["alice"], "send", "lynx", "only once"); code != 0 || str(r, "pushed") != "false" {
		t.Fatalf("send: exit %d\n%s", code, out)
	}
	const hooks = 4
	var wg sync.WaitGroup
	var mu sync.Mutex
	var all []string
	var errs []error
	start := make(chan struct{})
	for i := 0; i < hooks; i++ {
		e := w.env(w.repoA) // built here: the world's clock and maps are not shared across goroutines
		at := e.Now()
		e.Now = func() time.Time { return at }
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got, err := e.DeliverAgy(lynx.id, w.repoA)
			mu.Lock()
			all = append(all, got...)
			if err != nil {
				errs = append(errs, err)
			}
			mu.Unlock()
		}()
	}
	close(start)
	wg.Wait()
	if len(all) != 1 || len(errs) != 0 {
		t.Fatalf("%d hooks at once handed over %q with errors %v, want the message once, no error", hooks, all, errs)
	}
}

func TestAgyNextTurnKeepsClaimedOnLaterError(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	lynx := w.restarted("lynx")
	for _, text := range []string{"first one", "second one"} {
		if r, code, out := w.cli(alice, "send", "lynx", text); code != 0 || str(r, "pushed") != "false" {
			t.Fatalf("send %q: exit %d\n%s", text, code, out)
		}
	}
	e := w.env(w.repoA)
	calls := 0
	boom := errors.New("receipt failed")
	e.addReceipt = func(o Office, subject string, files map[string][]byte) error {
		calls++
		if calls == 2 {
			return boom
		}
		return o.add(subject, files)
	}
	got, err := e.DeliverAgy(lynx.id, w.repoA)
	if !errors.Is(err, boom) || len(got) != 1 || !strings.Contains(got[0], "first one") {
		t.Fatalf("second receipt failing: got %q, err %v; want the first message with the error", got, err)
	}
	got, err = w.env(w.repoA).DeliverAgy(lynx.id, w.repoA)
	if err != nil || len(got) != 1 || !strings.Contains(got[0], "second one") {
		t.Fatalf("next turn: got %q, err %v; want only the second message", got, err)
	}
}

// Every PreInvocation asks DeliverAgy: with a long history of other
// messages and delivered ones it reads receipt names only, never a message
// body, and loads just the message waiting for the conversation.
func TestAgyNextTurnReadsNoUnrelatedHistory(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	lynx := w.restarted("lynx")
	// History: messages to bob (pushed or filed, none for lynx) and
	// messages to lynx already handed over.
	for i := 0; i < 6; i++ {
		if _, code, out := w.cli(alice, "send", "bob", "to bob "+strconv.Itoa(i)); code != 0 {
			t.Fatalf("send to bob: exit %d\n%s", code, out)
		}
		if r, code, out := w.cli(alice, "send", "lynx", "old "+strconv.Itoa(i)); code != 0 || str(r, "pushed") != "false" {
			t.Fatalf("send to lynx: exit %d\n%s", code, out)
		}
	}
	e := w.env(w.repoA)
	if got, err := e.DeliverAgy(lynx.id, w.repoA); err != nil || len(got) != 6 {
		t.Fatalf("handing over the history: %d texts, err %v, want 6", len(got), err)
	}

	var mu sync.Mutex
	var calls []string
	trace := func(args []string) { mu.Lock(); calls = append(calls, strings.Join(args, " ")); mu.Unlock() }
	gitTrace.Store(&trace)
	t.Cleanup(func() { gitTrace.Store(nil) })
	bodies := func() (n int) {
		for _, c := range calls {
			if strings.Contains(c, "--batch") || strings.Contains(c, ":msg/") || strings.Contains(c, "ls-tree -r --name-only") && strings.Contains(c, "msg/") {
				n++
			}
		}
		return n
	}

	// Nothing waiting: receipt listings only, a bounded number of git commands.
	if got, err := w.env(w.repoA).DeliverAgy(lynx.id, w.repoA); err != nil || len(got) != 0 {
		t.Fatalf("nothing waiting: got %q, err %v", got, err)
	}
	t.Logf("nothing waiting: %d git commands", len(calls))
	if n := bodies(); n != 0 || len(calls) > 4 {
		t.Errorf("nothing waiting: %d message-body reads and %d git commands, want none and at most 4 (history of 12 messages):\n%s", n, len(calls), strings.Join(calls, "\n"))
	}

	// One waiting: exactly its message is loaded.
	if r, code, out := w.cli(alice, "send", "lynx", "new one"); code != 0 || str(r, "pushed") != "false" {
		t.Fatalf("send: exit %d\n%s", code, out)
	}
	mu.Lock()
	calls = nil
	mu.Unlock()
	got, err := w.env(w.repoA).DeliverAgy(lynx.id, w.repoA)
	if err != nil || len(got) != 1 || !strings.Contains(got[0], "new one") {
		t.Fatalf("one waiting: got %q, err %v", got, err)
	}
	loads := 0
	for _, c := range calls {
		if strings.Contains(c, "cat-file blob") && strings.Contains(c, ":msg/") {
			loads++
		}
	}
	if loads != 1 || strings.Contains(strings.Join(calls, "\n"), "--batch") {
		t.Errorf("one waiting among 13: %d message loads, want 1, no batch read of all:\n%s", loads, strings.Join(calls, "\n"))
	}
}

// A waiting receipt is not a read or a delivered one: the sender's hug msg
// sent says unread until the conversation's turn claims the message, then
// delivered.
func TestAgyWaitingReceiptIsNeitherReadNorDelivered(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	lynx := w.restarted("lynx")
	r, code, out := w.cli(alice, "send", "lynx", "waiting one")
	if code != 0 || str(r, "pushed") != "false" {
		t.Fatalf("send: exit %d\n%s", code, out)
	}
	state := func() string {
		r, code, out := w.cli(alice, "sent")
		ss := list(r, "sent")
		if code != 0 || len(ss) != 1 {
			t.Fatalf("hug msg sent: exit %d\n%s", code, out)
		}
		return str(ss[0], "state")
	}
	if s := state(); s != "unread" {
		t.Errorf("sent, waiting: state %q, want unread", s)
	}
	if got, err := w.env(w.repoA).DeliverAgy(lynx.id, w.repoA); err != nil || len(got) != 1 {
		t.Fatalf("turn: %q %v", got, err)
	}
	if s := state(); s != "delivered" {
		t.Errorf("sent, handed over at its turn: state %q, want delivered", s)
	}
}

// A waiting receipt names a conversation, but the message decides who it
// is for: another conversation with a waiting receipt of its own for a
// message not addressed to it is handed nothing.
func TestAgyNextTurnVerifiesAddressee(t *testing.T) {
	w := newWorld(t)
	lynx := w.restarted("lynx")
	other := w.agy(w.repoA)
	r, code, out := w.cli(w.sessions["alice"], "send", "lynx", "for lynx only")
	if code != 0 || str(r, "pushed") != "false" {
		t.Fatalf("send: exit %d\n%s", code, out)
	}
	o := Office{Level: Repo, GitDir: w.repoOffice(w.repoA)}
	id := str(r, "id")
	if err := o.add("a waiting receipt for the wrong conversation", map[string][]byte{"receipt/" + id + "/waiting-" + other.id + ".json": []byte("{}\n")}); err != nil {
		t.Fatal(err)
	}
	if got, err := w.env(w.repoA).DeliverAgy(other.id, w.repoA); err != nil || len(got) != 0 {
		t.Fatalf("another conversation was handed %q (err %v) a message for %s", got, err, lynx.id)
	}
	if got, err := w.env(w.repoA).DeliverAgy(lynx.id, w.repoA); err != nil || len(got) != 1 {
		t.Fatalf("its addressee was handed %q (err %v), want the message", got, err)
	}
}
