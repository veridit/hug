package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

const tenTags = `tags = ["alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta", "iota", "kappa"]` + "\n"

// untaggedBoard is a board listing ten tags: beta on two open tasks, gamma
// on one, iota only on a dropped one (a closed task counts for nothing), and
// two open tasks with no tag at all.
func untaggedBoard(t *testing.T) (*App, []string) {
	t.Helper()
	a := app(t)
	execute(t, a, "init")
	toml := filepath.Join(a.Cwd, TaskDir, task.ConfigName)
	b, _ := os.ReadFile(toml)
	if e := os.WriteFile(toml, append(b, tenTags...), 0o644); e != nil {
		t.Fatal(e)
	}
	mk := func(title string, tags ...string) string {
		args := []string{"new", title, "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"}
		for _, tag := range tags {
			args = append(args, "--label", tag)
		}
		return execute(t, a, args...)["task"].(Reply)["id"].(string)
	}
	mk("b1", "beta")
	mk("b2", "beta")
	mk("g1", "gamma")
	execute(t, a, "drop", mk("i1", "iota"), "not needed")
	return a, []string{mk("u1"), mk("u2")}
}

// np32aj check 1: a new task without --tag, on a board that lists tags,
// gets one next: line naming the tags, the most used first by count on open
// tasks, at most eight, then "N more: hug task tags". NAME stays a
// placeholder.
func TestNewWithoutTagOffersTheBoardsTags(t *testing.T) {
	t.Parallel()
	a, _ := untaggedBoard(t)
	r := execute(t, a, "new", "Fresh", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")
	id := r["task"].(Reply)["id"].(string)
	want := "hug task set " + id + " --tag NAME   (tags: beta, gamma, alpha, delta, epsilon, zeta, eta, theta, 2 more: hug task tags)"
	if r["next"] != want {
		t.Fatalf("next:\n got %q\nwant %q", r["next"], want)
	}
	_, out := runText(a, "new", "Second", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")
	if !strings.Contains(out, "\nnext: hug task set ") || !strings.Contains(out, " --tag NAME   (tags: beta, gamma, alpha,") {
		t.Fatalf("text output:\n%s", out)
	}
}

// np32aj ruling 2: new takes --tag itself, repeatable, one word each; the
// task is born tagged and the tag line is not said.
func TestNewTakesTagAtBirth(t *testing.T) {
	t.Parallel()
	a, _ := untaggedBoard(t)
	r := execute(t, a, "new", "Tagged", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--tag", "alpha", "--tag", "pr")
	id := r["task"].(Reply)["id"].(string)
	if f := taskFile(t, a, id); !strings.Contains(f, `labels: ["alpha", "pr"]`) {
		t.Fatalf("labels:\n%s", f)
	}
	if strings.Contains(r["next"].(string), "--tag NAME") {
		t.Fatalf("a tagged new offers tags again: %v", r["next"])
	}
	code, out := runText(a, "new", "Bad", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--tag", "two words")
	if code != 2 || !strings.Contains(out, `a tag is one word: "two words"`) || !strings.Contains(out, `fix: hug task new "Bad" --tag two-words`) {
		t.Fatalf("two words: exit %d\n%s", code, out)
	}
	// One check for both: set --tag words it the same way.
	id = execute(t, a, "new", "Plain", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	code, out = runText(a, "set", id, "--tag", "two words")
	if code != 2 || !strings.Contains(out, `a tag is one word: "two words"`) || !strings.Contains(out, "fix: hug task set "+id+" --tag two-words") {
		t.Fatalf("set two words: exit %d\n%s", code, out)
	}
}

// np32aj ruling 1: a board with no list says nothing about tags.
func TestNewOnBoardWithoutTagListSaysNothing(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	r := execute(t, a, "new", "Plain", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")
	if next := r["next"].(string); !strings.HasPrefix(next, "hug task take ") {
		t.Fatalf("next: %q", next)
	}
	if code, out := runText(a, "lint"); code != 0 || strings.Contains(out, "untagged") {
		t.Fatalf("lint without a list: %d\n%s", code, out)
	}
}

// np32aj check 2 and ruling 3: lint advises, once for the board, on open
// tasks with no tag when the board lists tags; it is not an error.
func TestLintAdvisesUntaggedOnce(t *testing.T) {
	t.Parallel()
	a, ids := untaggedBoard(t)
	code, out := runText(a, "lint")
	if code != 0 {
		t.Fatalf("advice failed lint: exit %d\n%s", code, out)
	}
	// The overview: one row for the board, not one per task.
	if !strings.Contains(out, "1 finding (0 broken) on 1 task, in 1 code:") || strings.Count(out, "  untagged  -> hug task set ") != 1 {
		t.Fatalf("want one board row for untagged:\n%s", out)
	}
	code, out = runText(a, "lint", "--code", "untagged")
	if code != 0 || strings.Count(out, "[untagged]") != 1 || !strings.Contains(out, "2 of 5 open tasks have no tag (first by rank: "+ids[0]+", "+ids[1]+")") || !strings.Contains(out, "fix: hug task set "+ids[0]+" --tag NAME") {
		t.Fatalf("lint --code untagged (exit %d), want one finding saying 2 of 5 open:\n%s", code, out)
	}
	// A task's own lint is not told: the advice is for the board.
	if _, out = runText(a, "lint", ids[0]); strings.Contains(out, "untagged") {
		t.Fatalf("lint ID repeats the board's advice:\n%s", out)
	}
	if _, sum := runText(a, "lint", "--summary"); !strings.Contains(sum, "untagged") {
		t.Fatalf("summary lacks the code:\n%s", sum)
	}
	// Tag the two: the advice goes.
	execute(t, a, append([]string{"set"}, append(ids, "--tag", "alpha")...)...)
	if _, out = runText(a, "lint"); strings.Contains(out, "untagged") {
		t.Fatalf("still advised after tagging:\n%s", out)
	}
}

// np32aj: with more than five untagged tasks the advice names the first
// five by rank and then "N more".
func TestLintUntaggedNamesFiveThenMore(t *testing.T) {
	t.Parallel()
	a, ids := untaggedBoard(t)
	for i := 0; i < 4; i++ {
		ids = append(ids, execute(t, a, "new", "more", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string))
	}
	_, out := runText(a, "lint", "--code", "untagged")
	if !strings.Contains(out, "6 of 9 open tasks have no tag (first by rank: ") || !strings.Contains(out, ", 1 more)") {
		t.Fatalf("want five ids then 1 more:\n%s", out)
	}
}
