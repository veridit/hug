package mcp

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/veridit/hug/huginn/internal/cli"
)

// 19z3db checks 1 and 2 (MCP half): on a board with hug upgrade work
// pending, the server's first task_* reply on that board names it, with
// its fix, in the reply's upgrade field and its text; later replies do
// not; once hug upgrade --apply has run, a new server says nothing.
func TestMCPReplySaysPendingUpgradeOnce(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "T"}, {"config", "user.email", "t@example.invalid"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	t.Setenv("HUG_USER", "")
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
	// An older hug's group: line (before v0.7.125), committed.
	board := filepath.Join(dir, ".hug/tasks")
	p := filepath.Join(board, id[:1], id+".md")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(raw), "\nlabels: ", "\ngroup: \"later\"\nlabels: ", 1)
	if s == string(raw) {
		s = strings.Replace(string(raw), "\nstate: ", "\ngroup: \"later\"\nstate: ", 1)
	}
	os.WriteFile(p, []byte(s), 0o644)
	if out, e := exec.Command("git", "-C", board, "commit", "-qam", "older hug").CombinedOutput(); e != nil {
		t.Fatalf("%s %v", out, e)
	}

	connect := func() *sdk.ClientSession {
		t.Helper()
		ct, st := sdk.NewInMemoryTransports()
		ss, e := New(a).Connect(ctx, st, nil)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { ss.Close() })
		cs, e := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, ct, nil)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { cs.Close() })
		return cs
	}
	call := func(cs *sdk.ClientSession, tool string, args map[string]any) (string, map[string]any) {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: tool, Arguments: args})
		if e != nil {
			t.Fatal(e)
		}
		m, _ := out.StructuredContent.(map[string]any)
		return out.Content[0].(*sdk.TextContent).Text, m
	}
	cs := connect()
	text, m := call(cs, "show", map[string]any{"id": id})
	want := "has hug upgrade work pending (1 task file on an old layout)\nfix: hug upgrade, then hug upgrade --apply"
	if up, _ := m["upgrade"].(string); !strings.Contains(up, want) || !strings.Contains(up, dir) || !strings.Contains(text, "hug upgrade --apply") {
		t.Fatalf("the first reply on an old board does not name the upgrade (mutant a):\nupgrade %q\n%s", up, text)
	}
	if text, m := call(cs, "list", nil); m["upgrade"] != nil || strings.Contains(text, "hug upgrade") {
		t.Fatalf("said twice by one server on one board (mutant b):\n%s", text)
	}
	run("upgrade", "--apply")
	cs = connect()
	if text, m := call(cs, "show", map[string]any{"id": id}); m["upgrade"] != nil || strings.Contains(text, "hug upgrade") {
		t.Fatalf("said after hug upgrade had nothing to do (mutant c):\n%s", text)
	}
	// The board falls behind while this server runs (an older hug's line
	// comes in): the next reply names it, once.
	raw, _ = os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(raw), "\nstate: ", "\nstatus: ", 1)), 0o644)
	if out, e := exec.Command("git", "-C", board, "commit", "-qam", "older hug again").CombinedOutput(); e != nil {
		t.Fatalf("%s %v", out, e)
	}
	if _, m := call(cs, "list", nil); !strings.Contains(fmt.Sprint(m["upgrade"]), want) {
		t.Fatalf("the board fell behind and this server does not say it: %v", m["upgrade"])
	}
}
