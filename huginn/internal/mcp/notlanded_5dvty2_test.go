package mcp

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/veridit/hug/huginn/internal/cli"
	"github.com/veridit/hug/internal/gitquiet"
)

// 5dvty2: one hug mcp server lives for hours. task_done is refused while the
// approval is not on origin/main; then ANOTHER process (plain git here, as
// crab's hug land) puts it there; the same server's next task_done goes
// through, whatever the first call learned.
func TestMCPDoneSeesOriginMainMovedByAnotherProcess(t *testing.T) {
	root := t.TempDir()
	run := func(dir string, args ...string) string {
		t.Helper()
		out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
		return strings.TrimSpace(string(out))
	}
	origin, dir := filepath.Join(root, "origin.git"), filepath.Join(root, "work")
	run(root, "init", "-q", "--bare", "-b", "main", origin)
	gitquiet.Remote(t, origin)
	if e := os.MkdirAll(dir, 0o755); e != nil {
		t.Fatal(e)
	}
	run(dir, "init", "-q", "-b", "main")
	run(dir, "config", "user.name", "Git Person")
	run(dir, "config", "user.email", "t@example.invalid")
	run(dir, "commit", "-q", "--allow-empty", "-m", "init")
	run(dir, "remote", "add", "origin", origin)
	run(dir, "push", "-q", "origin", "main")
	run(dir, "fetch", "-q", "origin")
	run(dir, "commit", "-q", "--allow-empty", "-m", "unlanded work")
	tip := run(dir, "rev-parse", "HEAD")
	t.Setenv("HUG_USER", "poodle")
	t.Setenv("HUG_MODEL", "")
	t.Setenv("JCODE_SESSION_ID", "")
	t.Setenv("HUG_TEAM_RESTART", "")
	ctx := context.Background()
	a := &cli.App{Cwd: dir, Out: os.Stderr, Err: os.Stderr}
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
	for _, args := range [][]string{{"init"}} {
		if _, e := a.Execute(ctx, args); e != nil {
			t.Fatal(e)
		}
	}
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
	_, created := call("new", map[string]any{"title": "Approved", "goal": "G", "purpose": "P", "principle": "Q", "accept": []string{"C"}})
	id := created["task"].(map[string]any)["id"].(string)
	if failed, m := call("take", map[string]any{"id": id, "model": "m", "cwd": dir}); failed {
		t.Fatal(m)
	}
	if failed, m := call("update", map[string]any{"id": id, "action": "check", "item": 1, "text": "evidence: it holds"}); failed {
		t.Fatal(m)
	}
	for _, args := range [][]string{{"review", id, "--by", "crab"}, {"answer", id, "APPROVE " + tip[:10] + " (CI 1 3/3)", "--as", "crab"}} {
		if _, e := a.Execute(ctx, args); e != nil {
			t.Fatal(e)
		}
	}
	failed, m := call("done", map[string]any{"id": id})
	if !failed || !strings.Contains(m["error"].(string), "not on origin/main") {
		t.Fatalf("before the land: failed %v %v, want the refusal", failed, m)
	}
	run(dir, "update-ref", "refs/remotes/origin/main", tip) // another process lands it
	if failed, m := call("done", map[string]any{"id": id}); failed {
		t.Errorf("after another process landed %s: task_done still refused: %v", tip[:7], m)
	}
}
