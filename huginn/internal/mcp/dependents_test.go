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

// f8gk0k check 3: task_show returns the dependents of a blocker.
func TestShowDependentsOverMCP(t *testing.T) {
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
	call := func(name string, input map[string]any) (string, bool) {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: input})
		if e != nil {
			t.Fatal(e)
		}
		return out.Content[0].(*sdk.TextContent).Text, out.IsError
	}
	mk := func(title string) string {
		text, bad := call("new", map[string]any{"title": title, "goal": "G", "purpose": "P", "principle": "Q", "accept": []any{"one"}})
		if bad {
			t.Fatal(text)
		}
		var created map[string]any
		json.Unmarshal([]byte(text), &created)
		return created["task"].(map[string]any)["id"].(string)
	}
	blocker, waiting := mk("API"), mk("Form")
	if text, bad := call("update", map[string]any{"id": waiting, "action": "dep", "add_deps": []any{blocker}}); bad {
		t.Fatal(text)
	}
	text, _ := call("show", map[string]any{"id": blocker})
	var shown map[string]any
	json.Unmarshal([]byte(text), &shown)
	ds, _ := shown["task"].(map[string]any)["dependent_details"].([]any)
	if len(ds) != 1 || ds[0].(map[string]any)["id"] != waiting || ds[0].(map[string]any)["title"] != "Form" {
		t.Fatalf("task_show dependent_details: %s", text)
	}
}
