package piginbox

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// xkc80k: at a turn end the task's open checks are the todos.
func row(stage, notes string, checks ...string) []byte {
	var acc []string
	for _, c := range checks {
		state, text, _ := strings.Cut(c, "|")
		acc = append(acc, fmt.Sprintf(`{"text":%q,"state":%q,"checked":%v}`, text, state, state == "ticked"))
	}
	return []byte(fmt.Sprintf(`{"id":"abc123","state":"doing","stage":%q,"notes":%q,"acceptance":[%s]}`+"\n", stage, notes, strings.Join(acc, ",")))
}

func end(p *Poker, rows []byte, head string) string {
	return p.End(TurnEnd{Path: filepath.Join(os.TempDir(), "xkc80k-idle-test", "marker.json"), Member: "wren", Rows: rows, Head: head, Now: time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)})
}

// Check 1: a turn ends with check 2 open and no wait: the next turn is a poke naming check 2.
func TestPokeNamesTheOpenCheck(t *testing.T) {
	rows := row("active", "check 1: SHA abc", "ticked|first thing", "open|second thing", "open|@crab: third thing")
	got := end(&Poker{}, rows, "h1")
	for _, want := range []string{"abc123", "check 2", "second thing", "progress", "verified wait", "no progress"} {
		if !strings.Contains(got, want) {
			t.Errorf("poke lacks %q:\n%s", want, got)
		}
	}
	for _, bad := range []string{"check 1", "third thing"} {
		if strings.Contains(got, bad) {
			t.Errorf("poke names %q, which is ticked or another party's:\n%s", bad, got)
		}
	}
}

// Check 2: a recorded wait (CI, a date, a person's answer, a review) is a blocker, not a poke.
func TestPokeIsSuppressedByARecordedWait(t *testing.T) {
	for _, stage := range []string{"waiting", "asked", "review"} {
		if got := end(&Poker{}, row(stage, "", "open|second thing"), "h1"); got != "" {
			t.Errorf("stage %s: poked %q", stage, got)
		}
	}
	if got := end(&Poker{}, nil, "h1"); got != "" {
		t.Errorf("no doing task: poked %q", got)
	}
}

// Never mid-turn: a busy end pokes nothing and spends none of the budget.
func TestPokeNeverComesWhenWorkFollows(t *testing.T) {
	p := &Poker{}
	rows := row("active", "", "open|second thing")
	for i := 0; i < 5; i++ {
		if got := p.End(TurnEnd{Path: filepath.Join(t.TempDir(), "m.json"), Member: "wren", Busy: true, Rows: rows}); got != "" {
			t.Fatalf("busy end %d poked %q", i, got)
		}
	}
	if got := end(p, rows, ""); got == "" {
		t.Fatal("the busy ends spent the budget")
	}
}

// Check 3: two pokes per unchanged state, then none (the idle notice tells the coordinator).
func TestPokeStopsAfterTheCapOnAnUnchangedState(t *testing.T) {
	p := &Poker{}
	rows := row("active", "", "open|second thing")
	var got []bool
	for i := 0; i < 5; i++ {
		got = append(got, end(p, rows, "h1") != "")
	}
	want := []bool{true, true, false, false, false}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("pokes per unchanged turn end = %v; want %v", got, want)
	}
}

// Progress resets the budget: a new note, a tick, a commit.
func TestPokeBudgetResetsOnANoteATickOrACommit(t *testing.T) {
	base := row("active", "", "open|one", "open|two")
	for name, next := range map[string]struct {
		rows []byte
		head string
	}{
		"note":   {row("active", "a new note", "open|one", "open|two"), "h1"},
		"tick":   {row("active", "", "ticked|one", "open|two"), "h1"},
		"commit": {base, "h2"},
	} {
		p := &Poker{}
		end(p, base, "h1")
		end(p, base, "h1")
		if end(p, base, "h1") != "" {
			t.Fatalf("%s: the cap did not hold", name)
		}
		if end(p, next.rows, next.head) == "" {
			t.Errorf("%s: progress did not reset the budget", name)
		}
	}
}

// A check ticked without its "check N:" note is asked for.
func TestPokeAsksForEvidenceOfATickedCheck(t *testing.T) {
	got := end(&Poker{}, row("active", "check 1: SHA abc", "ticked|one", "ticked|two"), "h1")
	if !strings.Contains(got, "check 2") || !strings.Contains(got, "hug task note abc123") || strings.Contains(got, "check 1") {
		t.Errorf("poke = %q; want it to ask for the evidence of check 2 only, with a hug task note fix", got)
	}
}

// All own checks ticked, the task still active: say how review starts.
func TestPokeSaysHowReviewStarts(t *testing.T) {
	got := end(&Poker{}, row("active", "check 1: e", "ticked|one", "open|@crab: live"), "h1")
	if !strings.Contains(got, "hug task review abc123 --by") {
		t.Errorf("poke = %q; want the review command", got)
	}
	if got := end(&Poker{}, row("active", "", "open|@crab: live"), "h1"); got != "" {
		t.Errorf("a task with no own check poked %q", got)
	}
}

// A person's own pig (no HUG_TEAM_IDLE: not under hug team run) is never poked.
func TestPokeOnlyUnderHugTeamRun(t *testing.T) {
	rows := row("active", "", "open|second thing")
	if got := (&Poker{}).End(TurnEnd{Member: "wren", Rows: rows, Head: "h1"}); got != "" {
		t.Errorf("no idle marker path: poked %q", got)
	}
	if got := (&Poker{}).End(TurnEnd{Path: filepath.Join(t.TempDir(), "m.json"), Member: "wren", Rows: rows, Head: "h1"}); got == "" {
		t.Error("under hug team run: not poked")
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// The pig runs in the project folder; the member commits on branch ID in its
// own worktree. A commit there moves the head the budget sees.
func TestTaskHeadFollowsTheTaskBranchInAnotherWorktree(t *testing.T) {
	repo := t.TempDir()
	git(t, repo, "init", "-q", "-b", "main")
	git(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	wt := filepath.Join(t.TempDir(), "wt")
	git(t, repo, "worktree", "add", "-q", wt, "-b", "abc123")
	rows := []byte(`{"id":"abc123","state":"doing","stage":"active","branch":"main","worktree":` + fmt.Sprintf("%q", repo) + `}` + "\n")
	before := TaskHead(repo, rows)
	git(t, wt, "commit", "-q", "--allow-empty", "-m", "work")
	after := TaskHead(repo, rows)
	if want := git(t, wt, "rev-parse", "HEAD"); after != want || after == before {
		t.Fatalf("head before %s, after %s; want it to move to the worktree's commit %s", before, after, want)
	}
	// No branch named by the task: the row's worktree decides.
	other := []byte(`{"id":"nobranch","state":"doing","stage":"active","worktree":` + fmt.Sprintf("%q", wt) + `}` + "\n")
	if got, want := TaskHead(repo, other), git(t, wt, "rev-parse", "HEAD"); got != want {
		t.Errorf("no task branch: head %s; want the row's worktree head %s", got, want)
	}
}

// ywbp42: a task approved by its reviewer (the row says landing: the SHA) is
// waiting for the coordinator's land; its engineer has nothing to do, so a
// stalled member is not poked about it, kwfnsj put the word in the TUI and
// plan only and left stage "active" for every other reader.
func TestPokeSkipsATaskThatIsApprovedAndWaitingForTheLand(t *testing.T) {
	r := string(row("active", "check 1: SHA abc", "ticked|first thing", "ticked|second thing"))
	landing := strings.Replace(r, `"state":"doing"`, `"state":"doing","landing":"add506cea02df95e68ee02677a092f669b7a15ef"`, 1)
	if got, _ := (&Poker{}).Poke([]byte(strings.TrimSpace(landing)), "h1", ""); !strings.Contains(r, "ticked") || got != "" {
		t.Errorf("an approved task waiting for the land was poked:\n%s", got)
	}
	if id := ActiveTask([]byte(landing)); id != "" {
		t.Errorf("ActiveTask names %s, an approved task waiting for the land", id)
	}
	// The same row without the approval is still poked: the guard is the landing.
	if got, _ := (&Poker{}).Poke([]byte(strings.TrimSpace(r)), "h1", ""); !strings.Contains(got, "no review") && got == "" {
		t.Errorf("an unapproved task with all checks ticked is not poked")
	}
}
