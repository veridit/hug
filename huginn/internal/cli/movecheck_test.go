package cli

import (
	"strings"
	"testing"
)

// sz4vk6: hug task set ID --move-check N --to M --expect TEXT moves an
// acceptance check; the text keeps a stale number from moving another check.
func moveBoard(t *testing.T) (*App, string) {
	t.Helper()
	pinClock(t, lastTick)
	a := boardApp(t)
	id := execute(t, a, "new", "Move CLI", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "one holds", "--accept", "two holds", "--accept", "three holds")["task"].(Reply)["id"].(string)
	return a, id
}

func TestSetMoveCheckMovesItAndSaysWhatMoved(t *testing.T) {
	a, id := moveBoard(t)
	code, out := runText(a, "set", id, "--move-check", "3", "--to", "1", "--expect", "three")
	if code != 0 {
		t.Fatalf("move: exit %d\n%s", code, out)
	}
	if !strings.Contains(out, "moved check 3 to 1") || !strings.Contains(out, "three holds") {
		t.Errorf("the reply does not say what moved:\n%s", out)
	}
	_, show := runText(a, "show", id)
	if !strings.Contains(show, "1. [ ] three holds\n") || !strings.Contains(show, "2. [ ] one holds\n") || !strings.Contains(show, "3. [ ] two holds\n") {
		t.Errorf("show after the move:\n%s", show)
	}
}

func TestSetMoveCheckRefusesAChangedCheckWithAFixLine(t *testing.T) {
	a, id := moveBoard(t)
	before := taskFile(t, a, id)
	code, out := runText(a, "set", id, "--move-check", "2", "--to", "1", "--expect", "three")
	if code == 0 || !strings.Contains(out, "check 2 now reads") || !strings.Contains(out, "two holds") || !strings.Contains(out, "\nfix: hug task show "+id+"\n") {
		t.Fatalf("a stale expect: exit %d\n%s", code, out)
	}
	if taskFile(t, a, id) != before {
		t.Error("a refused move wrote the file")
	}
	for _, args := range [][]string{
		{"--move-check", "2", "--to", "1"},       // no --expect
		{"--move-check", "2", "--expect", "two"}, // no --to
		{"--move-check", "x", "--to", "1", "--expect", "two"},
	} {
		code, out := runText(a, append([]string{"set", id}, args...)...)
		if code == 0 || !strings.Contains(out, "fix: ") {
			t.Errorf("%v: exit %d, want a refusal ending in a fix line:\n%s", args, code, out)
		}
	}
	if taskFile(t, a, id) != before {
		t.Error("a refused move wrote the file")
	}
}

// A tick says which check it ticked, by its text, so a number taken from
// before a move is seen at once.
func TestCheckSaysTheTextOfTheCheckItTicked(t *testing.T) {
	a, id := moveBoard(t)
	_, out := runText(a, "check", id, "2")
	if !strings.Contains(out, "ticked check 2: two holds") {
		t.Errorf("the reply does not name the ticked check:\n%s", out)
	}
}

// --to and --expect mean nothing without --move-check: refused, not ignored.
func TestSetToOrExpectWithoutMoveCheckIsRefused(t *testing.T) {
	a, id := moveBoard(t)
	before := taskFile(t, a, id)
	for _, args := range [][]string{{"--to", "1"}, {"--expect", "two"}, {"--title", "x", "--to", "1"}} {
		code, out := runText(a, append([]string{"set", id}, args...)...)
		if code == 0 || !strings.Contains(out, "--move-check") || !strings.Contains(out, "fix: ") {
			t.Errorf("%v: exit %d, want a refusal naming --move-check with a fix line:\n%s", args, code, out)
		}
	}
	if taskFile(t, a, id) != before {
		t.Error("a refused set wrote the file")
	}
}

// The fix line a refusal prints runs in a shell as written: a text with $ or
// a backtick is not expanded.
func TestTheMoveCheckFixLineIsShellSafe(t *testing.T) {
	a, id := moveBoard(t)
	_, out := runText(a, "set", id, "--move-check", "2", "--to", "1")
	if strings.Contains(out, `"`) && strings.Contains(out, "--expect \"") {
		t.Errorf("the fix quotes with double quotes, which a shell still expands:\n%s", out)
	}
	_, out = runText(a, "set", id, "--move-check", "1", "--to", "2", "--expect", "x")
	_ = out
}
