package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// 0r39a5 (Jørgen 2026-12-02 19:32Z): groups are gone. hug upgrade makes
// each group a tag, lint flags a group still there, and the group flags
// answer with the tag flag.

// withGroup writes group: "g" into id's file (layout 3), as an older hug
// left it: any group: line there goes, the new one after labels:.
func withGroup(t *testing.T, a *App, id, g string) {
	t.Helper()
	m, _ := globID(filepath.Join(a.Cwd, TaskDir), id)
	if len(m) != 1 {
		t.Fatalf("task file for %s: %v", id, m)
	}
	raw, err := os.ReadFile(m[0])
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.SplitAfter(string(raw), "\n") {
		if strings.HasPrefix(l, "group: ") {
			continue
		}
		out = append(out, l)
		if strings.HasPrefix(l, "labels: ") {
			out = append(out, "group: \""+g+"\"\n")
		}
	}
	if err := os.WriteFile(m[0], []byte(strings.Join(out, "")), 0o644); err != nil {
		t.Fatal(err)
	}
}

// groupedBoard: four tasks, three in groups as an older hug wrote them
// (Lex in later and already tagged later, Parse in later, Emit in ops),
// Plain in none; Emit has a files folder. Committed.
func groupedBoard(t *testing.T, a *App) map[string]string {
	t.Helper()
	execute(t, a, "init")
	ids := map[string]string{}
	for _, title := range []string{"Lex", "Parse", "Emit", "Plain"} {
		args := []string{"new", title, "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"}
		if title == "Lex" {
			args = append(args, "--label", "later")
		}
		ids[title] = execute(t, a, args...)["task"].(Reply)["id"].(string)
	}
	execute(t, a, "attach", ids["Emit"], "--name", "notes.txt", "--content", "kept\n")
	withGroup(t, a, ids["Lex"], "later")
	withGroup(t, a, ids["Parse"], "later")
	withGroup(t, a, ids["Emit"], "ops")
	board := filepath.Join(a.Cwd, TaskDir)
	git(t, board, "add", "-A")
	git(t, board, "commit", "-qm", "a board with groups")
	return ids
}

func labelsOf(t *testing.T, a *App, id string) string {
	t.Helper()
	for _, l := range strings.Split(taskFile(t, a, id), "\n") {
		if strings.HasPrefix(l, "labels: ") {
			return strings.TrimPrefix(l, "labels: ")
		}
	}
	t.Fatalf("%s has no labels: line", id)
	return ""
}

// Check 1: the preview names one line per grouped task and writes
// nothing; --apply turns each group into a tag, removes group:, keeps the
// files, in one commit; a second run has nothing to do.
func TestUpgradeTurnsGroupsIntoTags(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.Env["HOME"] = t.TempDir()
	ids := groupedBoard(t, a)
	board := filepath.Join(a.Cwd, TaskDir)
	head := git(t, board, "rev-parse", "HEAD")
	before := map[string]string{}
	for _, id := range ids {
		before[id] = taskFile(t, a, id)
	}

	code, out := runText(a, "upgrade")
	if code != UpgradePending || !strings.Contains(out, "tasks: would: 3 tasks: groups become tags (later 2, ops 1)") {
		t.Fatalf("preview: exit %d\n%s", code, out)
	}
	for _, title := range []string{"Lex", "Parse"} {
		if !strings.Contains(out, ids[title]+": group later -> tag later\n") {
			t.Fatalf("preview has no line for %s:\n%s", title, out)
		}
	}
	if !strings.Contains(out, ids["Emit"]+": group ops -> tag ops\n") || strings.Contains(out, ids["Plain"]+": group") {
		t.Fatalf("preview lines:\n%s", out)
	}
	if git(t, board, "rev-parse", "HEAD") != head || git(t, board, "status", "--porcelain") != "" {
		t.Fatal("the preview changed the board")
	}
	for id, was := range before {
		if taskFile(t, a, id) != was {
			t.Fatalf("the preview wrote %s", id)
		}
	}

	code, out = runText(a, "upgrade", "--apply")
	if code != 0 || !strings.Contains(out, "tasks: 3 tasks: groups become tags (later 2, ops 1)") || strings.Contains(out, "would:") {
		t.Fatalf("--apply: exit %d\n%s", code, out)
	}
	if log := git(t, board, "log", "--format=%s", head+"..HEAD"); !strings.HasPrefix(log, "hug upgrade by tester: groups become tags in 3 tasks") || strings.Contains(log, "\n") {
		t.Fatalf("commits after the preview: %q", log)
	}
	if st := git(t, board, "status", "--porcelain"); st != "" {
		t.Fatalf("not committed: %s", st)
	}
	for _, id := range ids {
		if f := taskFile(t, a, id); strings.Contains(f, "\ngroup:") {
			t.Fatalf("%s still has group:\n%s", id, f)
		}
	}
	for title, want := range map[string]string{"Lex": `["later"]`, "Parse": `["later"]`, "Emit": `["ops"]`, "Plain": `[]`} {
		if got := labelsOf(t, a, ids[title]); got != want {
			t.Fatalf("%s labels %s, want %s", title, got, want)
		}
	}
	// Nothing else in the file changed: the old text, less group:, plus the tag.
	for _, title := range []string{"Parse", "Plain"} {
		id := ids[title]
		var kept []string
		for _, l := range strings.SplitAfter(before[id], "\n") {
			if !strings.HasPrefix(l, "group: ") {
				kept = append(kept, l)
			}
		}
		want := strings.Join(kept, "")
		if title == "Parse" {
			want = strings.Replace(want, "\nlabels: []\n", "\nlabels: [\"later\"]\n", 1)
		}
		if got := taskFile(t, a, id); got != want {
			t.Fatalf("%s:\n%s\nwant\n%s", title, got, want)
		}
	}
	if b, err := os.ReadFile(filepath.Join(board, filepath.FromSlash(task.FolderFor(ids["Emit"])), "notes.txt")); err != nil || string(b) != "kept\n" {
		t.Fatalf("files folder: %q %v", b, err)
	}
	if _, out := runText(a, "ls", "--label", "later"); !strings.Contains(out, ids["Lex"]) || !strings.Contains(out, ids["Parse"]) || strings.Contains(out, ids["Emit"]) {
		t.Fatalf("ls --label later:\n%s", out)
	}

	code, out = runText(a, "upgrade")
	if code != 0 || !strings.Contains(out, "tasks: nothing to do") {
		t.Fatalf("second upgrade: exit %d\n%s", code, out)
	}
	if git(t, board, "status", "--porcelain") != "" {
		t.Fatal("the second run wrote")
	}
}

// Check 1 on a layout-2 board: the task in later/ moves to C/ID.md with
// its files folder, tagged later, no group: line, later/ gone.
func TestUpgradeLayout2GroupFolderBecomesTag(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.Env["HOME"] = t.TempDir()
	ids := oldLayoutBoard(t, a)
	board := filepath.Join(a.Cwd, TaskDir)
	code, out := runText(a, "upgrade", "--apply")
	if code != 0 || !strings.Contains(out, ids[3]+": group later -> tag later\n") {
		t.Fatalf("--apply: exit %d\n%s", code, out)
	}
	f := taskFile(t, a, ids[3])
	if strings.Contains(f, "\ngroup:") || labelsOf(t, a, ids[3]) != `["later"]` {
		t.Fatalf("%s:\n%s", ids[3], f)
	}
	if _, err := os.Stat(filepath.Join(board, filepath.FromSlash(task.PathFor(ids[3])))); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(board, filepath.FromSlash(task.FolderFor(ids[3])), "notes.txt")); err != nil || string(b) != "kept\n" {
		t.Fatalf("files folder: %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(board, "later")); !os.IsNotExist(err) {
		t.Fatalf("later/ is still there: %v", err)
	}
	if code, out = runText(a, "upgrade"); code != 0 || !strings.Contains(out, "tasks: nothing to do") {
		t.Fatalf("second upgrade: exit %d\n%s", code, out)
	}
}

// Check 2: a task with group: is [old-layout], fix hug upgrade; on a
// layout-2 board, a task in a group folder is too; a task with no group
// has no such finding.
func TestLintFlagsGroupAsOldLayout(t *testing.T) {
	t.Parallel()
	a := app(t)
	ids := groupedBoard(t, a)
	_, out := runText(a, "lint", ids["Parse"])
	// lint's text ends a finding with "next: FIX" (its own format).
	if !strings.Contains(out, "[old-layout] old layout: group: is now a tag (later)") || !strings.Contains(out, "next: hug upgrade") {
		t.Fatalf("lint Parse:\n%s", out)
	}
	if _, out = runText(a, "lint", ids["Plain"]); strings.Contains(out, "group") {
		t.Fatalf("lint Plain:\n%s", out)
	}

	b := app(t)
	old := oldLayoutBoard(t, b)
	if _, out = runText(b, "lint", old[3]); !strings.Contains(out, "[old-layout] old layout: group folder later/ is now a tag") || !strings.Contains(out, "hug upgrade") {
		t.Fatalf("lint in later/:\n%s", out)
	}
	if _, out = runText(b, "lint", old[0]); strings.Contains(out, "group") {
		t.Fatalf("lint at the root:\n%s", out)
	}
}

// Check 3: the group flag on ls, next, search, board, new and set, and
// hug task mv, are refused (exit 2) with a fix: naming the tag flag.
func TestGroupFlagRefusedWithTagFix(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Lex", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	for _, c := range []struct {
		args []string
		fix  string
	}{
		{[]string{"ls", "--group", "later"}, "hug task ls --label later"},
		{[]string{"next", "--group", "later"}, "hug task next --label later"},
		{[]string{"search", "Lex", "--group", "later"}, "hug task search Lex --label later"},
		{[]string{"board", "--group=later"}, "hug task board --label later"},
		{[]string{"new", "T", "--goal", "g", "--group", "later"}, "--label later"},
		{[]string{"set", id, "--group", "later"}, "hug task set " + id + " --tag later"},
		{[]string{"mv", id, "later"}, "hug task set " + id + " --tag later"},
	} {
		_, e := a.Execute(context.Background(), c.args)
		if e == nil {
			t.Fatalf("%v accepted", c.args)
		}
		code, problem, fix := ErrorDetails(e)
		if code != 2 || !strings.Contains(problem, "groups are tags now") || !strings.Contains(fix, c.fix) {
			t.Fatalf("%v: exit %d %q fix %q, want fix with %q", c.args, code, problem, fix, c.fix)
		}
	}
	if _, out := runText(a, "ls", "--group", "later"); !strings.Contains(out, "fix: hug task ls --label later") {
		t.Fatalf("text:\n%s", out)
	}
	if _, out := runText(a, "help", "ls"); strings.Contains(out, "--group") {
		t.Fatalf("help still offers --group:\n%s", out)
	}
}
