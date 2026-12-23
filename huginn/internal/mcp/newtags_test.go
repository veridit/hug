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

// np32aj ruling 1: the MCP task_new reply carries the same next: line as
// the command, and task_new takes tag.
func TestNewOverMCPOffersTags(t *testing.T) {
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
	for _, args := range [][]string{{"init"}, {"tags", "add", "compiler"}, {"tags", "add", "parser"}} {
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
	call := func(input map[string]any) (string, string) {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: "new", Arguments: input})
		if e != nil {
			t.Fatal(e)
		}
		text := out.Content[0].(*sdk.TextContent).Text
		if out.IsError {
			t.Fatal(text)
		}
		var r struct {
			Next string `json:"next"`
			Task struct {
				ID     string   `json:"id"`
				Labels []string `json:"labels"`
			} `json:"task"`
		}
		if e := json.Unmarshal([]byte(text), &r); e != nil {
			t.Fatalf("%v\n%s", e, text)
		}
		return r.Next, strings.Join(r.Task.Labels, ",") + " " + r.Task.ID
	}
	base := map[string]any{"title": "Rows", "goal": "G", "purpose": "P", "principle": "Q", "accept": []any{"one"}}
	next, got := call(base)
	id := strings.Fields(got)[len(strings.Fields(got))-1]
	if want := "hug task set " + id + " --tag NAME   (tags: compiler, parser)"; next != want {
		t.Fatalf("next:\n got %q\nwant %q", next, want)
	}
	tagged := map[string]any{"title": "Rows2", "goal": "G", "purpose": "P", "principle": "Q", "accept": []any{"one"}, "tag": []any{"parser"}}
	next, got = call(tagged)
	if !strings.HasPrefix(got, "parser ") || strings.Contains(next, "--tag NAME") {
		t.Fatalf("tagged new: next %q labels %q", next, got)
	}
}
