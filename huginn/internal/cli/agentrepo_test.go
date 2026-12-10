package cli

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/agylive"
	"github.com/veridit/hug/huginn/agylive/agytest"
	"github.com/veridit/hug/huginn/internal/harness"
)

// 1kgdex: 85a5ht's rule for every harness. A board's item for a name
// reaches a PiG run or an Antigravity conversation of that name only in
// the board's repository (its folder or a worktree of it): never one in
// another repository, two live ones there are refused, and with none it
// waits for the name's next session there.

// otherRepo is another git repository (lodgebook).
func otherRepo(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	git(t, d, "init", "-q", "-b", "main")
	return d
}

// pigBoard is a board with no coordinator and a task octopus is doing, who
// asked jhf a question; its jcode home is empty, its PiG folders pigs.
func pigBoard(t *testing.T) (a *App, id, home string) {
	t.Helper()
	a = app(t)
	home = t.TempDir()
	a.JcodeHomes = []string{home}
	execute(t, a, "init")
	id = execute(t, a, "new", "Free String buffers", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "octopus", "--model", "m")
	execute(t, a, "ask", id, "--to", "jhf", "free them in the caller?", "--as", "octopus")
	return a, id, home
}

func pigDirs(ps ...*fakePig) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.dir)
	}
	return out
}

// Check 1 and 3 (PiG): only a pig run called octopus in another
// repository: it gets nothing, the receipt says why, and the answer waits
// for octopus's next session in the board's repository.
func TestPigSameNameInAnotherRepoWaits(t *testing.T) {
	t.Parallel()
	a, id, home := pigBoard(t)
	lodgebook := newFakePigAs(t, "octopus", "pig-octopus-lodgebook", otherRepo(t), true)
	a.PigAgentDirs = pigDirs(lodgebook)
	r := execute(t, a, "answer", id, "yes, in the caller", "--as", "jhf")
	got, _ := r["receipt"].(string)
	if !strings.HasPrefix(got, "pending, not delivered: ") || !strings.Contains(got, "pig-octopus-lodgebook") || !strings.Contains(got, "another repository") {
		t.Fatalf("receipt %q: want not delivered, naming pig-octopus-lodgebook in another repository", got)
	}
	if m := lodgebook.messages(); len(m) != 0 {
		t.Fatalf("the pig run in another repository got %q", m)
	}
	if items, _ := harness.Pending(home, "octopus"); len(items) != 1 {
		t.Fatalf("pending for octopus holds %d items, want 1 (it waits)", len(items))
	}
}

// Check 1 (PiG): a pig run octopus in the board's repository (a worktree
// of it) and a newer one in another repository: the board's gets it.
func TestPigInBoardRepoBeatsNewerElsewhere(t *testing.T) {
	t.Parallel()
	a, id, _ := pigBoard(t)
	lane := filepath.Join(a.Cwd, ".pig-lane")
	git(t, a.Cwd, "worktree", "add", "-q", "-b", "lane", lane)
	mine := newFakePigAs(t, "octopus", "pig-octopus-seid", lane, true)
	other := newFakePigAs(t, "octopus", "pig-octopus-lodgebook", otherRepo(t), true)
	a.PigAgentDirs = pigDirs(mine, other)
	r := execute(t, a, "answer", id, "yes, in the caller", "--as", "jhf")
	if got, _ := r["receipt"].(string); !strings.HasPrefix(got, "pending, delivered to octopus (pig-octopus-seid)") {
		t.Fatalf("receipt %q: want delivered to pig-octopus-seid", got)
	}
	if m := other.messages(); len(m) != 0 {
		t.Fatalf("the pig run in another repository got %q", m)
	}
	if m := mine.messages(); len(m) != 1 {
		t.Fatalf("the board's pig run got %d messages, want 1", len(m))
	}
}

// Check 2 (PiG): two pig runs called octopus in the board's repository:
// refused, both named, neither gets it.
func TestPigTwoInBoardRepoRefused(t *testing.T) {
	t.Parallel()
	a, id, _ := pigBoard(t)
	one := newFakePigAs(t, "octopus", "pig-octopus-one", a.Cwd, true)
	two := newFakePigAs(t, "octopus", "pig-octopus-two", a.Cwd, true)
	a.PigAgentDirs = pigDirs(one, two)
	r := execute(t, a, "answer", id, "yes", "--as", "jhf")
	got, _ := r["receipt"].(string)
	if !strings.HasPrefix(got, "pending, not delivered: ") || !strings.Contains(got, "two live") || !strings.Contains(got, "pig-octopus-one") || !strings.Contains(got, "pig-octopus-two") {
		t.Fatalf("receipt %q: want not delivered, two live pig runs named", got)
	}
	if n := len(one.messages()) + len(two.messages()); n != 0 {
		t.Fatalf("a guess was delivered: %d messages", n)
	}
}

// Two live jcode sessions called octopus in the board's repository are
// refused, and that refusal is not undone by another harness: a pig run
// octopus there gets nothing either (two candidates, never guessed).
func TestJcodeTwoLiveStopsOtherHarnesses(t *testing.T) {
	ownerTestOS(t)
	t.Parallel()
	a, id, _ := pigBoard(t)
	jc := newFakeJcode(t)
	a.JcodeHomes = []string{jc.at(t, a)}
	s1 := jc.session(t, "octopus", 2000, true)
	s2 := jc.session(t, "octopus", 3000, true)
	own(t, jc.home, s1, 1) // live: their daemon runs (pid 1 always does)
	own(t, jc.home, s2, 1)
	pig := newFakePigAs(t, "octopus", "pig-octopus-seid", a.Cwd, true)
	a.PigAgentDirs = pigDirs(pig)
	r := execute(t, a, "answer", id, "yes", "--as", "jhf")
	if got, _ := r["receipt"].(string); !strings.HasPrefix(got, "pending, not delivered: ") || !strings.Contains(got, "two live") {
		t.Fatalf("receipt %q: want not delivered, two live jcode sessions", got)
	}
	if m := pig.messages(); len(m) != 0 {
		t.Fatalf("the pig run got it after jcode refused two: %q", m)
	}
}

const agyConv2 = "3b392459-f5a4-439d-a6e4-fc0580a5971e"

// bind2 binds a second conversation to name on r's server, working in
// cwd, seen after the first (the newest).
func (r *agyRig) bind2(t *testing.T, name, cwd string) {
	t.Helper()
	r.ls.Set(agyConv2, "RUN_STATE_IDLE", false)
	if err := agylive.Bind(r.base, agylive.Binding{Conversation: agyConv2, LSAddress: r.ls.Addr(), CSRFToken: agyToken, AgentAPI: r.exe}, name); err != nil {
		t.Fatal(err)
	}
	r.seen(t, agyConv2, cwd)
}

// Check 1 (Antigravity): wolf's conversation in the board's repository
// and a newer one bound to wolf in another repository: the board's gets
// it, the other is never sent to.
func TestAgyInBoardRepoBeatsNewerElsewhere(t *testing.T) {
	t.Parallel()
	r := newAgyRig(t)
	a, id := agyBoard(t, r, nil)
	r.bind2(t, "wolf", otherRepo(t))
	req := execute(t, a, "request", id, "rename the flag", "--as", "jhf")
	if rc := toStringAny(req["receipt"]); !strings.HasPrefix(rc, "pending, delivered to wolf (agy:"+agyConv+")") {
		t.Fatalf("receipt %q: want delivered to wolf's conversation in the board's repository", rc)
	}
	for _, c := range agytest.Calls(r.log) {
		if strings.Contains(c, agyConv2) {
			t.Fatalf("agentapi sent to the conversation in another repository: %q", c)
		}
	}
}

// Check 2 (Antigravity): two live conversations bound to wolf in the
// board's repository: refused, both named, agentapi never runs.
func TestAgyTwoInBoardRepoRefused(t *testing.T) {
	t.Parallel()
	r := newAgyRig(t)
	a, id := agyBoard(t, r, nil)
	r.bind2(t, "wolf", a.Cwd)
	req := execute(t, a, "request", id, "rename the flag", "--as", "jhf")
	rc := toStringAny(req["receipt"])
	if !strings.HasPrefix(rc, "pending, not delivered: ") || !strings.Contains(rc, "two live") || !strings.Contains(rc, agyConv) || !strings.Contains(rc, agyConv2) {
		t.Fatalf("receipt %q: want not delivered, two live conversations named", rc)
	}
	if n := agytest.Calls(r.log); len(n) != 0 {
		t.Fatalf("agentapi ran: %q", n)
	}
}

// Check 3 (Antigravity): an item waiting for wolf is taken at a turn's
// start only by a conversation in the board's repository; one bound to
// wolf in another repository leaves it waiting.
func TestAgyPendingOnlyInBoardRepo(t *testing.T) {
	t.Parallel()
	r := newAgyRig(t)
	a, id := agyBoard(t, r, nil)
	r.bind2(t, "wolf", otherRepo(t))
	r.ls.Close()
	req := execute(t, a, "request", id, "rename the flag", "--as", "jhf")
	if rc := toStringAny(req["receipt"]); !strings.HasPrefix(rc, "pending, not delivered: ") {
		t.Fatalf("receipt %q", rc)
	}
	ctx := context.Background()
	if got, err := DeliverPendingAgy(ctx, r.base, agyConv2, []string{"wolf"}, a.JcodeHomes); err != nil || len(got) != 0 {
		t.Fatalf("the conversation in another repository took %+v (err %v)", got, err)
	}
	if items, _ := harness.Pending(harness.NeutralPendingHome(r.base), "wolf"); len(items) != 1 {
		t.Fatalf("pending for wolf holds %d items after the other repository's turn, want 1", len(items))
	}
	got, err := DeliverPendingAgy(ctx, r.base, agyConv, []string{"wolf"}, a.JcodeHomes)
	if err != nil || len(got) != 1 || got[0].Item != id+" request 1" {
		t.Fatalf("wolf's conversation in the board's repository: %+v %v", got, err)
	}
}

// A pig run that recorded no folder is in no repository: it never gets a
// board's item (1kgdex, crab's ruling 23:01Z: no cwd, not in the repo).
func TestPigWithNoFolderWaits(t *testing.T) {
	t.Parallel()
	a, id, home := pigBoard(t)
	nowhere := newFakePigAs(t, "octopus", "pig-octopus-nowhere", "", true)
	a.PigAgentDirs = pigDirs(nowhere)
	r := execute(t, a, "answer", id, "yes", "--as", "jhf")
	if got, _ := r["receipt"].(string); !strings.HasPrefix(got, "pending, not delivered: ") || !strings.Contains(got, "pig-octopus-nowhere") {
		t.Fatalf("receipt %q: want not delivered, naming pig-octopus-nowhere", got)
	}
	if m := nowhere.messages(); len(m) != 0 {
		t.Fatalf("the pig run with no folder got %q", m)
	}
	if items, _ := harness.Pending(home, "octopus"); len(items) != 1 {
		t.Fatalf("pending for octopus holds %d items, want 1", len(items))
	}
}

// Two live pig runs called wolf in the board's repository are refused,
// and wolf's live Antigravity conversation there does not get it either:
// another harness never undoes the refusal.
func TestPigTwoLiveStopsAgy(t *testing.T) {
	t.Parallel()
	r := newAgyRig(t)
	a, id := agyBoard(t, r, nil)
	one := newFakePigAs(t, "wolf", "pig-wolf-one", a.Cwd, true)
	two := newFakePigAs(t, "wolf", "pig-wolf-two", a.Cwd, true)
	a.PigAgentDirs = pigDirs(one, two)
	req := execute(t, a, "request", id, "rename the flag", "--as", "jhf")
	if rc := toStringAny(req["receipt"]); !strings.Contains(rc, "two live PiG sessions") || strings.Contains(rc, "delivered to wolf (") {
		t.Fatalf("receipt %q: want wolf not delivered, two live PiG sessions", rc)
	}
	if n := agytest.Calls(r.log); len(n) != 0 {
		t.Fatalf("agentapi ran after two pig runs were refused: %q", n)
	}
	if n := len(one.messages()) + len(two.messages()); n != 0 {
		t.Fatalf("a pig run got it: %d messages", n)
	}
}

// finch's review of eb1c01d0, A1: wolf's only Antigravity conversation
// works in another repository: nothing is sent to it, and the receipt
// names the conversation and its folder as working in another repository.
func TestAgySameNameInAnotherRepoNamed(t *testing.T) {
	t.Parallel()
	r := newAgyRig(t)
	a, id := agyBoard(t, r, nil)
	there := otherRepo(t)
	r.seen(t, agyConv, there)
	before := len(agytest.Calls(r.log))
	req := execute(t, a, "request", id, "rename the flag", "--as", "jhf")
	rc := toStringAny(req["receipt"])
	if !strings.HasPrefix(rc, "pending, not delivered: ") || !strings.Contains(rc, agyConv+" in "+there) || !strings.Contains(rc, "another repository") {
		t.Fatalf("receipt %q: want not delivered, naming wolf's conversation %s in %s, another repository", rc, agyConv, there)
	}
	if calls := agytest.Calls(r.log)[before:]; len(calls) != 0 {
		t.Fatalf("agentapi was called for the conversation in another repository: %q", calls)
	}
}
