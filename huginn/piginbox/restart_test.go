package piginbox

import (
	"path/filepath"
	"testing"
	"time"
)

func TestTaskDone(t *testing.T) {
	bash := func(c string) map[string]any { return map[string]any{"command": c} }
	for _, c := range []struct {
		tool string
		in   map[string]any
		id   string
	}{
		{"bash", bash("hug task done abc123"), "abc123"},
		{"bash", bash("HUG_USER=wren hug task done abc123"), "abc123"},
		{"bash", bash("cd /x && hug task done abc123 2>&1"), "abc123"},
		{"bash", bash("hug task note abc123 x; hug task done abc123"), "abc123"},
		{"bash", bash("grep 'hug task done abc123' notes.md"), ""},
		{"bash", bash("echo hug task done abc123"), ""},
		{"bash", bash("hug task done"), ""},
		{"bash", bash("hug task show abc123"), ""},
		{"mcp__hug__task_done", map[string]any{"id": "abc123"}, "abc123"},
		{"task_done", map[string]any{"id": "abc123"}, "abc123"},
		{"task_done", map[string]any{}, ""},
		{"read", bash("hug task done abc123"), ""},
	} {
		if id, ok := TaskDone(c.tool, c.in); id != c.id || ok != (c.id != "") {
			t.Errorf("TaskDone(%s, %v) = %q, %v; want %q", c.tool, c.in, id, ok, c.id)
		}
	}
}

func TestRestartMarkerIsTakenOnce(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "wren.json")
	if _, ok := TakeRestart(p); ok {
		t.Fatal("a marker before any was written")
	}
	at := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := WriteRestart(p, Restart{Member: "wren", Task: "abc123", At: at}); err != nil {
		t.Fatal(err)
	}
	r, ok := TakeRestart(p)
	if !ok || r.Task != "abc123" || r.Member != "wren" || !r.At.Equal(at) {
		t.Fatalf("took %+v, %v", r, ok)
	}
	if _, ok := TakeRestart(p); ok {
		t.Fatal("the marker survived being taken")
	}
}
