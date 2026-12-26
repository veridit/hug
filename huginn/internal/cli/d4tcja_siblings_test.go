package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// d4tcja: a bug is fixed as a family. The author names a WORD, hug searches
// the branch's tip itself and says which hits the branch did not touch.

// siblingRepo commits files on main, then a branch that changes only the
// lines edits names (file -> old text, new text), and returns to main.
func siblingRepo(t *testing.T, dir, branch string, files map[string]string, edits map[string][2]string) {
	t.Helper()
	write := func(name, text string) {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range files {
		write(name, text)
		git(t, dir, "add", name)
	}
	git(t, dir, "commit", "-q", "-m", "files")
	git(t, dir, "checkout", "-q", "-b", branch)
	for name, e := range edits {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), e[0]) {
			t.Fatalf("%s has no %q", name, e[0])
		}
		write(name, strings.Replace(string(b), e[0], e[1], 1))
		git(t, dir, "add", name)
	}
	git(t, dir, "commit", "-q", "-m", "fix")
	git(t, dir, "checkout", "-q", "main")
}

func TestSiblingsNameTheHitsTheBranchDidNotChange(t *testing.T) {
	t.Parallel()
	a := app(t)
	siblingRepo(t, a.Cwd, "fixb", map[string]string{
		"detail.go": "a\nb\nquestionMarkdown(x)\nd\ne\nf\ng\nh\nquestionMarkdown(y)\n",
		"land.go":   "1\n2\n3\n4\nquestionMarkdown(z)\n",
		"other.go":  "nothing here\n",
	}, map[string][2]string{"detail.go": {"questionMarkdown(x)", "questionMarkdown(x, true)"}})
	line, err := a.siblingsLine(context.Background(), a.Cwd, "fixb", []string{"questionMarkdown"})
	if err != nil {
		t.Fatal(err)
	}
	tip := git(t, a.Cwd, "rev-parse", "--short=7", "fixb")
	want := "siblings of questionMarkdown at " + tip + ": 3 hits in 2 files, 1 of the files changed here; not changed: detail.go:9, land.go:5"
	if line != want {
		t.Fatalf("got\n%s\nwant\n%s", line, want)
	}
}

// The shape of ad62aa: the fix is in gitbranch/output.go, and land.go has the
// same fault. Five names must reach five files, not stay in the first ones.
func TestSiblingsOfTheWaitDelayFixNameLandGo(t *testing.T) {
	t.Parallel()
	a := app(t)
	siblingRepo(t, a.Cwd, "fixw", map[string]string{
		"CHANGELOG.md":             "WaitDelay\n",
		"gitbranch/gitbranch.go":   "WaitDelay\n",
		"gitbranch/output.go":      "WaitDelay\nWaitDelay\nWaitDelay\nx\n",
		"gitbranch/output_test.go": "WaitDelay\n",
		"land/land.go":             "x\nWaitDelay\n",
	}, map[string][2]string{"gitbranch/output.go": {"x\n", "y\n"}})
	line, err := a.siblingsLine(context.Background(), a.Cwd, "fixw", []string{"WaitDelay"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(line, "land/land.go:2") || !strings.Contains(line, "(+2 more)") {
		t.Fatalf("land.go not named among five: %s", line)
	}
}

func TestSiblingsNameAtMostFiveAndCountTheRest(t *testing.T) {
	t.Parallel()
	a := app(t)
	body := "w\nw\nw\nw\nw\nw\nw\n"
	siblingRepo(t, a.Cwd, "fixm", map[string]string{"a.go": body + "x\n"}, map[string][2]string{"a.go": {"x\n", "y\n"}})
	line, err := a.siblingsLine(context.Background(), a.Cwd, "fixm", []string{"w"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(line, "7 hits in 1 files, 1 of the files changed here; not changed: a.go:1, a.go:2, a.go:3, a.go:4, a.go:5 (+2 more)") {
		t.Fatalf("got %s", line)
	}
}

func TestSiblingsNoHitsAndAFixedStringNotAPattern(t *testing.T) {
	t.Parallel()
	a := app(t)
	siblingRepo(t, a.Cwd, "fixn", map[string]string{"a.go": "f(x)\nfoo\n"}, map[string][2]string{"a.go": {"foo", "bar"}})
	line, err := a.siblingsLine(context.Background(), a.Cwd, "fixn", []string{"nothing", "f(x)", ".*"})
	if err != nil {
		t.Fatal(err)
	}
	// ".*" is a fixed string: no line holds it. (As a pattern it would match all.)
	if !strings.HasSuffix(line, "siblings of .* at "+git(t, a.Cwd, "rev-parse", "--short=7", "fixn")+": 0 hits") {
		t.Fatalf("a word is a fixed string, not a pattern: %s", line)
	}
	for _, want := range []string{"siblings of nothing at ", ": 0 hits | siblings of f(x) at ", ": 1 hits in 1 files, 1 of the files changed here; not changed: a.go:1 | siblings of .* at ", ": 0 hits"} {
		if !strings.Contains(line, want) {
			t.Fatalf("%q missing from %s", want, line)
		}
	}
}

func TestSiblingsOfAMissingBranchSaysSoWithAFix(t *testing.T) {
	t.Parallel()
	a := app(t)
	_, err := a.siblingsLine(context.Background(), a.Cwd, "nosuch", []string{"w"})
	if err == nil || !strings.Contains(err.Error(), "branch nosuch") {
		t.Fatalf("err %v", err)
	}
}

// bugBoard is reviewBoard with a bug taken on branch fixb, whose fix leaves
// one more hit of "pipeWait" in land.go.
func bugBoard(t *testing.T, jc *fakeJcode) (*App, string) {
	t.Helper()
	return typedBoard(t, jc, "bug")
}

// typedBoard is bugBoard for a task of the given type.
func typedBoard(t *testing.T, jc *fakeJcode, typ string) (*App, string) {
	t.Helper()
	a := app(t)
	a.JcodeHomes = []string{t.TempDir()}
	if jc != nil {
		a.JcodeHomes = []string{jc.at(t, a)}
	}
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	if code, out := runText(a, "people", "add", "jhf", "jorgen@veridit.no"); code != 0 {
		t.Fatalf("people add: %d\n%s", code, out)
	}
	siblingRepo(t, a.Cwd, "fixb", map[string]string{"out.go": "pipeWait()\n", "land.go": "pipeWait()\n"},
		map[string][2]string{"out.go": {"pipeWait()", "pipeWait(1)"}})
	id := execute(t, a, "new", "Pipe wait", "--type", typ, "--goal", "g", "--purpose", "p", "--principle", "q",
		"--accept", "one holds", "--accept", "jhf confirms on his board after the release")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "wolf", "--model", "m", "--branch", "fixb")
	return a, id
}

func TestAReviewOfABugIsAskedForSiblingsOnceThenPasses(t *testing.T) {
	t.Parallel()
	a, id := bugBoard(t, nil)
	code, out := runText(a, "review", id, "--by", "lion", "--as", "wolf")
	if code != 2 || !strings.Contains(out, "a bug is fixed as a family") || !strings.Contains(out, "fix: hug task review "+id+" --by lion --siblings WORD") {
		t.Fatalf("first review: exit %d\n%s", code, out)
	}
	f := taskFile(t, a, id)
	if strings.Contains(f, "doing/review") || !strings.Contains(f, " siblings asked") {
		t.Fatalf("the refusal must be recorded and the task not in review:\n%s", f)
	}
	if code, out = runText(a, "review", id, "--by", "lion", "--as", "wolf"); code != 0 {
		t.Fatalf("second review is not refused again: exit %d\n%s", code, out)
	}
	if f = taskFile(t, a, id); !strings.Contains(f, `review_by: "lion"`) {
		t.Fatalf("not in review after the second call:\n%s", f)
	}
}

func TestAFeatureAndAPersonAreNeverAskedForSiblings(t *testing.T) {
	t.Parallel()
	a, id := bugBoard(t, nil)
	// jhf is a person on this board: offered, never refused.
	if code, out := runText(a, "review", id, "--by", "lion", "--as", "jhf"); code != 0 || strings.Contains(taskFile(t, a, id), " siblings asked") {
		t.Fatalf("a person was refused or marked: exit %d\n%s", code, out)
	}
	b := app(t)
	execute(t, b, "init")
	fid := execute(t, b, "new", "A feature", "--type", "feature", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one holds")["task"].(Reply)["id"].(string)
	execute(t, b, "take", fid, "--as", "wolf", "--model", "m")
	if code, out := runText(b, "review", fid, "--by", "lion", "--as", "wolf"); code != 0 {
		t.Fatalf("a feature was refused: exit %d\n%s", code, out)
	}
}

func TestSiblingsNoneNeedsAWhyAndIsRecorded(t *testing.T) {
	t.Parallel()
	a, id := bugBoard(t, nil)
	code, out := runText(a, "review", id, "--by", "lion", "--as", "wolf", "--siblings", "none")
	if code != 2 || !strings.Contains(out, "--why") {
		t.Fatalf("none without why: exit %d\n%s", code, out)
	}
	if code, out = runText(a, "review", id, "--by", "lion", "--as", "wolf", "--siblings", "none", "--why", "the fault is in one generated file"); code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " siblings: none, the fault is in one generated file") {
		t.Fatalf("History lacks the line:\n%s", f)
	}
}

func TestTheTickToReviewIsNeverRefusedAndTheWordSendsTheLine(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	crab := jc.session(t, "crab", 2000, true)
	a, id := bugBoard(t, jc)
	// The last own check: the task goes to review, as today.
	r := execute(t, a, "check", id, "1", "go test names the case and passes", "--as", "wolf")
	said, _ := r["message"].(string)
	if !strings.Contains(said, "is in review by crab") || !strings.Contains(said, "siblings not searched: hug task review "+id+" --by crab --siblings WORD") {
		t.Fatalf("the tick's reply: %q", said)
	}
	msgs := jc.messages()
	if len(msgs) != 1 || !strings.Contains(msgs[0], " siblings: not searched") {
		t.Fatalf("the reviewer's message: %q", msgs)
	}
	// The word afterwards sends the reviewer the line.
	execute(t, a, "review", id, "--by", "crab", "--as", "wolf", "--siblings", "pipeWait")
	msgs = jc.messages()
	if len(msgs) != 2 {
		t.Fatalf("daemon got %d messages, want 2: %q", len(msgs), msgs)
	}
	sid, msg, _ := strings.Cut(msgs[1], "\x00")
	if sid != crab || !strings.Contains(msg, "siblings of pipeWait at ") || !strings.Contains(msg, "not changed: land.go:1") || strings.Contains(msg, "not searched") {
		t.Fatalf("message to %s:\n%s", sid, msg)
	}
}

// Review of d4tcja, 1: a line that was given reaches the reviewer whatever the
// type; "not searched" is said of bugs only.
func TestAGivenLineReachesTheReviewerOfAFeatureToo(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	jc.session(t, "crab", 2000, true)
	a, id := typedBoard(t, jc, "feature")
	execute(t, a, "check", id, "1", "go test names the case and passes", "--as", "wolf")
	if msgs := jc.messages(); len(msgs) != 1 || strings.Contains(msgs[0], "siblings") {
		t.Fatalf("a feature's review says nothing of siblings: %q", msgs)
	}
	execute(t, a, "review", id, "--by", "crab", "--as", "wolf", "--siblings", "pipeWait")
	msgs := jc.messages()
	if len(msgs) != 2 || !strings.Contains(msgs[1], "siblings of pipeWait at ") {
		t.Fatalf("the given line did not reach the reviewer of a feature: %q", msgs)
	}
}

// 2: when hug could not read what the branch changed it says so, and does not
// claim that nothing changed.
func TestSiblingsSayWhenTheBranchChangesAreUnknown(t *testing.T) {
	t.Parallel()
	a := app(t)
	siblingRepo(t, a.Cwd, "fixb", map[string]string{"a.go": "w\nw\n"}, map[string][2]string{"a.go": {"w\nw\n", "w\nx\n"}})
	git(t, a.Cwd, "branch", "onmain", "main") // the tip is already on main: no changes to read
	line, err := a.siblingsLine(context.Background(), a.Cwd, "onmain", []string{"w"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(line, "hug could not read what the branch changed") || strings.Contains(line, "of the files changed here") || !strings.Contains(line, "a.go:1") {
		t.Fatalf("got %s", line)
	}
}

// 3: a line break in WORD is refused, in --why folded to a space.
func TestALineBreakInAWordIsRefusedAndInAWhyFolded(t *testing.T) {
	t.Parallel()
	a, id := bugBoard(t, nil)
	code, out := runText(a, "review", id, "--by", "lion", "--as", "wolf", "--siblings", "pipe\nWait")
	if code != 2 || !strings.Contains(out, "line break") || !strings.Contains(out, "fix: hug task review "+id+" --by lion --siblings WORD") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if strings.Contains(taskFile(t, a, id), " siblings of ") {
		t.Fatal("a refused word was recorded")
	}
	if code, out = runText(a, "review", id, "--by", "lion", "--as", "wolf", "--siblings", "none", "--why", "one\ngenerated\r\nfile"); code != 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " siblings: none, one generated file\n") {
		t.Fatalf("the why was not folded to one line:\n%s", f)
	}
}

// 4: five names go to code files first, then tests, then text files.
func TestSiblingsNameCodeBeforeTestsBeforeText(t *testing.T) {
	t.Parallel()
	a := app(t)
	siblingRepo(t, a.Cwd, "fixo", map[string]string{
		"CHANGELOG.md": "w\n", "docs/a.md": "w\n", "a_test.go": "w\n", "b_test.go": "w\n",
		"z/code.go": "w\n", "y/more.go": "w\n", "m.go": "w\nx\n",
	}, map[string][2]string{"m.go": {"x\n", "y\n"}})
	line, err := a.siblingsLine(context.Background(), a.Cwd, "fixo", []string{"w"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(line, "not changed: m.go:1, y/more.go:1, z/code.go:1, a_test.go:1, b_test.go:1 (+2 more)") {
		t.Fatalf("got %s", line)
	}
}
