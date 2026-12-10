package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 85a5ht: an answer for the agent doing a task reaches that name's live
// session in the board's repository, never a same-named session in
// another repository (Jørgen 2026-12-09 17:11Z: seid-lang's answer for
// octopus reached his lodgebook octopus); with none in the board's
// repository it waits for the next one there, and two live ones there are
// refused, never guessed.

// repoBoard is a board doing a task as octopus, who asked jhf a question,
// with the jcode homes given; lane is a worktree under the board, as
// seid-lang's octopus works in .jcode/scratch/p0dcxx/lane, and elsewhere
// another repository (lodgebook).
func repoBoard(t *testing.T, homes ...*fakeJcode) (a *App, id, lane, elsewhere string) {
	t.Helper()
	a = app(t)
	for _, h := range homes {
		a.JcodeHomes = append(a.JcodeHomes, h.home)
	}
	execute(t, a, "init")
	id = execute(t, a, "new", "Free String buffers", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "octopus", "--model", "m")
	execute(t, a, "ask", id, "--to", "jhf", "free them in the caller?", "--as", "octopus")
	lane = filepath.Join(a.Cwd, ".jcode", "scratch", "p0dcxx", "lane")
	git(t, a.Cwd, "worktree", "add", "-q", "-b", "lane", lane)
	elsewhere = t.TempDir()
	git(t, elsewhere, "init", "-q", "-b", "main")
	return a, id, lane, elsewhere
}

// Check 4: a live octopus in the board's repository (its own jcode home,
// working in a worktree under the board) and a live octopus in another
// repository (~/.jcode), written later: the answer reaches the board's.
func TestAnswerReachesDoerInBoardRepo(t *testing.T) {
	t.Parallel()
	seid := newFakeJcode(t)
	global := newFakeJcode(t)
	a, id, lane, lodgebook := repoBoard(t, global, seid)
	mine := seid.sessionAt(t, "octopus", 2000, true, lane)
	other := global.sessionAt(t, "octopus", 3000, true, lodgebook)
	// lodgebook's octopus is live as jcode records it: its daemon runs
	// (pid 1 always does).
	own(t, global.home, other, 1)
	r := execute(t, a, "answer", id, "yes, in the caller", "--as", "jhf")
	if want := "pending, delivered to octopus (" + mine + ")"; r["receipt"] != want {
		t.Fatalf("receipt:\n got %v\nwant %s", r["receipt"], want)
	}
	if got := global.messages(); len(got) != 0 {
		t.Fatalf("octopus in another repository (%s) got %q", other, got)
	}
	if got := seid.messages(); len(got) != 1 || !strings.HasPrefix(got[0], mine+"\x00") {
		t.Fatalf("the board's octopus got %q, want one message", got)
	}
}

// Check 5: only a live octopus in another repository: not delivered, and
// the receipt says why; it waits for octopus's next session in the
// board's repository, which the other repository's octopus never takes.
func TestAnswerNeverToSameNameInAnotherRepo(t *testing.T) {
	t.Parallel()
	seid := newFakeJcode(t)
	global := newFakeJcode(t)
	a, id, lane, lodgebook := repoBoard(t, global, seid)
	other := global.sessionAt(t, "octopus", 3000, true, lodgebook)
	own(t, global.home, other, 1) // live: its daemon runs
	r := execute(t, a, "answer", id, "yes, in the caller", "--as", "jhf")
	got, _ := r["receipt"].(string)
	if !strings.HasPrefix(got, "pending, not delivered: ") || !strings.Contains(got, other) || !strings.Contains(got, "another repository") {
		t.Fatalf("receipt %q: want not delivered, naming %s in another repository", got, other)
	}
	if m := global.messages(); len(m) != 0 {
		t.Fatalf("octopus in another repository got %q", m)
	}
	none := func(string) string { return "" }
	// lodgebook's octopus starts its next turn: it does not take it.
	if d, err := DeliverPending(context.Background(), global.home, other, none); err != nil || len(d) != 0 {
		t.Fatalf("octopus in another repository picked up %v (err %v)", d, err)
	}
	if m := global.messages(); len(m) != 0 {
		t.Fatalf("octopus in another repository got %q at its start", m)
	}
	// A new lodgebook octopus whose file does not say its folder yet (its
	// first turn), live in its daemon: the hook's folder decides, and it
	// is lodgebook.
	fresh := global.sessionAt(t, "octopus", 3500, true, "")
	inLodgebook := func(k string) string {
		if k == "JCODE_HOOK_CWD" {
			return lodgebook
		}
		return ""
	}
	if d, err := DeliverPending(context.Background(), global.home, fresh, inLodgebook); err != nil || len(d) != 0 {
		t.Fatalf("a new octopus in another repository picked up %v (err %v)", d, err)
	}
	if m := global.messages(); len(m) != 0 {
		t.Fatalf("a new octopus in another repository got %q at its start", m)
	}
	// octopus's next session in the board's repository takes it.
	next := seid.sessionAt(t, "octopus", 4000, true, lane)
	if d, err := DeliverPending(context.Background(), seid.home, next, none); err != nil || len(d) != 1 || d[0] != id+" answer 1" {
		t.Fatalf("octopus's next session in the board's repository delivered %v (err %v), want [%s answer 1]", d, err, id)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " answer 1 delivered to octopus ("+next+")") {
		t.Fatalf("History lacks the delivery to %s:\n%s", next, f)
	}
}

// Two live octopus sessions in the board's repository: refused, both
// named, nothing delivered.
func TestAnswerTwoLiveInBoardRepoRefused(t *testing.T) {
	ownerTestOS(t) // live means its owning daemon runs: jcode's owner is read on macOS and Linux
	t.Parallel()
	seid := newFakeJcode(t)
	a, id, lane, _ := repoBoard(t, seid)
	one := seid.sessionAt(t, "octopus", 2000, true, lane)
	two := seid.sessionAt(t, "octopus", 3000, true, a.Cwd)
	// Both owned by a daemon that runs (pid 1 always does).
	own(t, seid.home, one, 1)
	own(t, seid.home, two, 1)
	r := execute(t, a, "answer", id, "yes", "--as", "jhf")
	got, _ := r["receipt"].(string)
	if !strings.HasPrefix(got, "pending, not delivered: ") || !strings.Contains(got, "two live") || !strings.Contains(got, one) || !strings.Contains(got, two) {
		t.Fatalf("receipt %q: want not delivered, two live sessions %s and %s named", got, one, two)
	}
	if m := seid.messages(); len(m) != 0 {
		t.Fatalf("a guess was delivered: %q", m)
	}
}

// finch's review of 68795dfb, S1: an octopus whose owner jcode did not
// record, in another repository, its daemon willing to take it, and none
// in the board's: the answer is not handed to it, and the receipt names it
// as working in another repository.
func TestAnswerNeverToUnknownOwnerInAnotherRepo(t *testing.T) {
	t.Parallel()
	seid := newFakeJcode(t)
	global := newFakeJcode(t)
	a, id, _, lodgebook := repoBoard(t, global, seid)
	other := global.sessionAt(t, "octopus", 3000, true, lodgebook) // no owner recorded
	r := execute(t, a, "answer", id, "yes, in the caller", "--as", "jhf")
	got, _ := r["receipt"].(string)
	if !strings.HasPrefix(got, "pending, not delivered: ") || !strings.Contains(got, other) || !strings.Contains(got, "another repository") {
		t.Fatalf("receipt %q: want not delivered, naming %s in another repository", got, other)
	}
	if m := global.messages(); len(m) != 0 {
		t.Fatalf("octopus in another repository (owner unknown) got %q", m)
	}
}

// finch's SHOULD: octopus's session in the board's repository is closed,
// its daemon still running (a shared daemon outlives its sessions): the
// answer is not handed to it, the receipt says it is closed, and
// octopus's next session there takes it.
func TestAnswerNeverToClosedSessionOnRunningDaemon(t *testing.T) {
	t.Parallel()
	seid := newFakeJcode(t)
	a, id, lane, _ := repoBoard(t, seid)
	closed := seid.sessionAt(t, "octopus", 2000, true, lane) // its daemon would still take it
	f := filepath.Join(seid.home, "sessions", closed+".json")
	b, err := os.ReadFile(f)
	if err != nil || !strings.Contains(string(b), `"status":"Active"`) {
		t.Fatalf("session file %s: %v\n%s", f, err, b)
	}
	if err := os.WriteFile(f, []byte(strings.Replace(string(b), `"status":"Active"`, `"status":"Closed"`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	own(t, seid.home, closed, 1) // its daemon runs (pid 1 always does)
	r := execute(t, a, "answer", id, "yes", "--as", "jhf")
	got, _ := r["receipt"].(string)
	if !strings.HasPrefix(got, "pending, not delivered: ") || !strings.Contains(got, closed+" is closed") {
		t.Fatalf("receipt %q: want not delivered, %s is closed", got, closed)
	}
	if m := seid.messages(); len(m) != 0 {
		t.Fatalf("the closed octopus got %q", m)
	}
	none := func(string) string { return "" }
	next := seid.sessionAt(t, "octopus", 3000, true, lane)
	if d, err := DeliverPending(context.Background(), seid.home, next, none); err != nil || len(d) != 1 || d[0] != id+" answer 1" {
		t.Fatalf("octopus's next session delivered %v (err %v), want [%s answer 1]", d, err, id)
	}
}
