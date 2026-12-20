package mcp

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/veridit/hug/huginn/internal/cli"
)

type recorder struct{ args []string }

func TestOutsideRepositoryToolError(t *testing.T) {
	ctx := context.Background()
	s := New(&cli.App{Cwd: t.TempDir()})
	ct, st := sdk.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	c := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := c.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	r, err := cs.CallTool(ctx, &sdk.CallToolParams{Name: "list", Arguments: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	if !r.IsError {
		t.Fatal("tool unexpectedly succeeded")
	}
	b, _ := json.Marshal(r)
	if !strings.Contains(string(b), "Git checkout") || !strings.Contains(string(b), "hug task init") {
		t.Fatal(string(b))
	}
}

func (r *recorder) Execute(_ context.Context, args []string) (cli.Reply, error) {
	r.args = args
	if args[0] == "done" {
		return nil, &cli.UsageError{Problem: "blocked example", Fix: "hug task check abc123 1"}
	}
	return cli.Reply{"next": "hug task take abc123", "args": args}, nil
}
func TestToolsSchemasAndRoundTrip(t *testing.T) {
	ctx := context.Background()
	r := &recorder{}
	server := New(r)
	ct, st := sdk.NewInMemoryTransports()
	ss, e := server.Connect(ctx, st, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer ss.Close()
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	cs, e := client.Connect(ctx, ct, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer cs.Close()
	tools, e := cs.ListTools(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	if len(tools.Tools) != 12 { // search: 49n9kw; requests: hbgybn
		t.Fatalf("tools=%d", len(tools.Tools))
	}
	for _, tool := range tools.Tools {
		if tool.Description == "" {
			t.Fatal(tool.Name)
		}
		b, _ := json.Marshal(tool.InputSchema)
		if strings.Contains(string(b), `"properties":{"properties"`) {
			t.Fatal(string(b))
		}
	}
	call := func(name string, input map[string]any) *sdk.CallToolResult {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: input})
		if e != nil {
			t.Fatal(e)
		}
		if len(out.Content) == 0 {
			t.Fatal("missing content")
		}
		return out
	}
	out := call("new", map[string]any{"title": "A", "goal": "G", "purpose": "P", "principle": "Q", "accept": []string{"C", "D"}, "type": "bug"})
	if out.IsError {
		t.Fatal(out)
	}
	if !reflect.DeepEqual(r.args, []string{"new", "A", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C", "--accept", "D", "--type", "bug"}) {
		t.Fatal(r.args)
	}
	call("update", map[string]any{"id": "abc123", "action": "check", "item": 2})
	if !reflect.DeepEqual(r.args, []string{"check", "abc123", "2"}) {
		t.Fatal(r.args)
	}
	call("next", map[string]any{"mine": true, "type": "bug"})
	if !reflect.DeepEqual(r.args, []string{"next", "--type", "bug", "--mine"}) {
		t.Fatal(r.args)
	}
	// 0r39a5: move_group is refused, and a group on move never reranks.
	previous := append([]string(nil), r.args...)
	for _, action := range []string{"move_group", "move"} {
		out = call("update", map[string]any{"id": "abc123", "action": action, "group": "auth"})
		if !out.IsError || !reflect.DeepEqual(r.args, previous) {
			t.Fatal(action+" with a group ran", r.args)
		}
	}
	for _, tc := range []struct {
		action string
		fields map[string]any
		want   []string
	}{
		{"check", map[string]any{"item": 1}, []string{"check", "abc123", "1"}},
		{"note", map[string]any{"text": "Blocked by API"}, []string{"note", "abc123", "Blocked by API"}},
		{"move", map[string]any{"top": true}, []string{"move", "abc123", "--top"}},
		{"plan", map[string]any{"ids": []any{"abc124", "abc125"}}, []string{"plan", "abc123", "abc124", "abc125"}},
		{"plan", map[string]any{"after": "abc124"}, []string{"plan", "--add", "abc123", "--after", "abc124"}},
		{"plan", map[string]any{"undo": true}, []string{"plan", "--drop", "abc123"}},
		{"plan", nil, []string{"plan", "--add", "abc123"}},
		{"drop", map[string]any{"text": "duplicate"}, []string{"drop", "abc123", "duplicate"}},
		{"wait", map[string]any{"text": "CI run 1"}, []string{"wait", "abc123", "CI run 1"}},
		{"wait", map[string]any{"ci": "50608783763"}, []string{"wait", "abc123", "--ci", "50608783763"}},
		{"wait", map[string]any{"ci": "7", "text": "the build"}, []string{"wait", "abc123", "the build", "--ci", "7"}},
		{"resume", nil, []string{"resume", "abc123"}},
		{"design", map[string]any{"text": "which way?", "for": "jhf"}, []string{"design", "abc123", "which way?", "--for", "jhf"}},
		{"ask", map[string]any{"text": "the look\nand the rows", "to": "jhf", "check": float64(2), "show": "rows.ans"}, []string{"ask", "abc123", "the look\nand the rows", "--to", "jhf", "--check", "2", "--show", "rows.ans"}},
		{"review", map[string]any{"by": "jhf", "show": "rows.ans"}, []string{"review", "abc123", "--by", "jhf", "--show", "rows.ans"}},
		{"design", nil, []string{"design", "abc123", "--clear"}},
		{"answer", map[string]any{"text": "drop it", "agent": "crab", "item": nil}, []string{"answer", "abc123", "drop it", "--as", "crab"}},
		{"answer", map[string]any{"text": "drop it", "agent": "crab", "item": float64(2)}, []string{"answer", "abc123", "2", "drop it", "--as", "crab"}},
	} {
		input := map[string]any{"id": "abc123", "action": tc.action, "state": "doing", "type": "chore", "item": 1, "title": "", "text": "", "assignee": "", "label": "", "priority": "", "before": "", "after": "", "group": "", "top": false, "add_deps": []any{}, "remove_deps": nil}
		for key, value := range tc.fields {
			input[key] = value
		}
		out = call("update", input)
		if out.IsError || !reflect.DeepEqual(r.args, tc.want) {
			t.Fatalf("bridge action %s: error=%v args=%v", tc.action, out, r.args)
		}
	}
	previous = append([]string(nil), r.args...)
	out = call("update", map[string]any{"id": "abc123", "action": "move_group", "group": "auth", "top": true})
	if !out.IsError || !reflect.DeepEqual(r.args, previous) {
		t.Fatal("meaningful mixed movement must remain rejected", r.args)
	}
	out = call("update", map[string]any{"id": "abc123", "action": "check", "item": nil})
	if !out.IsError {
		t.Fatal("null cannot supply required action item")
	}
	call("update", map[string]any{"id": "abc123", "add_deps": []string{"def456"}, "remove_deps": []string{"old789"}})
	if !reflect.DeepEqual(r.args, []string{"dep", "abc123", "--add", "def456", "--remove", "old789"}) {
		t.Fatal(r.args)
	}
	out = call("done", map[string]any{"id": "abc123"})
	if !out.IsError {
		t.Fatal("error should be a tool error")
	}
	b, _ := json.Marshal(out)
	if !strings.Contains(string(b), "hug task check abc123 1") {
		t.Fatal(string(b))
	}
	out = call("new", map[string]any{"title": "A", "goal": "G", "purpose": "P", "principle": "Q", "accept": []string{"C"}, "type": "typo"})
	if !out.IsError {
		t.Fatal("enum accepted")
	}
}
