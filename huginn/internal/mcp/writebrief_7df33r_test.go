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

// crab's AMEND 1 on 7df33r: MCP's answer (and ask, note, request) says what
// was stored, and the question's number, in "wrote"; the task is the short one.
func TestUpdateRepliesNameTheStoredTextAndKeepTheTaskShort(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "Git Person"}, {"config", "user.email", "t@example.invalid"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	t.Setenv("HUG_USER", "tester")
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
	call := func(name string, input map[string]any) map[string]any {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: input})
		if e != nil {
			t.Fatal(e)
		}
		var m map[string]any
		if e := json.Unmarshal([]byte(out.Content[0].(*sdk.TextContent).Text), &m); e != nil {
			t.Fatal(e)
		}
		if out.IsError {
			t.Fatalf("%s %v failed: %v", name, input, m)
		}
		return m
	}
	wrote := func(m map[string]any) string {
		var parts []string
		for _, x := range m["wrote"].([]any) {
			parts = append(parts, x.(string))
		}
		return strings.Join(parts, "\n")
	}
	id := call("new", map[string]any{"title": "Big", "goal": "G", "purpose": "P", "principle": "Q", "accept": []string{"C"}})["task"].(map[string]any)["id"].(string)
	call("update", map[string]any{"id": id, "action": "note", "text": strings.Repeat("BIGNOTE history of the task. ", 2000)})
	for _, c := range []struct {
		in   map[string]any
		want string
	}{
		{map[string]any{"action": "note", "text": "a note\nof two lines"}, "noted: a note …"},
		{map[string]any{"action": "ask", "to": "jhf", "text": "which way?\nand why"}, "question 1 to jhf: which way? …"},
		{map[string]any{"action": "ask", "to": "jhf", "text": "second one"}, "question 2 to jhf: second one"},
		{map[string]any{"action": "answer", "item": 2, "text": "this way\nbecause"}, "answered question 2: this way …"},
		{map[string]any{"action": "request", "text": "change it\nplease"}, "request 1: change it …"},
		{map[string]any{"action": "resolve", "item": 1, "text": "changed\nsee diff"}, "resolved request 1: changed …"},
	} {
		c.in["id"] = id
		if c.in["action"] == "answer" {
			c.in["agent"] = "jhf"
		}
		m := call("update", c.in)
		if got := wrote(m); !strings.Contains(got, c.want) {
			t.Errorf("%v: wrote %q, want it to contain %q", c.in["action"], got, c.want)
		}
		b, _ := json.Marshal(m)
		if strings.Contains(string(b), "BIGNOTE") || len(b) > 2500 {
			t.Errorf("%v: the reply is %d bytes and holds the notes", c.in["action"], len(b))
		}
	}
}
