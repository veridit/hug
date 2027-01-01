package mcp

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/veridit/hug/huginn/internal/cli"
	"github.com/veridit/hug/huginn/internal/task"
)

// fxd9xd check 1 over MCP: task_take is refused while the agent holds a
// doing task untouched for 24 hours, with exit_code 3, the stale task in
// waiting and its step in fixes; with does not get past it. task_next with
// mine lists it first (check 3).
func TestStaleTakeOverMCPIsRefused(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "T"}, {"config", "user.email", "t@example.invalid"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	t.Setenv("HUG_USER", "kestrel") // task_next has no agent: who asks is HUG_USER
	t.Setenv("HUG_MODEL", "")
	t.Setenv("JCODE_SESSION_ID", "")
	t.Setenv("JCODE_HOME", dir+"/.no-jcode")
	now := time.Now().Truncate(time.Minute)
	clock := func(at time.Time) {
		task.Now = func() time.Time { return at }
		t.Setenv("GIT_AUTHOR_DATE", at.Format(time.RFC3339))
		t.Setenv("GIT_COMMITTER_DATE", at.Format(time.RFC3339))
	}
	old := task.Now
	t.Cleanup(func() { task.Now = old })
	clock(now.Add(-30 * time.Hour))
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
		// d2vn0m: what ends a refusal is its reply with the fix, not a header.
		if last := out.Content[len(out.Content)-1].(*sdk.TextContent).Text; out.IsError && (!strings.HasPrefix(last, "{") || !strings.Contains(last, `"fix":"hug task `)) {
			t.Fatalf("a refusal ends with %q, not its fix", last)
		}
		return m, out.IsError
	}
	ids := []string{}
	for _, title := range []string{"Old", "New"} {
		m, bad := call("new", map[string]any{"title": title, "goal": "G", "purpose": "P", "principle": "Q", "accept": []any{"C"}})
		if bad {
			t.Fatal(m)
		}
		ids = append(ids, m["task"].(map[string]any)["id"].(string))
	}
	take := func(id, with string) (map[string]any, bool) {
		in := map[string]any{"id": id, "model": "claude-opus-5-5", "agent": "kestrel", "cwd": dir}
		if with != "" {
			in["with"] = with
		}
		return call("take", in)
	}
	if m, bad := take(ids[0], ""); bad {
		t.Fatal(m)
	}
	clock(now)
	for _, with := range []string{"", ids[0]} {
		m, bad := take(ids[1], with)
		if !bad {
			t.Fatalf("task_take (with %q) while %s is 30 hours untouched succeeded: %v", with, ids[0], m)
		}
		if code, _ := m["exit_code"].(float64); code != 3 {
			t.Fatalf("exit_code %v, want 3: %v", m["exit_code"], m)
		}
		if p, _ := m["error"].(string); !strings.Contains(p, "kestrel holds 1 doing task untouched for 24 hours or more") || !strings.Contains(p, "hug moves none of them") {
			t.Fatalf("error %q", p)
		}
		if m["next"] != m["fix"] || !strings.HasPrefix(m["fix"].(string), "hug task ") {
			t.Fatalf("next %v, fix %v: the last word of a refusal is a command", m["next"], m["fix"])
		}
		waiting, _ := m["waiting"].([]any)
		want := "hug task wait " + ids[0] + ` "on what"` // in hand and stale: a note frees nothing (d2vn0m)
		if len(waiting) != 2 || !strings.HasPrefix(waiting[0].(string), ids[0]+" (Old) untouched") || m["fix"] != want {
			t.Fatalf("waiting %v fix %v, want %s and %s", m["waiting"], m["fix"], ids[0], want)
		}
	}
	m, bad := call("next", map[string]any{"mine": true})
	if bad || m["next"] != "hug task note "+ids[0]+` "where it stands"` {
		t.Fatalf("task_next mine: %v", m)
	}
}
