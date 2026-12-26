package piginbox

import (
	"testing"
	"time"
)

func bashResult(cmd string) map[string]any {
	return map[string]any{"toolName": "bash", "input": map[string]any{"command": cmd}}
}

// takvrv check 1: a finished tool call that may have changed the task asks
// for a task read; the context use is no longer drawn (y63jfs);
// nothing else asks for anything.
func TestRefreshAfterTool(t *testing.T) {
	cases := []struct {
		name string
		data map[string]any
		ago  time.Duration
		want Refresh
	}{
		{"take", bashResult("hug task take 7q13bz --model m --as panda"), time.Second, RefreshTask},
		{"take in a chain", bashResult("cd /x && HUG_USER=panda hug task take abc123 --model m"), time.Second, RefreshTask},
		{"check", bashResult("hug task check abc123 1 'evidence'"), time.Second, RefreshTask},
		{"set", bashResult("hug task set abc123 --stage waiting"), time.Second, RefreshTask},
		{"done", bashResult("hug task done abc123"), time.Second, RefreshTask},
		{"mcp take", map[string]any{"toolName": "task_take"}, time.Second, RefreshTask},
		{"mcp update", map[string]any{"toolName": "mcp__hug__task_update"}, time.Second, RefreshTask},
		{"task show reads only", bashResult("hug task show abc123"), time.Second, RefreshNone},
		{"task ls reads only", bashResult("hug task ls --mine"), time.Second, RefreshNone},
		{"other bash", bashResult("go test ./..."), time.Second, RefreshNone},
		{"read tool", map[string]any{"toolName": "read"}, time.Second, RefreshNone},
		{"an old widget alone is no reason: it holds no context use", bashResult("go test ./..."), time.Hour, RefreshNone},
	}
	for _, c := range cases {
		var p RefreshPolicy
		if got := p.AfterTool(c.data); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
