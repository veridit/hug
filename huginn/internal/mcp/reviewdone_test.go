package mcp

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/veridit/hug/huginn/internal/cli"
)

// 7f21nd (crab's AMEND): task_done and task_update set state done by the
// assignee of a task in review by the coordinator are refused with the fix.
func TestMCPDoneRefusedInCoordinatorReview(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "Git Person"}, {"config", "user.email", "t@example.invalid"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	t.Setenv("HUG_USER", "poodle")
	t.Setenv("HUG_MODEL", "")
	t.Setenv("JCODE_SESSION_ID", "")
	t.Setenv("HUG_TEAM_RESTART", "")
	ctx := context.Background()
	a := &cli.App{Cwd: dir, Out: os.Stderr, Err: os.Stderr}
	for _, args := range [][]string{{"init"}, {"coordinator", "crab"}} {
		if _, e := a.Execute(ctx, args); e != nil {
			t.Fatal(e)
		}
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
	call := func(name string, input map[string]any) (bool, map[string]any) {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: input})
		if e != nil {
			t.Fatal(e)
		}
		var m map[string]any
		if e := json.Unmarshal([]byte(out.Content[0].(*sdk.TextContent).Text), &m); e != nil {
			t.Fatal(e)
		}
		return out.IsError, m
	}
	_, created := call("new", map[string]any{"title": "Reviewed", "goal": "G", "purpose": "P", "principle": "Q", "accept": []string{"C"}})
	id := created["task"].(map[string]any)["id"].(string)
	if failed, m := call("take", map[string]any{"id": id, "model": "m", "cwd": dir}); failed {
		t.Fatal(m)
	}
	if failed, m := call("update", map[string]any{"id": id, "action": "check", "item": 1, "text": "evidence: it holds"}); failed {
		t.Fatal(m)
	}
	for name, c := range map[string]struct {
		tool string
		in   map[string]any
	}{
		"task_done":                  {"done", map[string]any{"id": id}},
		"task_update set state done": {"update", map[string]any{"id": id, "action": "set", "state": "done"}},
	} {
		failed, m := call(c.tool, c.in)
		if !failed || !strings.Contains(m["error"].(string), "in review by crab") || m["fix"] != "hug task next" {
			t.Errorf("%s: failed %v %v", name, failed, m)
		}
	}
	_, shown := call("show", map[string]any{"id": id})
	if tk, _ := shown["task"].(map[string]any); tk["state"] != "doing" {
		t.Fatalf("state after the refusals: %v", shown)
	}
}
