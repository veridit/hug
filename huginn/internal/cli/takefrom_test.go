package cli

import (
	"strings"
	"testing"
)

// cahk58: take --from OWNER --reason "why" hands a doing task over in one
// write; the header is the taker's, a note names both owners and models.
func handoverFixture(t *testing.T) (*App, string) {
	t.Helper()
	a := app(t)
	execute(t, a, "init")
	a.Env["HUG_USER"], a.Env["HUG_MODEL"] = "", ""
	id := execute(t, a, "new", "Hand me over", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "wyvern", "--model", "deepseek-v4-pro", "--branch", "wyvern-b", "--worktree", "/w/wyvern")
	return a, id
}

func TestTakeFromHandsOverInOneCommit(t *testing.T) {
	t.Parallel()
	a, id := handoverFixture(t)
	before := commitCount(t, a)
	code, out := runText(a, "take", id, "--from", "wyvern", "--reason", "wyvern was stopped", "--as", "calf", "--model", "claude-opus-5-5", "--branch", "calf-b", "--worktree", "/w/calf")
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	f := taskFile(t, a, id)
	for _, want := range []string{`assignee: ["calf"]`, `model: "claude-opus-5-5"`, `branch: "calf-b"`, `worktree: "/w/calf"`,
		"handed over from wyvern (deepseek-v4-pro) to calf (claude-opus-5-5): wyvern was stopped"} {
		if !strings.Contains(f, want) {
			t.Errorf("missing %q:\n%s", want, f)
		}
	}
	head := f[:strings.Index(f, "## ")]
	for _, gone := range []string{"deepseek-v4-pro", "wyvern-b", "/w/wyvern", `assignee: ["wyvern"]`} {
		if strings.Contains(head, gone) {
			t.Errorf("header still has %q:\n%s", gone, head)
		}
	}
	if n := commitCount(t, a) - before; n != 1 {
		t.Errorf("handover made %d commits, want 1", n)
	}
}

func TestTakeFromNeedsReasonAndTheHolder(t *testing.T) {
	t.Parallel()
	a, id := handoverFixture(t)
	code, out := runText(a, "take", id, "--from", "wyvern", "--as", "calf", "--model", "claude-opus-5-5")
	if want := "fix: hug task take " + id + " --from wyvern --reason \"why\" --as calf --model claude-opus-5-5\n"; code != 2 || !strings.HasSuffix(out, want) {
		t.Errorf("no reason: exit %d, want 2 ending %q:\n%s", code, want, out)
	}
	code, out = runText(a, "take", id, "--from", "otter", "--reason", "x", "--as", "calf", "--model", "claude-opus-5-5")
	if want := "fix: hug task take " + id + " --from wyvern --reason \"x\" --as calf --model claude-opus-5-5\n"; code != 1 || !strings.Contains(out, "held by wyvern, not otter") || !strings.HasSuffix(out, want) {
		t.Errorf("wrong holder: exit %d, want 1 ending %q:\n%s", code, want, out)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, `assignee: ["wyvern"]`) || strings.Contains(f, "handed over") {
		t.Errorf("a refused handover changed the task:\n%s", f)
	}
}

func TestTakenRefusalNamesTakeFrom(t *testing.T) {
	t.Parallel()
	a, id := handoverFixture(t)
	code, out := runText(a, "take", id, "--as", "calf", "--model", "claude-opus-5-5")
	want := "fix: hug task take " + id + " --from wyvern --reason \"why\" --model MODEL\n"
	if code != 1 || !strings.Contains(out, "taken by wyvern") || !strings.HasSuffix(out, want) {
		t.Errorf("exit %d, want 1 ending %q:\n%s", code, want, out)
	}
}

func TestSetAssigneeOnDoingWarns(t *testing.T) {
	t.Parallel()
	a, id := handoverFixture(t)
	code, stdout, stderr := runJSON(a, "set", id, "--assignee", "calf")
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, stdout, stderr)
	}
	want := "model and branch stay"
	if !strings.Contains(stderr, want) || !strings.Contains(stderr, "hug task take "+id+" --from wyvern --reason") {
		t.Errorf("stderr lacks %q and the take --from fix:\n%s", want, stderr)
	}
	// A todo task has no model or branch to keep: no warning.
	todo := execute(t, a, "new", "Plain", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	for _, who := range []string{"calf", "otter"} {
		if code, _, stderr := runJSON(a, "set", todo, "--assignee", who); code != 0 || strings.Contains(stderr, "stay") {
			t.Errorf("todo set %s: exit %d, stderr %q", who, code, stderr)
		}
	}
}

func commitCount(t *testing.T, a *App) int {
	t.Helper()
	n := 0
	for _, c := range git(t, a.Cwd, "rev-list", "--count", TaskBranch) {
		n = n*10 + int(c-'0')
	}
	return n
}

// crab's review of cahk58: a handover by a taker with no git place leaves
// none of the old holder's branch or worktree in the header; a plain take
// keeps what it has.
func TestTakeFromClearsFormerPlace(t *testing.T) {
	t.Parallel()
	a, id := handoverFixture(t)
	git(t, a.Cwd, "checkout", "--detach")
	code, out := runText(a, "take", id, "--from", "wyvern", "--reason", "stopped", "--as", "calf", "--model", "claude-opus-5-5")
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	f := taskFile(t, a, id)
	head := f[:strings.Index(f, "## ")]
	for _, gone := range []string{"wyvern-b", "/w/wyvern"} {
		if strings.Contains(head, gone) {
			t.Errorf("header still has %q:\n%s", gone, head)
		}
	}
	if want := "handed over from wyvern (deepseek-v4-pro) to calf (claude-opus-5-5): stopped; branch wyvern-b and worktree /w/wyvern were the former holder's"; !strings.Contains(f, want) {
		t.Errorf("note lacks %q:\n%s", want, f)
	}
	// A plain take by the owner from no place keeps today's behaviour.
	b, id2 := handoverFixture(t)
	git(t, b.Cwd, "checkout", "--detach")
	if code, out := runText(b, "take", id2, "--as", "wyvern", "--model", "deepseek-v4-pro"); code != 0 || !strings.Contains(taskFile(t, b, id2), "wyvern-b") {
		t.Errorf("plain take dropped the branch: exit %d\n%s", code, out)
	}
}

// sdcftn: a todo task held by another (an ended member) is taken over with the
// same --from/--reason rule as a doing one; the fix line of a refusal is a
// command that works, never one that sends the reader back.
func todoHeldFixture(t *testing.T) (*App, string) {
	t.Helper()
	a := app(t)
	execute(t, a, "init")
	a.Env["HUG_USER"], a.Env["HUG_MODEL"] = "", ""
	id := execute(t, a, "new", "Held todo", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	if code, out := runText(a, "set", id, "--assignee", "hugr"); code != 0 {
		t.Fatalf("set assignee: exit %d:\n%s", code, out)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, `assignee: ["hugr"]`) || !strings.Contains(f, "state: todo") {
		t.Fatalf("fixture is not a todo held by hugr:\n%s", f)
	}
	return a, id
}

func TestTodoHeldByAnotherIsTakenByItsFixLine(t *testing.T) {
	t.Parallel()
	a, id := todoHeldFixture(t)
	code, out := runText(a, "take", id, "--as", "calf", "--model", "claude-opus-5-5")
	fix := "fix: hug task take " + id + " --from hugr --reason \"why\" --model MODEL\n"
	if code != 1 || !strings.Contains(out, "taken by hugr") || !strings.HasSuffix(out, fix) {
		t.Fatalf("exit %d, want 1 ending %q:\n%s", code, fix, out)
	}
	// Run the fix line as printed (MODEL filled in): it must take the task.
	code, out = runText(a, "take", id, "--from", "hugr", "--reason", "why", "--as", "calf", "--model", "claude-opus-5-5")
	if code != 0 {
		t.Fatalf("the fix line was refused: exit %d:\n%s", code, out)
	}
	f := taskFile(t, a, id)
	if !strings.Contains(f, `assignee: ["calf"]`) || !strings.Contains(f, "handed over from hugr") {
		t.Errorf("the task was not handed over:\n%s", f)
	}
}

func TestTodoTakeFromNamesTheHolderWhenWrong(t *testing.T) {
	t.Parallel()
	a, id := todoHeldFixture(t)
	code, out := runText(a, "take", id, "--from", "otter", "--reason", "x", "--as", "calf", "--model", "claude-opus-5-5")
	want := "fix: hug task take " + id + " --from hugr --reason \"x\" --as calf --model claude-opus-5-5\n"
	if code != 1 || !strings.Contains(out, "held by hugr, not otter") || !strings.HasSuffix(out, want) {
		t.Fatalf("exit %d, want 1 ending %q:\n%s", code, want, out)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, `assignee: ["hugr"]`) {
		t.Errorf("a refused take changed the task:\n%s", f)
	}
}

// sdcftn review: --from on a todo task nobody holds is refused, never a panic.
func TestTodoTakeFromWithNoHolderIsRefused(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	a.Env["HUG_USER"], a.Env["HUG_MODEL"] = "", ""
	id := execute(t, a, "new", "Nobody", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	code, out := runText(a, "take", id, "--from", "hugr", "--reason", "x", "--as", "calf", "--model", "claude-opus-5-5")
	want := "fix: hug task take " + id + " --model MODEL\n"
	if code == 0 || !strings.Contains(out, "nobody holds it") || !strings.HasSuffix(out, want) {
		t.Fatalf("exit %d, want refusal with 'nobody holds it' ending %q:\n%s", code, want, out)
	}
	code, out = runText(a, "take", id, "--model", "claude-opus-5-5", "--as", "calf")
	if code != 0 {
		t.Fatalf("the fix line was refused: exit %d:\n%s", code, out)
	}
}
