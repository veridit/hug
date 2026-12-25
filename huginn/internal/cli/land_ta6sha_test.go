package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// ta6sha: a land whose replay conflicts only in files hug.toml [land]
// generated lists runs [land] regenerate, commits what it changed as its own
// commit, and goes on. Any other conflict stops as before.

// boardRegen sets [land] generated and regenerate in hug.toml on the board.
func (f *landFix) boardRegen(generated, regenerate string) {
	f.t.Helper()
	body := "[land]\ngenerated = [" + strconv.Quote(generated) + "]\nregenerate = " + strconv.Quote(regenerate) + "\n"
	if err := os.WriteFile(filepath.Join(f.a.Cwd, ".hug", "tasks", "hug.toml"), []byte(body), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

// taskFiles is task with several files: pairs of name, content.
func (f *landFix) taskFiles(title string, files ...string) (id string) {
	t := f.t
	id = newTicket(t, f.a, title)
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", id, "main")
	for i := 0; i < len(files); i += 2 {
		p := filepath.Join(f.a.Cwd, files[i])
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(files[i+1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", title+" ("+id+")")
	lgit(t, f.a.Cwd, "push", "-q", "origin", id)
	tip := lgit(t, f.a.Cwd, "rev-parse", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	w := "w" + id
	execute(t, f.a, "take", id, "--model", "test-model", "--as", w, "--branch", id)
	execute(t, f.a, "check", id, "1", "--as", w)
	execute(t, f.a, "review", id, "--by", "crab", "--as", w)
	f.answer(id, "APPROVE "+tip[:10]+" (CI 1 3/3)")
	return id
}

// Checks 1 and 3: a conflict only in a generated file is regenerated, the
// result is its own commit after the land commit, main gets it, and the
// note names the file.
func TestLandRegeneratesAGeneratedFileThatConflicts(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.boardRegen("**/testdata/**", "echo regenerated > testdata/g.golden")
	id := f.taskFiles("Adds golden", "testdata/g.golden", "from branch\n")
	f.moveMainDir("testdata/g.golden", "from main\n")
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land of a golden-only conflict: exit %d\n%s", code, out)
	}
	after := f.mainSHA()
	if got := lgit(t, f.origin, "show", after+":testdata/g.golden"); got != "regenerated" {
		t.Fatalf("testdata/g.golden on main is %q, want the regenerated content", got)
	}
	log := lgit(t, f.origin, "log", "--first-parent", "--format=%s", before+".."+after)
	if !strings.Contains(log, "Land "+id+" on main ("+id+")") || !strings.Contains(log, "Regenerate") || strings.Count(log, "\n") != 1 {
		t.Fatalf("first-parent history since the old main:\n%s\nwant the land commit and one Regenerate commit of the task", log)
	}
	if n := notesOf(t, f.a, id); !strings.Contains(n, "regenerated") || !strings.Contains(n, "testdata/g.golden") {
		t.Fatalf("note of %s does not name the regenerated file:\n%s", id, n)
	}
}

// Check 2: a conflict in a file hug.toml does not list stops with today's
// message, naming every conflicting file, and nothing is pushed.
func TestLandConflictInAnUnlistedFileStillStops(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.boardRegen("**/testdata/**", "echo regenerated > testdata/g.golden")
	id := f.taskFiles("Edits both", "testdata/g.golden", "from branch\n", "base.txt", "branch\n")
	f.moveMainDir("testdata/g.golden", "from main\n")
	f.moveMain("base.txt", "main\n")
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "conflict in base.txt") || !strings.Contains(out, "fix: ") {
		t.Fatalf("a conflict in an unlisted file was not reported: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before || f.ciRefs() != "" {
		t.Fatalf("a conflicting land pushed something: main %s, ci %q", f.mainSHA(), f.ciRefs())
	}
}

// Check 2: [land] generated without regenerate (or no [land] at all): a
// golden conflict stops as before.
func TestLandGoldenConflictWithoutRegenerateStops(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	if err := os.WriteFile(filepath.Join(f.a.Cwd, ".hug", "tasks", "hug.toml"), []byte("[land]\ngenerated = [\"**/testdata/**\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	id := f.taskFiles("Adds golden", "testdata/g.golden", "from branch\n")
	f.moveMainDir("testdata/g.golden", "from main\n")
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "conflict in testdata/g.golden") {
		t.Fatalf("a golden conflict without [land] generated did not stop: exit %d\n%s", code, out)
	}
}

// Check 2: regenerate that changes a file hug.toml does not list stops the
// land and names that file.
func TestLandRegenerateTouchingAnUnlistedFileStops(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.boardRegen("**/testdata/**", "echo regenerated > testdata/g.golden; echo oops > stray.txt")
	id := f.taskFiles("Adds golden", "testdata/g.golden", "from branch\n")
	f.moveMainDir("testdata/g.golden", "from main\n")
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "stray.txt") || !strings.Contains(out, "fix: ") {
		t.Fatalf("a regenerate that wrote an unlisted file did not stop naming it: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before || f.ciRefs() != "" {
		t.Fatalf("pushed after a bad regenerate: main %s, ci %q", f.mainSHA(), f.ciRefs())
	}
}

// moveMainDir is moveMain for a file in a folder that may not exist yet.
func (f *landFix) moveMainDir(file, content string) {
	lgit(f.t, f.other, "pull", "-q", "origin", "main")
	if err := os.MkdirAll(filepath.Dir(filepath.Join(f.other, file)), 0o755); err != nil {
		f.t.Fatal(err)
	}
	f.moveMain(file, content)
}

// A listed file that regenerate does not write (a hand-written file under
// testdata) must not silently keep main's version and lose the branch's
// change: the land stops naming it, nothing pushed.
func TestLandRegenerateThatDoesNotWriteAConflictedFileStops(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.boardRegen("**/testdata/**", "echo regenerated > testdata/other.golden")
	id := f.taskFiles("Edits hand-written", "testdata/hand.tsv", "from branch\n")
	f.moveMainDir("testdata/hand.tsv", "from main\n")
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "testdata/hand.tsv") || !strings.Contains(out, "fix: ask "+id) {
		t.Fatalf("a conflicted file regenerate did not write was not named: exit %d\n%s", code, out)
	}
	if f.mainSHA() != before || f.ciRefs() != "" {
		t.Fatalf("pushed: main %s, ci %q", f.mainSHA(), f.ciRefs())
	}
}
