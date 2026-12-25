package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// 8vw5fy step 1: hug task defects and --check, read only.

// defectsBoardFiles writes the config and the list files into an existing app's checkout and commits them.
func defectsBoardFiles(t *testing.T, a *App, lists string, files map[string]string) {
	t.Helper()
	os.WriteFile(filepath.Join(a.Cwd, ".hug", "tasks", "hug.toml"), []byte("[defects]\nlists = "+lists+"\n"), 0o644)
	for p, body := range files {
		full := filepath.Join(a.Cwd, p)
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte(body), 0o644)
	}
	git(t, a.Cwd, "add", "-A", "--", ".", ":!.hug")
	git(t, a.Cwd, "commit", "-q", "-m", "lists")
}

func gitAt(t *testing.T, dir string, when time.Time, args ...string) string {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	c.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+when.Format(time.RFC3339), "GIT_AUTHOR_DATE="+when.Format(time.RFC3339))
	b, e := c.CombinedOutput()
	if e != nil {
		t.Fatalf("git %v: %s %v", args, b, e)
	}
	return strings.TrimSpace(string(b))
}

func TestDefectsIsOffWithoutAConfigAndSaysHowToTurnItOn(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	code, out := runText(a, "defects")
	if code != 0 || !strings.Contains(out, "no [defects] in hug.toml") || !strings.Contains(out, "lists = ") {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	if code, _ := runText(a, "defects", "--check"); code != 0 {
		t.Errorf("--check with no [defects] exits %d, want 0", code)
	}
}

func TestDefectsGroupsRowsByTaskAndNamesWhoOwnsEachOne(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	owned := newTicket(t, a, "Owned defect")
	execute(t, a, "take", owned, "--model", "claude-sonnet-5-5", "--as", "wren")
	free := newTicket(t, a, "Nobody has it")
	gone := newTicket(t, a, "Dropped one")
	execute(t, a, "drop", gone, "not a defect")
	rows := "# known red\n\nr1\t" + owned + "\nr2\t" + owned + "\nr3\t" + free + "\nr4\t" + gone + "\nr5\tzz9q8x missing\nr6\tnames nothing\n"
	defectsBoardFiles(t, a, `["known-red.tsv"]`, map[string]string{"known-red.tsv": rows})
	code, out := runText(a, "defects")
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	for _, want := range []string{
		owned + "  2 rows  doing  wren",
		free + "  1 row  todo  no assignee",
		"fix: hug task set " + free + " --assignee NAME",
		gone + "  1 row  dropped",
		"zz9q8x  1 row  missing",
		"known-red.tsv:8  names no task",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, owned+"  2 rows  doing  wren  unowned") {
		t.Errorf("an assigned doing task is called unowned:\n%s", out)
	}
	if code, _ := runText(a, "defects", "--check"); code != 1 {
		t.Errorf("--check with unowned rows exits %d, want 1", code)
	}
}

func TestDefectsCheckPassesWhenEveryRowHasAnOwner(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	defectsBoardFiles(t, a, `["*.tsv"]`, map[string]string{"x.tsv": "row\t" + id + "\n"})
	if code, out := runText(a, "defects", "--check"); code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	_, stdout, _ := runJSON(a, "defects", "--json")
	if !strings.Contains(stdout, `"rows":1`) || !strings.Contains(stdout, `"unowned":0`) {
		t.Errorf("json:\n%s", stdout)
	}
}

func TestDefectsFindsListsByDoubleStarAndSkipsTheBoardAndGit(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	defectsBoardFiles(t, a, `["t/**/*known-red*.tsv"]`, map[string]string{
		"t/a/b/x-known-red.tsv": "row\t" + id + "\n",
		"t/other.tsv":           "row\t" + id + "\nrow\t" + id + "\n",
	})
	_, out := runText(a, "defects")
	if !strings.Contains(out, id+"  1 row") {
		t.Errorf("want 1 row (only the matching file):\n%s", out)
	}
}

// A list in a folder with a long name (6v5d64): git
// compares an exclude pathspec only after the folders all patterns share, so
// ":(exclude).hug" beside "compiler/test/known-red/*.tsv" excluded every file.
// The report, next and done read the lists alike.
func TestDefectsFindsAListInAFolderLongerThanTheExcludes(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	first := newTicket(t, a, "First on the board")
	id := newTicket(t, a, "Listed")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	defectsBoardFiles(t, a, `["compiler/test/known-red/*.tsv"]`, map[string]string{"compiler/test/known-red/unit.tsv": "row\t" + id + "\n"})
	if code, out := runText(a, "defects", "--check"); code != 0 || !strings.Contains(out, id+"  1 row") {
		t.Errorf("exit %d, want the row found:\n%s", code, out)
	}
	execute(t, a, "check", id, "1")
	if code, out := runText(a, "done", id); code == 0 || !strings.Contains(out, "compiler/test/known-red/unit.tsv:1") {
		t.Errorf("done over a listed row: exit %d\n%s", code, out)
	}
	execute(t, a, "set", id, "--state", "todo")
	if _, out := runText(a, "next"); !strings.Contains(out, id) || strings.Contains(out, first) {
		t.Errorf("next, want the listed %s before %s:\n%s", id, first, out)
	}
}

// With no list found, nothing says that there are no defects.
func TestDefectsWithNoListFoundDoesNotSayNothingIsListed(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	defectsBoardFiles(t, a, `["moved/*.tsv"]`, map[string]string{"other.txt": "x\n"})
	if _, out := runText(a, "defects"); strings.Contains(out, "nothing is listed") || !strings.Contains(out, `"moved/*.tsv" matches no file`) {
		t.Errorf("a missing list reads as no defects:\n%s", out)
	}
}

// Moving is a row that left a list or a commit naming the task, on any
// branch; a note is not moving.
func TestDefectsIdleDaysCountARemovedRowOrACommitOnAnyBranchNotANote(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	now := task.Now()
	day := func(n int) time.Time { return now.AddDate(0, 0, -n) }
	list := filepath.Join(a.Cwd, "k.tsv")
	os.WriteFile(list, []byte("a\t"+id+"\nb\t"+id+"\nc\t"+id+"\n"), 0o644)
	os.WriteFile(filepath.Join(a.Cwd, ".hug", "tasks", "hug.toml"), []byte("[defects]\nlists = [\"k.tsv\"]\n"), 0o644)
	git(t, a.Cwd, "add", "k.tsv")
	gitAt(t, a.Cwd, day(20), "commit", "-q", "-m", "add rows")
	idle := func() string { _, out := runText(a, "defects"); return out }
	if out := idle(); !strings.Contains(out, "idle 20d") {
		t.Fatalf("a list untouched for 20 days:\n%s", out)
	}
	execute(t, a, "note", id, "still red, looked at it")
	if out := idle(); !strings.Contains(out, "idle 20d") {
		t.Errorf("a note moved the defect:\n%s", out)
	}
	os.WriteFile(list, []byte("a\t"+id+"\nb\t"+id+"\n"), 0o644)
	git(t, a.Cwd, "add", "k.tsv")
	gitAt(t, a.Cwd, day(9), "commit", "-q", "-m", "fix one")
	if out := idle(); !strings.Contains(out, "idle 9d") {
		t.Errorf("a row left the list 9 days ago:\n%s", out)
	}
	git(t, a.Cwd, "checkout", "-q", "-b", "lane")
	gitAt(t, a.Cwd, day(3), "commit", "-q", "--allow-empty", "-m", "work on it\n\nRefs: "+id)
	git(t, a.Cwd, "checkout", "-q", "-")
	if out := idle(); !strings.Contains(out, "idle 3d") {
		t.Errorf("a commit naming the task on an unmerged branch, 3 days ago:\n%s", out)
	}
}

func TestDefectsDoesNotReadTheBoardsOwnFolder(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	defectsBoardFiles(t, a, `["**/*.tsv"]`, map[string]string{"x.tsv": "row\t" + id + "\n"})
	os.WriteFile(filepath.Join(a.Cwd, ".hug", "tasks", "board.tsv"), []byte("row\t"+id+"\nrow\t"+id+"\n"), 0o644)
	if _, out := runText(a, "defects"); !strings.Contains(out, id+"  1 row") {
		t.Errorf("the board's own folder was read:\n%s", out)
	}
}

// Files in .hug that git itself would list, one untracked and one tracked:
// neither the report nor done reads them (6v5d64, from the review).
func TestDefectsLeavesOutHugsFolderAlsoWhenGitListsIt(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id, other := newTicket(t, a, "Held"), newTicket(t, a, "Only in .hug")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "take", other, "--model", "claude-sonnet-5-5", "--as", "finch")
	execute(t, a, "check", other, "1")
	defectsBoardFiles(t, a, `["**/*.tsv"]`, map[string]string{"x.tsv": "row\t" + id + "\n"})
	os.WriteFile(filepath.Join(a.Cwd, ".git", "info", "exclude"), nil, 0o644) // nothing is ignored
	os.MkdirAll(filepath.Join(a.Cwd, ".hug", "cache"), 0o755)
	os.WriteFile(filepath.Join(a.Cwd, ".hug", "cache", "tracked.tsv"), []byte("row\t"+other+"\n"), 0o644)
	git(t, a.Cwd, "add", "-f", ".hug/cache/tracked.tsv")
	os.WriteFile(filepath.Join(a.Cwd, ".hug", "cache", "untracked.tsv"), []byte("row\t"+other+"\n"), 0o644)
	if _, out := runText(a, "defects"); strings.Contains(out, other) || !strings.Contains(out, id+"  1 row") {
		t.Errorf("the report read hug's own folder:\n%s", out)
	}
	if code, out := runText(a, "done", other); code != 0 {
		t.Errorf("done read hug's own folder: exit %d\n%s", code, out)
	}
}

func TestDefectsDoesNotReadIgnoredFolders(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	defectsBoardFiles(t, a, `["**/*known-red*.tsv"]`, map[string]string{
		".gitignore":                "lane/\n",
		"k-known-red.tsv":           "row\t" + id + "\n",
		"lane/x/k-known-red.tsv":    "row\t" + id + "\n",
		"lane/y/z/k-known-red.tsv":  "row\t" + id + "\n",
		"sub/more-known-red.tsv":    "row\t" + id + "\n",
		"untracked/n-known-red.tsv": "",
	})
	// an untracked, not ignored list counts: the row is on disk
	os.WriteFile(filepath.Join(a.Cwd, "untracked", "n-known-red.tsv"), []byte("row\t"+id+"\n"), 0o644)
	if _, out := runText(a, "defects"); !strings.Contains(out, id+"  3 rows") {
		t.Errorf("want 3 rows (k, sub, untracked; not lane/):\n%s", out)
	}
}

// The number of git processes does not grow with the tasks on the board:
// only the listed tasks are asked about, in one git log.
func TestDefectsGitProcessesDoNotGrowWithTheBoard(t *testing.T) {
	count := func(extraTasks int) int {
		a := boardApp(t)
		id := newTicket(t, a, "Held")
		execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
		var others []string
		for i := 0; i < extraTasks; i++ {
			others = append(others, newTicket(t, a, "Other "+strconv.Itoa(i)))
		}
		defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + id + "\n"})
		n := 0
		defectGitTrace = func(args []string) {
			n++
			for _, o := range others { // only the listed tasks are asked about
				if strings.Contains(strings.Join(args, " "), o) {
					t.Errorf("git was asked about %s, which no row names: %v", o, args)
				}
			}
		}
		defer func() { defectGitTrace = nil }()
		if _, out := runText(a, "defects"); !strings.Contains(out, id+"  1 row") {
			t.Fatalf("defects:\n%s", out)
		}
		return n
	}
	few, many := count(1), count(25)
	if many != few {
		t.Errorf("git processes: %d with 2 tasks on the board, %d with 26: it grows with the board", few, many)
	}
}

func TestDefectsCommitsByAliasCountAndAnIdInsideAWordDoesNot(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	f := taskFile(t, a, id)
	m, _ := globID(filepath.Join(a.Cwd, TaskDir), id)
	os.WriteFile(m[0], []byte(strings.Replace(f, "\nstate:", "\naliases: [TASK-1939]\nstate:", 1)), 0o644)
	now := task.Now()
	day := func(n int) time.Time { return now.AddDate(0, 0, -n) }
	os.WriteFile(filepath.Join(a.Cwd, "k.tsv"), []byte("row\tTASK-1939\n"), 0o644)
	os.WriteFile(filepath.Join(a.Cwd, ".hug", "tasks", "hug.toml"), []byte("[defects]\nlists = [\"k.tsv\"]\n"), 0o644)
	git(t, a.Cwd, "add", "k.tsv")
	gitAt(t, a.Cwd, day(30), "commit", "-q", "-m", "list it")
	gitAt(t, a.Cwd, day(12), "commit", "-q", "--allow-empty", "-m", "TASK-1939: first half")
	// an id inside a longer word, an alias prefix, and a hash-like word: not the task
	gitAt(t, a.Cwd, day(2), "commit", "-q", "--allow-empty", "-m", "ab"+id+"cd and TASK-19390 and x"+id)
	if _, out := runText(a, "defects"); !strings.Contains(out, "idle 12d") {
		t.Errorf("the alias commit 12 days ago counts, the look-alikes do not:\n%s", out)
	}
}

func TestDefectsNextNamesTheFirstFix(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	free := newTicket(t, a, "Nobody has it")
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + free + "\n"})
	r := execute(t, a, "defects")
	if next, _ := r["next"].(string); next != "hug task set "+free+" --assignee NAME" {
		t.Errorf("next = %q, want the first fix", next)
	}
}

// A failure must not read as "no defects".
func TestDefectsGitFailingIsAnErrorNotAnEmptyList(t *testing.T) {
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + id + "\n"})
	defectGitFail = func(args []string) error {
		if len(args) > 0 && args[0] == "ls-files" {
			return errors.New("fatal: simulated")
		}
		return nil
	}
	defer func() { defectGitFail = nil }()
	for _, args := range [][]string{{"defects"}, {"defects", "--check"}} {
		code, out := runText(a, args...)
		if code == 0 || strings.Contains(out, "nothing is listed") || !strings.Contains(out, "fix:") || !strings.Contains(out, "simulated") {
			t.Errorf("%v: exit %d, want an error with git's words and a fix:\n%s", args, code, out)
		}
	}
}

func TestDefectsHistoryFailingShowsIdleAsUnknown(t *testing.T) {
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + id + "\n"})
	defectGitFail = func(args []string) error {
		if len(args) > 0 && args[0] == "log" {
			return errors.New("fatal: simulated")
		}
		return nil
	}
	defer func() { defectGitFail = nil }()
	if code, out := runText(a, "defects"); code != 0 || !strings.Contains(out, id+"  1 row") || !strings.Contains(out, "idle unknown") {
		t.Errorf("exit %d, want the row with 'idle unknown':\n%s", code, out)
	}
}

func TestDefectsAPatternWithNoFileIsNamedAndFailsCheck(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	defectsBoardFiles(t, a, `["k.tsv", "moved/*.tsv"]`, map[string]string{"k.tsv": "row\t" + id + "\n"})
	code, out := runText(a, "defects")
	if code != 0 || !strings.Contains(out, `"moved/*.tsv"`) || !strings.Contains(out, "fix: correct or remove it in hug.toml [defects]") {
		t.Errorf("exit %d, want the pattern named with the fix:\n%s", code, out)
	}
	if code, _ := runText(a, "defects", "--check"); code != 1 {
		t.Errorf("--check exit %d, want 1", code)
	}
}

func TestDefectsATrackedListDeletedInTheTreeIsSkippedAsGone(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	defectsBoardFiles(t, a, `["k.tsv", "gone.tsv"]`, map[string]string{"k.tsv": "row\t" + id + "\n", "gone.tsv": "row\t" + id + "\n"})
	os.Remove(filepath.Join(a.Cwd, "gone.tsv"))
	code, out := runText(a, "defects")
	if code != 0 || !strings.Contains(out, id+"  1 row") || !strings.Contains(out, `"gone.tsv"`) {
		t.Errorf("exit %d, want 1 row from k.tsv and gone.tsv named as a pattern with no file:\n%s", code, out)
	}
}
