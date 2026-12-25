package msg

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// qsv5yk: a wake is a message with a due time, filed in the repo's post
// office, kept invisible until due, fired once by whoever looks first.

// wakeWorld is alice setting a wake for alfred (same repository, another
// worktree), two hours ahead; the jcode daemon takes what is pushed.
func wakeWorld(t *testing.T) (*world, *jcodeDaemon, string) {
	t.Helper()
	w := newWorld(t)
	d := w.jcodeDaemon()
	r, code, out := w.cli(w.sessions["alice"], "send", "alfred", "count for 0m8tsb", "--at", "+2h")
	if code != 0 {
		t.Fatalf("send --at: exit %d\n%s", code, out)
	}
	return w, d, str(r, "id")
}

func (w *world) pastDue(h time.Duration) { w.clock = w.clock.Add(h) }

func TestAWakeIsFiledNotPushedAndNotInTheInboxBeforeItIsDue(t *testing.T) {
	w, d, id := wakeWorld(t)
	if got := d.to(w.sessions["alfred"]); len(got) != 0 {
		t.Errorf("pushed before it was due: %v", got)
	}
	r, code, out := w.cli(w.sessions["alfred"], "inbox", "--all")
	if code != 0 || len(list(r, "messages")) != 0 || str(r, "unread") != "0" {
		t.Errorf("alfred's inbox before the due time: want no message, 0 unread\n%s", out)
	}
	r, code, out = w.cli(w.sessions["alice"], "wakes")
	ws := list(r, "wakes")
	if code != 0 || len(ws) != 1 || str(ws[0], "id") != id || str(ws[0], "to") == "" {
		t.Errorf("alice's wakes: want the one wake %s\n%s", id, out)
	}
	if _, err := os.Stat(w.env(w.repoA).WakeFile); err != nil {
		t.Errorf("no machine-local file of pending wakes: %v", err)
	}
}

func TestADueWakeIsPushedOnceWhoeverLooksAndTheInboxShowsItThen(t *testing.T) {
	w, d, _ := wakeWorld(t)
	w.pastDue(2*time.Hour + time.Minute)
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ { // two mcps and a team run, as three Envs
		wg.Add(1)
		go func() { defer wg.Done(); w.env(w.repoC).FireDue() }()
	}
	wg.Wait()
	if got := d.to(w.sessions["alfred"]); len(got) != 1 || !strings.Contains(got[0], "count for 0m8tsb") {
		t.Errorf("pushed to alfred: %v, want one with the text", got)
	}
	r, _, out := w.cli(w.sessions["alfred"], "inbox")
	if len(list(r, "messages")) != 1 || str(r, "unread") != "1" {
		t.Errorf("alfred's inbox after the due time: want the message\n%s", out)
	}
	if n := w.env(w.repoA).FireDue(); n != 0 {
		t.Errorf("a fired wake fired again: %d", n)
	}
	if got := d.to(w.sessions["alfred"]); len(got) != 1 {
		t.Errorf("pushed %d times in all, want 1", len(got))
	}
}

func TestAWakeThatCameDueWhileTheMacSleptSaysHowLateItIs(t *testing.T) {
	w, d, _ := wakeWorld(t)
	w.pastDue(2*time.Hour + 42*time.Minute)
	w.env(w.repoA).FireDue()
	got := d.to(w.sessions["alfred"])
	if len(got) != 1 || !strings.Contains(got[0], "42 min late") {
		t.Errorf("want one push that says it is 42 min late: %v", got)
	}
	// On time: no word about lateness.
	w2, d2, _ := wakeWorld(t)
	w2.pastDue(2*time.Hour + 10*time.Second)
	w2.env(w2.repoA).FireDue()
	if got := d2.to(w2.sessions["alfred"]); len(got) != 1 || strings.Contains(got[0], "late") {
		t.Errorf("an on-time wake mentions lateness: %v", got)
	}
}

func TestAWakeNeverReachesTheSameNameOnAnotherBoard(t *testing.T) {
	w, d, _ := wakeWorld(t)
	other := w.addSession("alfred", w.repoB, w.daemon) // the name on board B
	w.pastDue(3 * time.Hour)
	w.env(w.repoB).FireDue()
	if got := d.to(other); len(got) != 0 {
		t.Errorf("board B's alfred was told: %v", got)
	}
	r, _, out := w.cli(other, "inbox", "--all")
	if len(list(r, "messages")) != 0 {
		t.Errorf("board B's alfred has the wake in its inbox\n%s", out)
	}
}

func TestACancelledWakeIsNotFiredAndAFiredOneCannotBeCancelled(t *testing.T) {
	w, d, id := wakeWorld(t)
	_, code, out := w.cli(w.sessions["alice"], "wakes", "--cancel", id)
	if code != 0 {
		t.Fatalf("cancel: %s", out)
	}
	w.pastDue(3 * time.Hour)
	w.env(w.repoA).FireDue()
	if got := d.to(w.sessions["alfred"]); len(got) != 0 {
		t.Errorf("a cancelled wake was pushed: %v", got)
	}
	if r, _, out := w.cli(w.sessions["alfred"], "inbox", "--all"); len(list(r, "messages")) != 0 {
		t.Errorf("a cancelled wake is in the inbox\n%s", out)
	}
	w2, _, id2 := wakeWorld(t)
	w2.pastDue(3 * time.Hour)
	w2.env(w2.repoA).FireDue()
	_, code, out = w2.cli(w2.sessions["alice"], "wakes", "--cancel", id2)
	if code == 0 || !strings.Contains(out, "already fired") || !strings.Contains(out, `"fix":"hug msg`) {
		t.Errorf("cancelling a fired wake: exit %d, want a refusal 'already fired' with a fix\n%s", code, out)
	}
}

func TestNothingPendingStartsNoGitProcessAndNothingDueNeitherDoes(t *testing.T) {
	w := newWorld(t)
	var calls []string
	var mu sync.Mutex
	trace := func(a []string) { mu.Lock(); calls = append(calls, strings.Join(a, " ")); mu.Unlock() }
	gitTrace.Store(&trace)
	t.Cleanup(func() { gitTrace.Store(nil) })
	if n := w.env(w.repoA).FireDue(); n != 0 || len(calls) != 0 {
		t.Errorf("no file: fired %d, git calls %v", n, calls)
	}
	gitTrace.Store(nil)
	w2, _, _ := wakeWorld(t)
	calls = nil
	gitTrace.Store(&trace)
	if n := w2.env(w2.repoA).FireDue(); n != 0 || len(calls) != 0 {
		t.Errorf("a wake not yet due: fired %d, git calls %v", n, calls)
	}
}

func TestAnIdleMcpFiresADueWakeForAnotherFoldersBoard(t *testing.T) {
	w, d, _ := wakeWorld(t)
	w.pastDue(2*time.Hour + time.Minute)
	tick := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.env(w.repoC).WakeLoop(ctx, tick); close(done) }() // the mcp of another project
	tick <- time.Time{}
	tick <- time.Time{} // the second tick returns only after the first was handled
	cancel()
	<-done
	if got := d.to(w.sessions["alfred"]); len(got) != 1 {
		t.Errorf("the idle mcp pushed %d times to alfred, want 1", len(got))
	}
}

func TestWakesRepairsAMissingFileAndReportsAGoneRepositoryOnce(t *testing.T) {
	w, d, _ := wakeWorld(t)
	f := w.env(w.repoA).WakeFile
	must(t, os.Remove(f))
	r, _, out := w.cli(w.sessions["alice"], "wakes")
	if len(list(r, "wakes")) != 1 {
		t.Fatalf("wakes after the file was lost: want the wake\n%s", out)
	}
	if _, err := os.Stat(f); err != nil {
		t.Errorf("hug msg wakes did not repair the file: %v", err)
	}
	// An entry for a repository that is gone does not block the other one,
	// and hug msg wakes tells of it once.
	var wf wakeFile
	raw, _ := os.ReadFile(f)
	must(t, json.Unmarshal(raw, &wf))
	wf.Wakes = append([]wakeEntry{{ID: "zzzzzz", Repo: filepath.Join(w.root, "gone", ".git"), Name: "ghost", Due: "2026-12-07T21:30:00Z"}}, wf.Wakes...)
	raw, _ = json.Marshal(wf)
	must(t, os.WriteFile(f, raw, 0o644))
	w.pastDue(3 * time.Hour)
	w.env(w.repoA).FireDue()
	if got := d.to(w.sessions["alfred"]); len(got) != 1 {
		t.Errorf("pushed %d times, want 1", len(got))
	}
	r, _, out = w.cli(w.sessions["alice"], "wakes")
	if p, _ := r["problems"].([]any); len(p) != 1 || !strings.Contains(out, "zzzzzz") {
		t.Errorf("hug msg wakes: want the gone repository reported once\n%s", out)
	}
}

func TestAtNeedsAFutureTimeAndOneAddressee(t *testing.T) {
	w := newWorld(t)
	alice := w.sessions["alice"]
	for _, at := range []string{"yesterday", "2020-01-01 09:00", "+0m"} {
		_, code, out := w.cli(alice, "send", "alfred", "x", "--at", at)
		if code == 0 || !strings.Contains(out, `"fix":"hug msg`) {
			t.Errorf("--at %q: exit %d, want a refusal with a fix\n%s", at, code, out)
		}
	}
	for _, at := range []string{"+5m", "2099-12-26 09:00", "2099-12-26T09:00:00Z"} {
		if _, code, out := w.cli(alice, "send", "alfred", "x", "--at", at); code != 0 {
			t.Errorf("--at %q: exit %d\n%s", at, code, out)
		}
	}
}

func TestWakesDueIsFalseWithNoFileOrNothingDueAndTrueFromTheDueTime(t *testing.T) {
	f := filepath.Join(t.TempDir(), "wakes.json")
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	if WakesDue(f, now) {
		t.Error("due with no file")
	}
	must(t, os.WriteFile(f, []byte(`{"wakes":[{"id":"a","repo":"r","name":"n","due":"2026-12-26T09:00:01Z"}]}`), 0o644))
	if WakesDue(f, now) {
		t.Error("due one second early")
	}
	if !WakesDue(f, now.Add(time.Second)) {
		t.Error("not due at the due time")
	}
}

// textCLI is hug msg ARGS (no --json) as session sid runs it: the text a person reads.
func (w *world) textCLI(sid string, args ...string) (int, string) {
	w.t.Helper()
	cmd := "hug msg"
	for _, a := range args {
		cmd += " " + strconv.Quote(a)
	}
	w.call(sid, "bash", map[string]any{"command": "cd " + w.folder[sid] + " && " + cmd, "intent": "msg"})
	defer w.answerAll(sid)
	w.getenv["JCODE_SESSION_ID"] = sid
	defer delete(w.getenv, "JCODE_SESSION_ID")
	var out, errw bytes.Buffer
	code := Main(w.env(w.folder[sid]), args, &out, &errw)
	return code, out.String() + errw.String()
}

// A member restarted under the same name (hug team run gives a new session
// after every task) is woken in its new session, never in another board's.
func TestAWakeFindsTheNameInItsNewSessionAfterARestart(t *testing.T) {
	w, d, _ := wakeWorld(t)
	oldSid := w.sessions["alfred"]
	otherBoard := w.addSession("alfred", w.repoB, w.daemon)
	w.close(oldSid)
	fresh := w.addSession("alfred", w.worktreeA, w.daemon)
	w.pastDue(2*time.Hour + time.Minute)
	w.env(w.repoC).FireDue()
	if got := d.to(fresh); len(got) != 1 || !strings.Contains(got[0], "count for 0m8tsb") {
		t.Errorf("the restarted alfred was pushed %v, want the wake once", got)
	}
	if got := d.to(oldSid); len(got) != 0 {
		t.Errorf("the dead session was pushed %v", got)
	}
	if got := d.to(otherBoard); len(got) != 0 {
		t.Errorf("another board's alfred was pushed %v", got)
	}
	r, _, out := w.cli(fresh, "inbox")
	if len(list(r, "messages")) != 1 {
		t.Errorf("the new session's inbox lacks the wake\n%s", out)
	}
}

func TestWakesPrintsEachWakeInPlainText(t *testing.T) {
	w, _, id := wakeWorld(t)
	r, _, _ := w.cli(w.sessions["alice"], "wakes")
	at, err := time.Parse(time.RFC3339, str(list(r, "wakes")[0], "due"))
	must(t, err)
	due := at.Local().Format("2006-01-02 15:04")
	code, out := w.textCLI(w.sessions["alice"], "wakes")
	for _, want := range []string{id, due, "to alfred", "by alice", "pending", "count for 0m8tsb"} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("hug msg wakes (text) lacks %q:\n%s", want, out)
		}
	}
	w2 := newWorld(t)
	if _, out := w2.textCLI(w2.sessions["alice"], "wakes"); !strings.Contains(out, "no pending wakes") {
		t.Errorf("no wakes: want 'no pending wakes'\n%s", out)
	}
}

// Old wakes cost the inbox no more git processes than none do (one batch for
// the wake receipts, only when a wake has one).
func TestOldWakesDoNotGrowTheInboxsGitProcesses(t *testing.T) {
	count := func(n int) int {
		w := newWorld(t)
		w.jcodeDaemon()
		for i := 0; i < n; i++ {
			if _, code, out := w.cli(w.sessions["alice"], "send", "alfred", "wake", "--at", "+1h"); code != 0 {
				t.Fatalf("send: %s", out)
			}
		}
		w.pastDue(2 * time.Hour)
		w.env(w.repoA).FireDue()
		var mu sync.Mutex
		calls := 0
		trace := func([]string) { mu.Lock(); calls++; mu.Unlock() }
		gitTrace.Store(&trace)
		defer gitTrace.Store(nil)
		r, _, out := w.cli(w.sessions["alfred"], "inbox")
		if len(list(r, "messages")) != n {
			t.Fatalf("inbox with %d fired wakes: %s", n, out)
		}
		return calls
	}
	one, twenty := count(1), count(20)
	if twenty > one {
		t.Errorf("20 fired wakes cost %d git processes at an inbox read, 1 costs %d: it grows", twenty, one)
	}
}

func TestAWakeThatCannotFireIsLeftToHugMsgWakesAndCancelRemovesIt(t *testing.T) {
	w := newWorld(t)
	f := w.env(w.repoA).WakeFile
	gone := filepath.Join(w.root, "gone", ".git")
	raw, _ := json.Marshal(wakeFile{Wakes: []wakeEntry{{ID: "zzzzzz", Repo: gone, Name: "ghost", Due: "2026-12-07T20:00:00Z"}}})
	must(t, os.MkdirAll(filepath.Dir(f), 0o755))
	must(t, os.WriteFile(f, raw, 0o644))
	w.env(w.repoA).FireDue() // the first try: a problem is recorded
	if WakesDue(f, w.env(w.repoA).Now()) {
		t.Error("a wake with a problem is still due to the timers")
	}
	if n := w.env(w.repoA).FireDue(); n != 0 {
		t.Errorf("fired %d", n)
	}
	r, _, out := w.cli(w.sessions["alice"], "wakes")
	if p, _ := r["problems"].([]any); len(p) != 1 {
		t.Errorf("hug msg wakes: want the problem told\n%s", out)
	}
	if _, code, out := w.cli(w.sessions["alice"], "wakes", "--cancel", "zzzzzz"); code != 0 || !strings.Contains(out, "removed wake zzzzzz") {
		t.Errorf("cancel of a wake whose repository is gone: exit %d\n%s", code, out)
	}
	b, _ := os.ReadFile(f)
	if strings.Contains(string(b), "zzzzzz") {
		t.Errorf("still in the file: %s", b)
	}
}

func TestAWakeReadBetweenDueAndFiredIsNotPushedAgainAndSaysItWasAWake(t *testing.T) {
	w, d, id := wakeWorld(t)
	w.pastDue(2*time.Hour + 5*time.Minute)
	alfred := w.sessions["alfred"]
	r, _, out := w.cli(alfred, "inbox")
	ms := list(r, "messages")
	if len(ms) != 1 {
		t.Fatalf("due but not fired: the inbox shows it\n%s", out)
	}
	if _, code, out := w.cli(alfred, "read", id); code != 0 {
		t.Fatalf("read: %s", out)
	}
	w.env(w.repoC).FireDue()
	if got := d.to(alfred); len(got) != 0 {
		t.Errorf("pushed after it was read: %v", got)
	}
	code, out := w.textCLI(alfred, "read", id)
	if code != 0 || !strings.Contains(out, "wake set by alice for") || !strings.Contains(out, "5 min late") {
		t.Errorf("hug msg read does not say it was a wake, how late:\n%s", out)
	}
	r, _, out = w.cli(alfred, "inbox", "--all")
	if ms := list(r, "messages"); len(ms) != 1 || !strings.Contains(str(ms[0], "wake"), "wake set by alice") {
		t.Errorf("the inbox row does not say it was a wake\n%s", out)
	}
}

func TestMsgSendAtAndMsgWakesOverMCP(t *testing.T) {
	w := newWorld(t)
	c := w.mcp()
	alice := w.sessions["alice"]
	r, isErr, out := c.call(alice, "msg_send", map[string]any{"cwd": w.repoA, "to": "alfred", "text": "mcp wake", "at": "+1h"})
	if isErr || str(r, "due") == "" {
		t.Fatalf("msg_send at: %s", out)
	}
	id := str(r, "id")
	if r, _, out := c.call(w.sessions["alfred"], "msg_inbox", map[string]any{"cwd": w.worktreeA}); len(list(r, "messages")) != 0 {
		t.Errorf("a pending wake is in the inbox over MCP\n%s", out)
	}
	r, isErr, out = c.call(alice, "msg_wakes", map[string]any{"cwd": w.repoA})
	if ws := list(r, "wakes"); isErr || len(ws) != 1 || str(ws[0], "id") != id {
		t.Fatalf("msg_wakes: want the wake\n%s", out)
	}
	if _, isErr, out = c.call(alice, "msg_wakes", map[string]any{"cwd": w.repoA, "cancel": id}); isErr {
		t.Fatalf("msg_wakes cancel: %s", out)
	}
	if r, _, out = c.call(alice, "msg_wakes", map[string]any{"cwd": w.repoA}); len(list(r, "wakes")) != 0 {
		t.Errorf("cancelled wake still listed\n%s", out)
	}
}

// A claim that fails for a passing reason (git busy) is tried again at the
// next poll: one push in all, and hug msg wakes shows the last error meanwhile.
func TestAClaimThatFailsOnceIsTriedAgainAtTheNextPoll(t *testing.T) {
	w, d, _ := wakeWorld(t)
	w.pastDue(2*time.Hour + time.Minute)
	f := w.env(w.repoC).WakeFile
	fails := 1
	e := w.env(w.repoC)
	e.beforeClaim = func() error {
		if fails > 0 {
			fails--
			return errors.New("fatal: Unable to create 'index.lock': File exists")
		}
		return nil
	}
	if n := e.FireDue(); n != 0 {
		t.Fatalf("fired %d while the claim failed", n)
	}
	if !WakesDue(f, e.Now()) {
		t.Fatal("after one failed claim the wake is no longer due to the timers")
	}
	if b, _ := os.ReadFile(f); !strings.Contains(string(b), "index.lock") {
		t.Errorf("the last error is not in the file: %s", b)
	}
	if n := e.FireDue(); n != 1 {
		t.Fatalf("the next poll fired %d, want 1", n)
	}
	if got := d.to(w.sessions["alfred"]); len(got) != 1 {
		t.Errorf("pushed %d times in all, want 1", len(got))
	}
}

// A member that set the wake from its task's worktree: the worktree is gone
// after hug land, the name restarted; the wake still finds the new session.
func TestAWakeSetFromAWorktreeThatIsGoneFindsTheRestartedName(t *testing.T) {
	w := newWorld(t)
	d := w.jcodeDaemon()
	zed := w.addSession("zed", w.worktreeA, w.daemon)
	if _, code, out := w.cli(zed, "send", "alfred", "from a worktree", "--at", "+2h"); code != 0 {
		t.Fatalf("send: %s", out)
	}
	w.close(w.sessions["alfred"])
	w.close(zed)
	git(t, w.repoA, "worktree", "remove", "--force", w.worktreeA)
	fresh := w.addSession("alfred", w.repoA, w.daemon)
	w.pastDue(3 * time.Hour)
	w.env(w.repoC).FireDue()
	if got := d.to(fresh); len(got) != 1 || !strings.Contains(got[0], "from a worktree") {
		t.Errorf("the restarted alfred was pushed %v, want the wake", got)
	}
}
