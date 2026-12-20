package mcp

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/veridit/hug/huginn/internal/cli"
)

// cahk58: task_take with from and reason hands a doing task over.
func TestTakeFromOverMCP(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "T"}, {"config", "user.email", "t@example.invalid"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	t.Setenv("HUG_USER", "")
	t.Setenv("HUG_MODEL", "")
	t.Setenv("JCODE_SESSION_ID", "")
	t.Setenv("JCODE_HOME", dir+"/.no-jcode")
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
	call := func(name string, input map[string]any) (map[string]any, bool) {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: input})
		if e != nil {
			t.Fatal(e)
		}
		var m map[string]any
		if e := json.Unmarshal([]byte(out.Content[0].(*sdk.TextContent).Text), &m); e != nil {
			t.Fatal(e)
		}
		return m, out.IsError
	}
	m, bad := call("new", map[string]any{"title": "Hand", "goal": "G", "purpose": "P", "principle": "Q", "accept": []any{"C"}})
	if bad {
		t.Fatal(m)
	}
	id := m["task"].(map[string]any)["id"].(string)
	if m, bad = call("take", map[string]any{"id": id, "model": "deepseek-v4-pro", "agent": "wyvern", "cwd": dir}); bad {
		t.Fatal(m)
	}
	if m, bad = call("take", map[string]any{"id": id, "model": "claude-opus-5-5", "agent": "calf", "cwd": dir, "from": "wyvern"}); !bad {
		t.Fatalf("from without reason succeeded: %v", m)
	}
	if m, bad = call("take", map[string]any{"id": id, "model": "claude-opus-5-5", "agent": "calf", "cwd": dir, "from": "wyvern", "reason": "wyvern stopped"}); bad {
		t.Fatalf("task_take from: %v", m)
	}
	tk := m["task"].(map[string]any)
	if got := tk["model"]; got != "claude-opus-5-5" {
		t.Fatalf("model %v: %v", got, m)
	}
	if as, _ := tk["assignee"].([]any); len(as) != 1 || as[0] != "calf" {
		t.Fatalf("assignee %v", tk["assignee"])
	}
}
