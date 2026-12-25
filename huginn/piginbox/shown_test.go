package piginbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 0stvf7: a pig started by hand shows hug's widget too, under the name hug
// gave the run; a name or a board it lacks shows nothing. Showing is not
// being a team member.

func runNamed(t *testing.T, agentDir string, pid int, name string) {
	t.Helper()
	if _, err := RegisterRun(agentDir, Presence{PID: pid, Name: name}); err != nil {
		t.Fatal(err)
	}
}

func boardIn(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".hug", "tasks"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestShownNameOfAPlainSession(t *testing.T) {
	agent, board := t.TempDir(), boardIn(t)
	runNamed(t, agent, 4242, "kite")
	runNamed(t, agent, 4243, "")
	for _, c := range []struct {
		why    string
		env    map[string]string
		pid    int
		board  string
		name   string
		member bool
	}{
		{"named by hug, in a board", nil, 4242, board, "kite", false},
		{"no name given yet", nil, 4243, board, "", false},
		{"not registered", nil, 9999, board, "", false},
		{"named, but no board", nil, 4242, "", "", false},
		{"a team member keeps its own name", map[string]string{"HUG_USER": "wren"}, 4242, board, "wren", true},
		{"a member outside a board is still a member", map[string]string{"HUG_USER": "wren"}, 4242, "", "wren", true},
	} {
		name, member := Shown(env(c.env), agent, c.pid, c.board)
		if name != c.name || member != c.member {
			t.Errorf("%s: Shown = %q, %v; want %q, %v", c.why, name, member, c.name, c.member)
		}
	}
	// Showing is not membership: the rules that follow HUG_USER stay off.
	if _, ok := TeamMember(env(nil)); ok {
		t.Error("a session without HUG_USER became a team member")
	}
}

func TestBoardRootIsFoundFromAFolderBelow(t *testing.T) {
	root := boardIn(t)
	deep := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := BoardRoot(deep); got != root {
		t.Errorf("BoardRoot(%s) = %q, want %q", deep, got, root)
	}
	if got := BoardRoot(t.TempDir()); got != "" {
		t.Errorf("a folder with no board has root %q", got)
	}
}

func TestPlainSessionWidgetIsOneLineWithoutATask(t *testing.T) {
	in := SelfInfo{Name: "kite", Project: "hug"}
	lines := SelfLines(in, 80)
	if len(lines) != 1 || !strings.Contains(lines[0], "kite") || !strings.Contains(lines[0], "hug") {
		t.Errorf("no task: want one line with name and project, got %q", lines)
	}
	in.Row = Row{Task: "0stvf7", Total: 3}
	if lines := SelfLines(in, 80); len(lines) != 2 || !strings.Contains(lines[1], "0stvf7") {
		t.Errorf("with a task: want two lines naming it, got %q", lines)
	}
	if lines := SelfLines(SelfInfo{Name: "wren"}, 80); len(lines) != 2 {
		t.Errorf("a team member without a task keeps its two lines, got %q", lines)
	}
}
