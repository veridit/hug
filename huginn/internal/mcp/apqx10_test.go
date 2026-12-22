package mcp

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/veridit/hug/huginn/internal/cli"
)

// apqx10 check 1: task_list says 2/3 for four checks with one struck and
// two ticked (cv7nwz).
func TestListProgressSkipsStruckOverMCP(t *testing.T) {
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
	a := &cli.App{Cwd: dir, Out: os.Stderr, Err: os.Stderr}
	if _, e := a.Execute(ctx, []string{"init"}); e != nil {
		t.Fatal(e)
	}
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
	call := func(name string, input map[string]any) string {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: input})
		if e != nil {
			t.Fatal(e)
		}
		text := out.Content[0].(*sdk.TextContent).Text
		if out.IsError {
			t.Fatalf("%s: %s", name, text)
		}
		return text
	}
	created := call("new", map[string]any{"title": "Four", "goal": "G", "purpose": "P", "principle": "Q", "accept": []any{"a", "b", "c", "d"}})
	i := strings.Index(created, `"id"`)
	id := created[i+6 : i+12]
	call("update", map[string]any{"id": id, "action": "strike", "item": 1, "reason": "not relevant"})
	call("update", map[string]any{"id": id, "action": "check", "item": 2, "text": "evidence one"})
	call("update", map[string]any{"id": id, "action": "check", "item": 3, "text": "evidence two"})
	list := call("list", map[string]any{})
	if !strings.Contains(list, "2/3") {
		t.Fatalf("task_list lacks 2/3 for %s:\n%s", id, list)
	}
}
