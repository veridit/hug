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
	agent, data, board := t.TempDir(), t.TempDir(), boardIn(t)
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
		name, member := Shown(env(c.env), agent, data, c.pid, "", c.board)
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

// What Jørgen's own pig looks like: the run file has the session and no name;
// the name hug gave it is a record in DATA/agents (harness pig, id = session).
func TestShownNameComesFromTheAgentsRecordOfTheSession(t *testing.T) {
	agent, data, board := t.TempDir(), t.TempDir(), boardIn(t)
	if _, err := RegisterRun(agent, Presence{PID: 42690, Session: "01a2ae77-83b3"}); err != nil {
		t.Fatal(err)
	}
	rec := func(name, harness, id string) {
		t.Helper()
		dir := filepath.Join(data, "agents")
		os.MkdirAll(dir, 0o755)
		b := `{"name":"` + name + `","harness":"` + harness + `","id":"` + id + `","at":"2026-12-25T10:00:00Z"}`
		if err := os.WriteFile(filepath.Join(dir, name+".json"), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	shown := func(sid string) string { n, _ := Shown(env(nil), agent, data, 42690, sid, board); return n }
	if got := shown(""); got != "" {
		t.Fatalf("no record yet: name %q", got)
	}
	rec("badger", "antigravity", "01a2ae77-83b3") // another harness's id is not ours
	rec("owl", "pig", "another-session")
	if got := shown(""); got != "" {
		t.Fatalf("records of other sessions or harnesses: name %q", got)
	}
	rec("kite", "pig", "01a2ae77-83b3")
	if got := shown(""); got != "kite" {
		t.Errorf("run file with no name, record kite: Shown %q, want kite", got)
	}
	// The session the extension knows wins over the run file's, and a
	// rename is seen at the next look (nothing is kept).
	rec("heron", "pig", "resumed-session")
	if got := shown("resumed-session"); got != "heron" {
		t.Errorf("session from the host: Shown %q, want heron", got)
	}
	os.Remove(filepath.Join(data, "agents", "kite.json"))
	rec("finch", "pig", "01a2ae77-83b3")
	if got := shown(""); got != "finch" {
		t.Errorf("after a rename: Shown %q, want finch", got)
	}
}

// Two records for one session (a rename that left the old file): the newest.
func TestAgentNameTakesTheNewestRecord(t *testing.T) {
	data := t.TempDir()
	os.MkdirAll(filepath.Join(data, "agents"), 0o755)
	for name, at := range map[string]string{"kite": "2026-12-25T10:00:00Z", "finch": "2026-12-25T11:00:00Z", "wren": "2026-12-25T09:00:00Z"} {
		b := `{"name":"` + name + `","harness":"pig","id":"s1","at":"` + at + `"}`
		if err := os.WriteFile(filepath.Join(data, "agents", name+".json"), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := AgentName(data, "s1"); got != "finch" {
		t.Errorf("AgentName = %q, want finch (the newest)", got)
	}
}

// A new session in a board has no name yet (hug names it at the first
// message): its widget is the one line without a name, so the empty session
// says hug is on.
func TestUnnamedSessionInABoardDrawsTheLineWithoutAName(t *testing.T) {
	n := 4000
	got := SelfLines(SelfInfo{Project: "hug", Model: "deepseek/deepseek-flash", Tokens: &n, Window: 1_000_000}, 80)
	if want := []string{"hug · deepseek-flash · hug · ctx 4k/1.0M"}; len(got) != 1 || got[0] != want[0] {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := SelfLines(SelfInfo{Model: "m"}, 80); got != nil {
		t.Errorf("no name and no board: want no lines, got %q", got)
	}
}
