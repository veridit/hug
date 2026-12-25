package piginbox

import (
	"testing"
	"time"
)

func bashResult(cmd string) map[string]any {
	return map[string]any{"toolName": "bash", "input": map[string]any{"command": cmd}}
}

// takvrv check 1: a finished tool call that may have changed the task asks
// for a task read; check 2: context use is at most ContextEvery old; check 3:
// nothing else asks for anything.
func TestRefreshAfterTool(t *testing.T) {
	t0 := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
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
		{"old context", bashResult("go test ./..."), ContextEvery, RefreshContext},
		{"old context, read tool", map[string]any{"toolName": "read"}, time.Minute, RefreshContext},
		{"task wins over old context", bashResult("hug task take abc123"), time.Minute, RefreshTask},
	}
	for _, c := range cases {
		var p RefreshPolicy
		p.Drawn(t0)
		if got := p.AfterTool(c.data, t0.Add(c.ago)); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// A redraw restarts the 30 seconds: the next quiet tool call asks for nothing.
func TestRefreshClockRestartsAtEachDraw(t *testing.T) {
	t0 := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	var p RefreshPolicy
	p.Drawn(t0)
	if got := p.AfterTool(bashResult("ls"), t0.Add(31*time.Second)); got != RefreshContext {
		t.Fatalf("at 31s: %v, want RefreshContext", got)
	}
	if got := p.AfterTool(bashResult("ls"), t0.Add(32*time.Second)); got != RefreshNone {
		t.Errorf("1s after a redraw: %v, want RefreshNone (nothing changed)", got)
	}
	if got := p.AfterTool(bashResult("hug task check abc 1 x"), t0.Add(33*time.Second)); got != RefreshTask {
		t.Errorf("a task write: %v", got)
	}
	if got := p.AfterTool(bashResult("ls"), t0.Add(62*time.Second)); got != RefreshNone {
		t.Errorf("29s after the task redraw: %v, want RefreshNone", got)
	}
}
