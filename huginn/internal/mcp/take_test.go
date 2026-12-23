package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/internal/cli"
	"github.com/veridit/hug/huginn/piginbox"
)

// et85h1: task_take takes agent and model and records both; without a model
// it fails with a fix that names the model.
func TestTakeRecordsAgentAndModel(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "Git Person"}, {"config", "user.email", "t@example.invalid"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	t.Setenv("HUG_USER", "")
	t.Setenv("HUG_MODEL", "")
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
	failed, created := call("new", map[string]any{"title": "Over MCP", "goal": "G", "purpose": "P", "principle": "Q", "accept": []string{"C"}})
	if failed {
		t.Fatal(created)
	}
	id := created["task"].(map[string]any)["id"].(string)

	failed, m := call("take", map[string]any{"id": id, "cwd": dir})
	if !failed || !strings.Contains(m["error"].(string), "no model given") || m["fix"] != "hug task take "+id+" --model MODEL" {
		t.Fatalf("take without model: %v", m)
	}
	failed, m = call("take", map[string]any{"id": id, "agent": "poodle", "model": "claude-opus-5-5", "cwd": dir, "estimate": "10", "budget": "15.25"})
	if failed {
		t.Fatal(m)
	}
	tk := m["task"].(map[string]any)
	// tzc9hb check 3: the MCP result carries the same reminder as the CLI.
	if g, _ := m["guide"].([]any); len(g) != 2 || !strings.Contains(g[0].(string), "todos: your own next steps on "+id) || m["next"] != "hug task show "+id {
		t.Fatalf("guide %v next %v", m["guide"], m["next"])
	}
	if as := tk["assignee"].([]any); len(as) != 1 || as[0] != "poodle" || tk["model"] != "claude-opus-5-5" {
		t.Fatalf("assignee %v model %v", tk["assignee"], tk["model"])
	}
	_, m = call("show", map[string]any{"id": id})
	if tk := m["task"].(map[string]any); tk["model"] != "claude-opus-5-5" || tk["estimate"] != "10.00" || tk["budget"] != "15.25" || tk["spending"] == nil {
		t.Fatal(m)
	}
	files, _ := globID(filepath.Join(dir, cli.TaskDir), id)
	b, _ := os.ReadFile(files[0])
	if !strings.Contains(string(b), `assignee: ["poodle"]`) || !strings.Contains(string(b), `model: "claude-opus-5-5"`) || strings.Contains(string(b), "Git Person") {
		t.Fatalf("task file:\n%s", b)
	}
	// tb0dra check 2: task_done asks the question and stores the answer.
	tools, e := cs.ListTools(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, tl := range tools.Tools {
		if tl.Name == "done" && (!strings.Contains(tl.Description, "did the instructions") || !strings.Contains(fmt.Sprint(tl.InputSchema), "reflection")) {
			t.Fatalf("done tool: %s %v", tl.Description, tl.InputSchema)
		}
	}
	if failed, m := call("update", map[string]any{"id": id, "action": "check", "item": 1}); failed {
		t.Fatal(m)
	}
	if failed, m := call("done", map[string]any{"id": id, "reflection": "the take hint 'next: hug task show ID' was clear", "agent": "poodle"}); failed {
		t.Fatal(m)
	}
	b, _ = os.ReadFile(files[0])
	if !strings.Contains(string(b), ", poodle): the take hint 'next: hug task show ID' was clear") {
		t.Fatalf("reflection not stored:\n%s", b)
	}
}

// x1t1t1: task_take always requires cwd (one habit for agents). Without it,
// or with a relative path or a folder outside git, it fails with a fix line;
// with it, the branch and worktree of that folder are recorded.
func TestTakeRequiresCwdAndRecordsBranch(t *testing.T) {
	dir := t.TempDir()
	dir, _ = filepath.EvalSymlinks(dir)
	git := func(at string, args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", at}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, e := c.CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	git(dir, "init", "-q", "-b", "main")
	git(dir, "config", "user.name", "t")
	git(dir, "config", "user.email", "t@t")
	git(dir, "commit", "-q", "--allow-empty", "-m", "init")
	wt := filepath.Join(t.TempDir(), "feat-x")
	git(dir, "worktree", "add", "-q", "-b", "feat/x", wt)
	wt, _ = filepath.EvalSymlinks(wt)
	t.Setenv("HUG_USER", "")
	t.Setenv("HUG_MODEL", "")
	t.Setenv("JCODE_SESSION_ID", "")
	ctx := context.Background()
	// The server runs in the main checkout; the agent works in the worktree.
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
	call := func(name string, input map[string]any) (bool, map[string]any) {
		t.Helper()
		out, e := cs.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: input})
		if e != nil {
			t.Fatal(e)
		}
		var m map[string]any
		json.Unmarshal([]byte(out.Content[0].(*sdk.TextContent).Text), &m)
		return out.IsError, m
	}
	_, created := call("new", map[string]any{"title": "Over MCP", "goal": "G", "purpose": "P", "principle": "Q", "accept": []string{"C"}})
	id := created["task"].(map[string]any)["id"].(string)
	for _, bad := range []map[string]any{
		{"id": id, "model": "claude-opus-5-5"},
		{"id": id, "model": "claude-opus-5-5", "cwd": "relative/dir"},
		{"id": id, "model": "claude-opus-5-5", "cwd": t.TempDir()},
	} {
		failed, m := call("take", bad)
		fix, _ := m["fix"].(string)
		if !failed || fix == "" || !strings.Contains(fix, "cwd") {
			t.Fatalf("take %v must fail with a cwd fix: %v", bad, m)
		}
	}
	failed, m := call("take", map[string]any{"id": id, "agent": "poodle", "model": "claude-opus-5-5", "cwd": filepath.Join(wt)})
	if failed {
		t.Fatal(m)
	}
	tk := m["task"].(map[string]any)
	if tk["branch"] != "feat/x" || tk["worktree"] != wt || tk["model"] != "claude-opus-5-5" {
		t.Fatalf("branch %v worktree %v model %v", tk["branch"], tk["worktree"], tk["model"])
	}
}

// snn616 review M1: task_done, called through hug mcp, leaves the restart
// marker too (the same code as the CLI), where the extension's regex on a
// bash command saw nothing of a done from a codemode script.
func TestTaskDoneLeavesTheRestartMarker(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "Git Person"}, {"config", "user.email", "t@example.invalid"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	marker := filepath.Join(t.TempDir(), "restart", "poodle.json")
	t.Setenv("HUG_USER", "poodle")
	t.Setenv("HUG_MODEL", "")
	t.Setenv("JCODE_SESSION_ID", "")
	t.Setenv("HUG_TEAM_RESTART", marker)
	loc, lerr := gitbranch.Locate(dir)
	if lerr != nil {
		t.Fatal(lerr)
	}
	t.Setenv("HUG_TEAM_BOARD", loc.Common)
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
	_, created := call("new", map[string]any{"title": "Marked", "goal": "G", "purpose": "P", "principle": "Q", "accept": []string{"C"}})
	id := created["task"].(map[string]any)["id"].(string)
	if failed, m := call("take", map[string]any{"id": id, "model": "m", "cwd": dir}); failed {
		t.Fatal(m)
	}
	if failed, _ := call("done", map[string]any{"id": id}); !failed {
		t.Fatal("done went through with an open check")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a refused task_done left the marker")
	}
	call("update", map[string]any{"id": id, "action": "check", "item": 1})
	if failed, m := call("done", map[string]any{"id": id}); failed {
		t.Fatal(m)
	}
	if r, ok := piginbox.TakeRestart(marker); !ok || r.Task != id || r.Member != "poodle" {
		t.Fatalf("marker after task_done: %+v %v", r, ok)
	}
}

// tm86js: the task_update note action takes handover: true, the same as
// hug task note ID --handover.
func TestTaskUpdateNoteHandoverLeavesTheMarker(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.name", "Git Person"}, {"config", "user.email", "t@example.invalid"}, {"commit", "-q", "--allow-empty", "-m", "init"}} {
		if out, e := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); e != nil {
			t.Fatalf("git %v: %s %v", args, out, e)
		}
	}
	marker := filepath.Join(t.TempDir(), "restart", "poodle.json")
	t.Setenv("HUG_USER", "poodle")
	t.Setenv("HUG_MODEL", "")
	t.Setenv("JCODE_SESSION_ID", "")
	t.Setenv("HUG_TEAM_RESTART", marker)
	loc, lerr := gitbranch.Locate(dir)
	if lerr != nil {
		t.Fatal(lerr)
	}
	t.Setenv("HUG_TEAM_BOARD", loc.Common)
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
	_, created := call("new", map[string]any{"title": "Handed", "goal": "G", "purpose": "P", "principle": "Q", "accept": []string{"C"}})
	id := created["task"].(map[string]any)["id"].(string)
	if failed, m := call("take", map[string]any{"id": id, "model": "m", "cwd": dir}); failed {
		t.Fatal(m)
	}
	if failed, m := call("update", map[string]any{"id": id, "action": "note", "text": "plain"}); failed {
		t.Fatal(m)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a plain note left the marker")
	}
	if failed, m := call("update", map[string]any{"id": id, "action": "note", "text": "state: x; next: y", "handover": true}); failed {
		t.Fatal(m)
	}
	if r, ok := piginbox.TakeRestart(marker); !ok || r.Task != id || r.Member != "poodle" || !r.Handover {
		t.Fatalf("marker after a handover note: %+v %v", r, ok)
	}
}
