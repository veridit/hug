package msg

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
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
