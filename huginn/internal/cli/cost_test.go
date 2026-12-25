package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/piglog"
)

// fg2ngt: hug task show, done and ls --cost say what a task cost, from a
// fake PiG session log in the board's repository.

// pigSession writes a PiG session file of member in folder under agent:
// one assistant call per step, a step's command run in bash when it is
// not "", and its output after it.
func pigSession(t *testing.T, agent, folder, session, member, model string, steps ...[2]any) {
	t.Helper()
	var lines []string
	put := func(e map[string]any) {
		b, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, string(b))
	}
	put(map[string]any{"type": "session", "version": 3, "id": session, "cwd": folder})
	put(map[string]any{"type": "session_info", "name": member})
	for i, s := range steps {
		cost := s[0].(float64)
		u := map[string]any{"input": 1, "output": 10, "cacheRead": 100, "cacheWrite": 1000, "cost": map[string]any{"total": cost}}
		content := []any{map[string]any{"type": "text", "text": "x"}}
		cmd, _ := s[1].(string)
		id := fmt.Sprintf("toolu_%d", i)
		if cmd != "" {
			content = append(content, map[string]any{"type": "toolCall", "id": id, "name": "bash", "arguments": map[string]any{"command": cmd}})
		}
		put(map[string]any{"type": "message", "message": map[string]any{"role": "assistant", "model": model, "usage": u, "content": content}})
		if cmd != "" {
			out := "next: hug task show"
			if strings.Contains(cmd, "REFUSED") {
				out = "not taking: one ticket in doing at a time\nfix: hug task done X"
			}
			put(map[string]any{"type": "message", "message": map[string]any{"role": "toolResult", "toolCallId": id, "content": []any{map[string]any{"type": "text", "text": out}}}})
		}
	}
	d := piglog.SessionDir(agent, folder)
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, session+".jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func step(cost float64, cmd string) [2]any { return [2]any{cost, cmd} }

// costBoard: tasks one and two; wren (Opus) works on one, then two;
// finch (Fable) reviews one from a worktree of the repository.
func costBoard(t *testing.T) (a *App, one, two string) {
	t.Helper()
	a = app(t)
	execute(t, a, "init")
	one = execute(t, a, "new", "First", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	two = execute(t, a, "new", "Second", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	root := strings.TrimSpace(git(t, a.Cwd, "rev-parse", "--show-toplevel"))
	wt := filepath.Join(t.TempDir(), "wt")
	git(t, a.Cwd, "worktree", "add", "-q", "--detach", wt)
	wt = strings.TrimSpace(git(t, wt, "rev-parse", "--show-toplevel"))
	agent := t.TempDir()
	a.PigAgentDirs = []string{agent}
	pigSession(t, agent, root, "s-wren", "wren", "claude-opus-5-5",
		step(0.5, ""), // before any touch: unattributed
		step(1, "hug task take "+one+" --model claude-opus-5-5"), // still unattributed: the touch is in its result
		step(2, ""),
		step(4, "hug task take "+two+" --model m # REFUSED"), // refused: moves nothing
		step(8, `hug task note `+one+` "half way"`),
		step(16, "hug task check "+two+` 1 "TestX passes"`),
		step(32, ""),
	)
	pigSession(t, agent, wt, "s-finch", "finch", "claude-fable-5-2",
		step(0.25, "hug task review "+one+" --by finch"),
		step(64, ""),
	)
	// Another repository's sessions never count.
	pigSession(t, agent, t.TempDir(), "s-other", "crab", "claude-opus-5-5",
		step(1, "hug task note "+one+` "elsewhere"`), step(128, ""))
	return a, one, two
}

func TestShowSaysWhatTheTaskCostPerMemberAndModel(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	code, out := runText(a, "show", one)
	if code != 0 {
		t.Fatalf("show: %d\n%s", code, out)
	}
	// one: wren 2+4+8+16 = $30 in 4 calls (the check of two is still
	// one's call); finch $64 in 1 (its review's own call is before).
	for _, want := range []string{
		"cost: $94.00, 5.6k tokens, 5 calls (PiG logs)\n",
		"  finch  claude-fable-5-2      1 calls     1.1k tokens    $64.00\n",
		"  wren   claude-opus-5-5       4 calls     4.4k tokens    $30.00\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("show %s lacks %q:\n%s", one, want, out)
		}
	}
	if strings.Index(out, "finch") > strings.Index(out, "  wren") {
		t.Errorf("the dearest member comes first:\n%s", out)
	}
	r := execute(t, a, "show", two)
	rows, _ := r["task"].(Reply)["cost"].([]Reply)
	if len(rows) != 1 || rows[0]["member"] != "wren" || rows[0]["calls"] != 1 || rows[0]["cost"] != 32.0 || rows[0]["input"] != int64(1) || rows[0]["cache_write"] != int64(1000) {
		t.Errorf("show %s cost = %v, want wren 1 call $32 (the one after the check)", two, rows)
	}
}

func TestDoneAndLsSayTheCost(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	execute(t, a, "take", one, "--as", "wren", "--model", "m")
	execute(t, a, "check", one, "1", "TestX passes here")
	code, out := runText(a, "done", one)
	if code != 0 || !strings.Contains(out, "cost: $94.00, 5.6k tokens, 5 calls (PiG logs; hug task show "+one+" has it per member and model)\n") {
		t.Errorf("done %s: %d, want its total:\n%s", one, code, out)
	}
	code, out = runText(a, "ls", "--cost")
	if code != 0 {
		t.Fatalf("ls --cost: %d\n%s", code, out)
	}
	for _, want := range []string{
		"   $94.00  ",
		"   $32.00  ",
		"cost of these tasks: $126.00, 6.7k tokens, 6 calls (PiG logs)\n",
		"unattributed (before first touch or task not on this board): $1.75, 3.3k tokens, 3 calls\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("ls --cost lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, one) || !strings.Contains(out, two) {
		t.Errorf("ls --cost lists %s and %s:\n%s", one, two, out)
	}
	// Without --cost, ls is as before.
	if _, out := runText(a, "ls"); strings.Contains(out, "$") || strings.Contains(out, "unattributed") {
		t.Errorf("plain ls shows cost:\n%s", out)
	}
}

func TestCostUnknownTaskNotLostOrConfusedWithFilteredTask(t *testing.T) {
	t.Parallel()
	a, _, _ := costBoard(t)
	root := strings.TrimSpace(git(t, a.Cwd, "rev-parse", "--show-toplevel"))
	pigSession(t, a.PigAgentDirs[0], root, "extra", "wren", "m", step(1, "hug task note abc123 x"), step(48, ""))
	code, out := runText(a, "ls", "--state", "done", "--cost")
	if code != 0 || !strings.Contains(out, "$50.75") || !strings.Contains(out, "cost of these tasks: $0.00") {
		t.Fatalf("%d %s", code, out)
	}
}

// a4zj2d check 3: ls --cost says what each member cost in this project's
// sessions, every call (tasks listed or not, and the unattributed), in the
// text and in --json. Another repository's sessions never count.
func TestLsCostSaysWhatEachMemberCost(t *testing.T) {
	t.Parallel()
	a, _, _ := costBoard(t)
	code, out := runText(a, "ls", "--cost")
	if code != 0 {
		t.Fatalf("ls --cost: %d\n%s", code, out)
	}
	for _, want := range []string{
		"by member (every call in this project's sessions):\n",
		"  finch      2 calls     2.2k tokens    $64.25\n",
		"  wren       7 calls     7.8k tokens    $63.50\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("ls --cost lacks %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "finch") > strings.Index(out, "  wren") || strings.Contains(out, "crab") {
		t.Errorf("the dearest member comes first and another repository's crab is not counted:\n%s", out)
	}
	// A filter hides tasks, not what members spent.
	_, out = runText(a, "ls", "--state", "done", "--cost")
	if !strings.Contains(out, "$63.50\n") || !strings.Contains(out, "$64.25\n") {
		t.Errorf("ls --state done --cost lost the member totals:\n%s", out)
	}
	rows, _ := execute(t, a, "ls", "--cost")["members"].([]Reply)
	if len(rows) != 2 || rows[0]["member"] != "finch" || rows[0]["calls"] != 2 || rows[0]["cost"] != 64.25 || rows[1]["member"] != "wren" || rows[1]["calls"] != 7 || rows[1]["tokens"] != int64(7777) {
		t.Errorf("--json members = %v", rows)
	}
	// Without --cost nothing is added.
	if _, out := runText(a, "ls"); strings.Contains(out, "by member") {
		t.Errorf("plain ls shows members:\n%s", out)
	}
}
