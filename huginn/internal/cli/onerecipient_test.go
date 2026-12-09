package cli

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/harness"
)

// anrxa8 (Jørgen 2026-12-07 15:31Z on pf2d0r: "the relevant agent gets
// it, and if none, the coordinator gets it"): one recipient per request or
// answer. The agent doing the task gets it when it is live; else the
// coordinator gets it, once, and the agent's next session start does not
// hand it over again. With neither live it waits for both names' next
// sessions, and the first to start takes it (crab's ruling B, 02:17Z).
// Whoever got it owns acting on it: the other sees it as information.

func pendingCount(t *testing.T, home, name string) int {
	t.Helper()
	ents, _ := os.ReadDir(harness.PendingDir(home, name))
	n := 0
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".json") {
			n++
		}
	}
	return n
}

// Check 1: with the doing agent live, only that agent gets the item:
// one daemon message, to wolf; nothing to crab, nothing pending for
// anyone. A request and an answer alike.
func TestOneRecipientDoerLive(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	jc.session(t, "crab", 2000, true)
	wolf := jc.session(t, "wolf", 2100, true)
	a, id := reviewBoard(t, jc)
	if r := execute(t, a, "request", id, "rename the flag", "--as", "jhf"); r["receipt"] != "pending, delivered to wolf ("+wolf+")" {
		t.Fatalf("request receipt %v", r["receipt"])
	}
	execute(t, a, "ask", id, "--to", "jhf", "alias the old name?", "--as", "wolf")
	if r := execute(t, a, "answer", id, "no", "--as", "jhf"); r["receipt"] != "pending, delivered to wolf ("+wolf+")" {
		t.Fatalf("answer receipt %v", r["receipt"])
	}
	msgs := jc.messages()
	if len(msgs) != 2 {
		t.Fatalf("daemon got %d messages, want 2 (both to wolf): %q", len(msgs), msgs)
	}
	for _, m := range msgs {
		if sid, _, _ := strings.Cut(m, "\x00"); sid != wolf {
			t.Fatalf("a message went to %s, not wolf: %q", sid, m)
		}
	}
	f := taskFile(t, a, id)
	if strings.Contains(f, "to crab") {
		t.Fatalf("History names crab:\n%s", f)
	}
	for _, n := range []string{"crab", "wolf"} {
		if c := pendingCount(t, jc.home, n); c != 0 {
			t.Fatalf("%s's pending folder holds %d items", n, c)
		}
	}
}

// Check 2: wolf, doing it, has no live session: crab gets it once, told it
// is crab's alone, and wolf's next session start does not deliver it.
// Nothing waits for wolf, and a pending file an older hug left for wolf is
// not owed either. An answer to wolf's own question goes the same way: crab
// acts on it, not "route it to wolf".
func TestOneRecipientCoordinatorOnly(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	crab := jc.session(t, "crab", 2000, true)
	a, id := reviewBoard(t, jc)
	reason := "no jcode session named wolf on this machine"
	r := execute(t, a, "request", id, "split the TUI part", "--as", "jhf")
	if r["receipt"] != "pending, delivered to crab ("+crab+"); not delivered live to wolf, who is doing it: "+reason {
		t.Fatalf("receipt %v", r["receipt"])
	}
	msgs := jc.messages()
	if len(msgs) != 1 {
		t.Fatalf("daemon got %q", msgs)
	}
	sid, msg, _ := strings.Cut(msgs[0], "\x00")
	if sid != crab || !strings.Contains(msg, "\nNot delivered live to wolf, who is doing it ("+reason+"): it is yours alone; wolf's next session does not get it.\n") || strings.Contains(msg, "hands it to wolf") {
		t.Fatalf("message to %s:\n%s", sid, msg)
	}
	// Mutant (a): nothing waits for wolf's next session.
	if c := pendingCount(t, jc.home, "wolf"); c != 0 {
		t.Fatalf("wolf's pending folder holds %d items, want 0", c)
	}
	none := func(string) string { return "" }
	if got, err := Acknowledge(context.Background(), jc.home, crab); err != nil || len(got) != 1 {
		t.Fatalf("crab's ack: %v %v", got, err)
	}
	// An older hug (v0.7.118) left a pending copy for wolf: it is not owed.
	harness.AddPending(jc.home, "wolf", harness.InboxItem{Board: a.Cwd, Task: id, Kind: "request", N: 1, To: "wolf", Token: "hug " + id + " request 1 old"})
	next := jc.session(t, "wolf", 3000, true)
	if got, err := DeliverPending(context.Background(), jc.home, next, none); err != nil || len(got) != 0 {
		t.Fatalf("wolf's next session start delivered %v (err %v), want nothing", got, err)
	}
	if n := len(jc.messages()); n != 1 {
		t.Fatalf("daemon got %d messages, want 1 (crab's)", n)
	}
	if c := pendingCount(t, jc.home, "wolf"); c != 0 {
		t.Fatalf("the stale pending file for wolf was kept: %d", c)
	}
	if f := taskFile(t, a, id); strings.Count(f, " request 1 delivered to ") != 1 || strings.Contains(f, " request 1 delivered to wolf") {
		t.Fatalf("History:\n%s", f)
	}
	// An answer to wolf's question, wolf not live: crab owns it.
	jc.mu.Lock()
	jc.live[next] = false
	jc.mu.Unlock()
	execute(t, a, "ask", id, "--to", "jhf", "keep the alias?", "--as", "wolf")
	execute(t, a, "answer", id, "no", "--as", "jhf")
	msgs = jc.messages()
	sid, msg, _ = strings.Cut(msgs[len(msgs)-1], "\x00")
	if sid != crab || !strings.Contains(msg, "Act on it: hug task show "+id+"\n") || strings.Contains(msg, "Route it to wolf") {
		t.Fatalf("answer message to %s:\n%s", sid, msg)
	}
	if c := pendingCount(t, jc.home, "wolf"); c != 0 {
		t.Fatalf("wolf's pending folder holds %d items after the answer", c)
	}
	if got, _ := DeliverPending(context.Background(), jc.home, jc.session(t, "wolf", 4000, true), none); len(got) != 0 {
		t.Fatalf("wolf's next start got the answer crab had: %v", got)
	}
}

// Mutant (b): wolf not live and crab live: crab is tried, and gets it.
// Mutant (e): once crab got it, wolf's hug task next and show say where it
// went, with nothing for wolf to act on; crab's next puts it first.
func TestOneRecipientAgentSeesWhoGotIt(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	crab := jc.session(t, "crab", 2000, true)
	a, id := reviewBoard(t, jc)
	execute(t, a, "request", id, "split the TUI part", "--as", "jhf")
	if f := taskFile(t, a, id); !strings.Contains(f, " request 1 delivered to crab ("+crab+")") {
		t.Fatalf("crab was not tried:\n%s", f)
	}
	r := execute(t, a, "next", "--mine", "--as", "wolf")
	if nx, _ := r["next"].(string); strings.Contains(nx, "hug task resolve "+id) || strings.Contains(nx, "act on request") {
		t.Fatalf("wolf is told to act on it: next %q", nx)
	}
	if m, _ := r["message"].(string); !strings.Contains(m, "request 1 on "+id+" went to crab") {
		t.Fatalf("wolf's next does not say where it went: %v", r)
	}
	// With nothing else for wolf, next still says where it went.
	if code, out := runText(a, "next", "--as", "wolf"); code != 4 || !strings.Contains(out, "request 1 on "+id+" went to crab") || strings.Contains(out, "hug task resolve") {
		t.Fatalf("wolf's next with nothing to do: exit %d\n%s", code, out)
	}
	if r := execute(t, a, "next", "--as", "crab"); r["task"].(Reply)["id"] != id || !strings.Contains(r["next"].(string), "hug task resolve "+id+" 1") {
		t.Fatalf("crab's next: %v", r)
	}
	// Check 3: show keeps the request and who got it.
	_, out := runText(a, "show", id)
	if !strings.Contains(out, "request 1 by jhf, ") || !strings.Contains(out, "  split the TUI part\n") || !strings.Contains(out, "  receipt: pending, delivered to crab\n") {
		t.Fatalf("show:\n%s", out)
	}
	execute(t, a, "resolve", id, "1", "split into a new task", "--as", "crab")
	if _, out = runText(a, "show", id); !strings.Contains(out, "  receipt: answered (went to crab)\n") {
		t.Fatalf("show after resolve:\n%s", out)
	}
	if _, out = runText(a, "requests", id, "--all"); !strings.Contains(out, "  receipt: answered (went to crab)\n") {
		t.Fatalf("requests --all:\n%s", out)
	}
}

// Neither live (crab's ruling B): the item waits for both names' next
// sessions; the first to start takes it, the other gets nothing, and
// History holds one "delivered to" line. Mutant (d): it is not dropped.
func TestOneRecipientNeitherLive(t *testing.T) {
	t.Parallel()
	neitherLive(t)
}

func neitherLive(t *testing.T) {
	jc := newFakeJcode(t)
	a, id := reviewBoard(t, jc)
	none := func(string) string { return "" }
	r := execute(t, a, "request", id, "first", "--as", "jhf")
	want := "pending, not delivered: no jcode session named crab on this machine; not delivered live to wolf, who is doing it: no jcode session named wolf on this machine; the first of wolf's and crab's next sessions gets it"
	if r["receipt"] != want {
		t.Fatalf("receipt %v", r["receipt"])
	}
	for _, n := range []string{"crab", "wolf"} {
		if c := pendingCount(t, jc.home, n); c != 1 {
			t.Fatalf("%s's pending folder holds %d items, want 1", n, c)
		}
	}
	// wolf starts first: wolf has it; crab's start gets nothing.
	wolf := jc.session(t, "wolf", 3000, true)
	if got, err := DeliverPending(context.Background(), jc.home, wolf, none); err != nil || len(got) != 1 || got[0] != id+" request 1" {
		t.Fatalf("wolf's start: %v %v", got, err)
	}
	crab := jc.session(t, "crab", 3100, true)
	if got, _ := DeliverPending(context.Background(), jc.home, crab, none); len(got) != 0 {
		t.Fatalf("crab got it after wolf: %v", got)
	}
	if f := taskFile(t, a, id); strings.Count(f, " request 1 delivered to ") != 1 || !strings.Contains(f, " request 1 delivered to wolf ("+wolf+")") {
		t.Fatalf("History:\n%s", f)
	}
	_, msg, _ := strings.Cut(jc.messages()[0], "\x00")
	if !strings.Contains(msg, ", to you as the agent doing it:\n  first\n") || strings.Contains(msg, "Not delivered live") {
		t.Fatalf("wolf's message:\n%s", msg)
	}
	// Both gone again; crab starts first this time: crab has it, told it is
	// crab's alone; wolf's start gets nothing.
	jc.mu.Lock()
	jc.live[wolf], jc.live[crab] = false, false
	jc.mu.Unlock()
	execute(t, a, "request", id, "second", "--as", "jhf")
	crab2 := jc.session(t, "crab", 4000, true)
	if got, _ := DeliverPending(context.Background(), jc.home, crab2, none); len(got) != 1 || got[0] != id+" request 2" {
		t.Fatalf("crab's start: %v", got)
	}
	msgs := jc.messages()
	if _, msg, _ = strings.Cut(msgs[len(msgs)-1], "\x00"); !strings.Contains(msg, "it is yours alone; wolf's next session does not get it.") {
		t.Fatalf("crab's message:\n%s", msg)
	}
	if got, _ := DeliverPending(context.Background(), jc.home, jc.session(t, "wolf", 4100, true), none); len(got) != 0 {
		t.Fatalf("wolf got it after crab: %v", got)
	}
	if f := taskFile(t, a, id); strings.Count(f, " request 2 delivered to ") != 1 {
		t.Fatalf("History:\n%s", f)
	}
	if n := len(jc.messages()); n != 2 {
		t.Fatalf("daemon got %d messages, want 2", n)
	}
	for _, n := range []string{"crab", "wolf"} {
		if c := pendingCount(t, jc.home, n); c != 0 {
			t.Fatalf("%s's pending folder keeps %d items", n, c)
		}
	}
}

// pendingOnce: wolf's next session start gets want, once: a second start
// of that session gets nothing.
func pendingOnce(t *testing.T, jc *fakeJcode, ms int64, want string) {
	t.Helper()
	none := func(string) string { return "" }
	sid := jc.session(t, "wolf", ms, true)
	if got, err := DeliverPending(context.Background(), jc.home, sid, none); err != nil || len(got) != 1 || got[0] != want {
		t.Fatalf("wolf's next start: %v (err %v), want [%s]", got, err, want)
	}
	if got, _ := DeliverPending(context.Background(), jc.home, sid, none); len(got) != 0 {
		t.Fatalf("wolf's second start delivered again: %v", got)
	}
	jc.mu.Lock()
	jc.live[sid] = false
	jc.mu.Unlock()
}

// Mutant coordwrote (deliver.go, the coordinator wrote it itself): crab
// writes a request, and answers wolf's question, on wolf's doing task while
// wolf is not live. Nothing is delivered to crab, who wrote it; wolf's next
// start gets each once.
func TestOneRecipientCoordinatorWroteIt(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	a, id := reviewBoard(t, jc)
	execute(t, a, "request", id, "split the TUI part", "--as", "crab")
	pendingOnce(t, jc, 3000, id+" request 1")
	execute(t, a, "ask", id, "--to", "crab", "keep the alias?", "--as", "wolf")
	execute(t, a, "answer", id, "no", "--as", "crab")
	pendingOnce(t, jc, 4000, id+" answer 1")
	for _, m := range jc.messages() {
		if sid, _, _ := strings.Cut(m, "\x00"); !strings.HasPrefix(sid, "session_wolf_") {
			t.Fatalf("a message went to %s, not wolf: %q", sid, m)
		}
	}
	if n := len(jc.messages()); n != 2 {
		t.Fatalf("daemon got %d messages, want 2 (both to wolf)", n)
	}
}

// Mutant nocoord (deliver.go, no coordinator set): jhf's request and answer
// on wolf's doing task, wolf not live, reach wolf's next start, once each.
func TestOneRecipientNoCoordinator(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	a := app(t)
	a.JcodeHomes = []string{jc.at(t, a)}
	execute(t, a, "init")
	if code, out := runText(a, "people", "add", "jhf", "jorgen@veridit.no"); code != 0 {
		t.Fatalf("people add: %d\n%s", code, out)
	}
	id := execute(t, a, "new", "Tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "wolf", "--model", "m")
	if r := execute(t, a, "request", id, "split the TUI part", "--as", "jhf"); !strings.Contains(r["receipt"].(string), "no coordinator set") {
		t.Fatalf("receipt %v", r["receipt"])
	}
	pendingOnce(t, jc, 3000, id+" request 1")
	execute(t, a, "ask", id, "--to", "jhf", "keep the alias?", "--as", "wolf")
	execute(t, a, "answer", id, "no", "--as", "jhf")
	pendingOnce(t, jc, 4000, id+" answer 1")
	if n := len(jc.messages()); n != 2 {
		t.Fatalf("daemon got %d messages, want 2 (both to wolf)", n)
	}
}
