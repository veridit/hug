package mcp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/veridit/hug/huginn/internal/cli"
)

// 8dmgp2: task_next carries the newest upgrade commit, as hug task next
// does, whether or not a task is up next.
func TestMCPNextNamesAFreshUpgrade(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "T"}, {"config", "user.email", "t@example.invalid"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	t.Setenv("HUG_USER", "plover9")
	t.Setenv("HUG_MODEL", "test-model")
	t.Setenv("JCODE_SESSION_ID", "")
	ctx := context.Background()
	a := &cli.App{Cwd: dir, Out: os.Stderr, Err: os.Stderr, Env: map[string]string{"HOME": filepath.Join(dir, ".no-home"), "JCODE_HOME": filepath.Join(dir, ".no-jcode")}}
	run := func(args ...string) cli.Reply {
		t.Helper()
		r, e := a.Execute(ctx, args)
		if e != nil {
			t.Fatalf("%v: %v", args, e)
		}
		return r
	}
	run("init")
	id := run("new", "Lex", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "a")["task"].(cli.Reply)["id"].(string)
	board := filepath.Join(dir, ".hug/tasks")
	p := filepath.Join(board, id[:1], id+".md")
	raw, _ := os.ReadFile(p)
	s := strings.Replace(string(raw), "\nlabels: ", "\ngroup: \"later\"\nlabels: ", 1)
	if s == string(raw) {
		s = strings.Replace(string(raw), "\nstate: ", "\ngroup: \"later\"\nstate: ", 1)
	}
	os.WriteFile(p, []byte(s), 0o644)
	if out, e := exec.Command("git", "-C", board, "commit", "-qam", "older hug").CombinedOutput(); e != nil {
		t.Fatalf("%s %v", out, e)
	}
	run("upgrade", "--apply")
	ct, st := sdk.NewInMemoryTransports()
	ss, e := New(a).Connect(ctx, st, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer ss.Close()
	cs, e := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, ct, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer cs.Close()
	next := func() map[string]any {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: "next"})
		if e != nil {
			t.Fatal(e)
		}
		m, _ := out.StructuredContent.(map[string]any)
		return m
	}
	want := "board upgraded 0h ago: hug upgrade by plover9: groups become tags in 1 tasks (commit "
	if m := next(); !strings.Contains(m["upgraded"].(string), want) {
		t.Fatalf("task_next with a task up: %v", m["upgraded"])
	}
	run("take", id, "--model", "m")
	run("check", id, "1", "a test passed")
	run("done", id)
	m := next()
	if u, _ := m["upgraded"].(string); m["error"] != "nothing-matches" || !strings.Contains(u, want) {
		t.Fatalf("task_next with an empty queue: %v", m)
	}
}
