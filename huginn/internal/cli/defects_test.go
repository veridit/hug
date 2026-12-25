package cli

import (
	"os"
	"os/exec"
	"path/filepath"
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

// Moving is a row that left a list or a commit naming the task, on any
// branch; a note is not moving.
func TestDefectsIdleDaysCountARemovedRowOrACommitOnAnyBranchNotANote(t *testing.T) {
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
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	defectsBoardFiles(t, a, `["**/*.tsv"]`, map[string]string{"x.tsv": "row\t" + id + "\n"})
	os.WriteFile(filepath.Join(a.Cwd, ".hug", "tasks", "board.tsv"), []byte("row\t"+id+"\nrow\t"+id+"\n"), 0o644)
	if _, out := runText(a, "defects"); !strings.Contains(out, id+"  1 row") {
		t.Errorf("the board's own folder was read:\n%s", out)
	}
}
