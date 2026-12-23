package cli

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// hthb2n: set takes several ids when the only field is --tag, so the TUI's
// tag+ and tag- on marked rows write once, through set's own code.

func tagBoard(t *testing.T, titles ...string) (*App, []string) {
	t.Helper()
	a := app(t)
	execute(t, a, "init")
	var ids []string
	for _, title := range titles {
		ids = append(ids, execute(t, a, "new", title, "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string))
	}
	return a, ids
}

func boardCommits(t *testing.T, a *App) int {
	t.Helper()
	n, e := strconv.Atoi(strings.TrimSpace(git(t, filepath.Join(a.Cwd, TaskDir), "rev-list", "--count", "HEAD")))
	if e != nil {
		t.Fatal(e)
	}
	return n
}

// check 1: three ids, one tag, one board commit; --tag ui= removes it from all.
func TestSetTagManyIsOneCommit(t *testing.T) {
	t.Parallel()
	a, ids := tagBoard(t, "One", "Two", "Three")
	before := boardCommits(t, a)
	r := execute(t, a, append(append([]string{"set"}, ids...), "--tag", "ui")...)
	if got := boardCommits(t, a) - before; got != 1 {
		t.Fatalf("set on 3 ids made %d board commits, want 1", got)
	}
	for _, id := range ids {
		if f := taskFile(t, a, id); !strings.Contains(f, `"ui"`) {
			t.Errorf("%s lacks the tag:\n%s", id, f)
		}
	}
	if r["message"] != "#ui on 3 tasks" {
		t.Errorf("message %q, want %q", r["message"], "#ui on 3 tasks")
	}
	// Again: every step changes something, so this one says it changed nothing.
	before = boardCommits(t, a)
	r = execute(t, a, append(append([]string{"set"}, ids...), "--tag", "ui")...)
	if r["message"] != "#ui already on 3 of 3" || r["changed"] != false || boardCommits(t, a) != before {
		t.Errorf("a second add: message %q changed %v commits %d (was %d)", r["message"], r["changed"], boardCommits(t, a), before)
	}
	r = execute(t, a, append(append([]string{"set"}, ids...), "--tag", "ui=")...)
	if got := boardCommits(t, a) - before; got != 1 {
		t.Fatalf("removing made %d board commits, want 1", got)
	}
	for _, id := range ids {
		if f := taskFile(t, a, id); strings.Contains(f, `"ui"`) {
			t.Errorf("%s still has the tag:\n%s", id, f)
		}
	}
	if r["message"] != "#ui off 3 tasks" {
		t.Errorf("message %q, want %q", r["message"], "#ui off 3 tasks")
	}
}

// check 1, partly there: the message counts what changed.
func TestSetTagManySaysWhatChanged(t *testing.T) {
	t.Parallel()
	a, ids := tagBoard(t, "One", "Two", "Three")
	execute(t, a, "set", ids[0], "--tag", "ui")
	r := execute(t, a, append(append([]string{"set"}, ids...), "--tag", "ui")...)
	if r["message"] != "#ui on 2 tasks; already on 1 of 3" {
		t.Errorf("message %q, want %q", r["message"], "#ui on 2 tasks; already on 1 of 3")
	}
	if f := taskFile(t, a, ids[2]); !strings.Contains(f, `"ui"`) {
		t.Errorf("the third lacks the tag:\n%s", f)
	}
	r = execute(t, a, "set", ids[0], ids[1], ids[2], "--tag", "api=")
	if r["message"] != "#api not on 3 of 3" || r["changed"] != false {
		t.Errorf("removing a tag nobody has: message %q changed %v", r["message"], r["changed"])
	}
	r = execute(t, a, "set", ids[0], "--tag", "ui")
	if r["message"] != "#ui already on 1 of 1" {
		t.Errorf("one id: message %q", r["message"])
	}
}

// crab ruling 3: one target refused, none changed, the message names it.
func TestSetTagManyRefusesAllOrNone(t *testing.T) {
	t.Parallel()
	a, ids := tagBoard(t, "One", "Two")
	before := boardCommits(t, a)
	_, err := a.Execute(context.Background(), []string{"set", ids[0], "zzzzzz", ids[1], "--tag", "ui"})
	if err == nil {
		t.Fatal("set with an unknown id succeeded")
	}
	if !strings.Contains(err.Error(), "zzzzzz") {
		t.Errorf("the refusal does not name the id: %v", err)
	}
	if _, _, fix := ErrorDetails(err); !strings.HasPrefix(fix, "hug task ") {
		t.Errorf("fix %q", fix)
	}
	for _, id := range ids {
		if f := taskFile(t, a, id); strings.Contains(f, `"ui"`) {
			t.Errorf("%s was changed though one target refused:\n%s", id, f)
		}
	}
	if boardCommits(t, a) != before {
		t.Errorf("a refused set committed")
	}
	// A tag that is not one word refuses at every target, naming the first.
	if _, err = a.Execute(context.Background(), []string{"set", ids[0], ids[1], "--tag", "two words"}); err == nil {
		t.Error("a two-word tag was accepted")
	}
}

// Several ids take --tag only: another field there is refused with a fix.
func TestSetManyIdsTakesOnlyTags(t *testing.T) {
	t.Parallel()
	a, ids := tagBoard(t, "One", "Two")
	_, err := a.Execute(context.Background(), []string{"set", ids[0], ids[1], "--tag", "ui", "--priority", "high"})
	if err == nil {
		t.Fatal("set --tag and --priority on two ids succeeded")
	}
	if _, problem, fix := ErrorDetails(err); !strings.Contains(problem, "only --tag") || !strings.HasPrefix(fix, "hug task set ") {
		t.Errorf("problem %q fix %q", problem, fix)
	}
	for _, id := range ids {
		if f := taskFile(t, a, id); strings.Contains(f, `"ui"`) {
			t.Errorf("%s was tagged though the command was refused:\n%s", id, f)
		}
	}
}

// crab ruling 4: a name no task has is accepted, with the unlisted-tag advice.
func TestSetTagManyUnlistedAdvice(t *testing.T) {
	t.Parallel()
	a, ids := tagBoard(t, "One", "Two")
	execute(t, a, "tags", "add", "listed")
	r := execute(t, a, "set", ids[0], ids[1], "--tag", "fresh")
	if r["message"] != "#fresh on 2 tasks" {
		t.Fatalf("message %q", r["message"])
	}
	l, _ := r["lint"].(*TaskLint)
	if l == nil || len(l.Findings) != 1 || l.Findings[0].Problem != "unlisted tag: fresh is not in hug.toml tags" || l.Fix != "hug task tags add fresh" {
		t.Fatalf("lint %+v, want the one unlisted-tag finding and its fix", l)
	}
	// What the TUI shows: the count, then the advice and its fix.
	want := "#fresh on 2 tasks · unlisted tag: fresh is not in hug.toml tags\nfix: hug task tags add fresh"
	if got := runSummary([]string{"set", ids[0], ids[1], "--tag", "fresh"}, r); got != want {
		t.Errorf("runSummary %q, want %q", got, want)
	}
	r = execute(t, a, "set", ids[0], ids[1], "--tag", "listed")
	if r["lint"] != nil {
		t.Errorf("a listed tag drew advice: %+v", r["lint"])
	}
}
