package piginbox

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLeaveRestart(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "wren.json")
	at := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	for name, c := range map[string]struct {
		env  map[string]string
		task string
		want bool
	}{
		"run and member":     {map[string]string{RestartEnv: p, "HUG_USER": "wren"}, "abc123", true},
		"not under team run": {map[string]string{"HUG_USER": "wren"}, "abc123", false},
		"not a member":       {map[string]string{RestartEnv: p}, "abc123", false},
		"blank member":       {map[string]string{RestartEnv: p, "HUG_USER": "  "}, "abc123", false},
		"no task":            {map[string]string{RestartEnv: p, "HUG_USER": "wren"}, "", false},
	} {
		os.Remove(p)
		got, err := LeaveRestart(env(c.env), c.task, at)
		if err != nil || got != c.want || RestartPending(p) != c.want {
			t.Errorf("%s: left=%v err=%v pending=%v, want %v", name, got, err, RestartPending(p), c.want)
		}
	}
	os.Remove(p)
	LeaveRestart(env(map[string]string{RestartEnv: p, "HUG_USER": "wren"}), "abc123", at)
	if r, ok := TakeRestart(p); !ok || r.Member != "wren" || r.Task != "abc123" || !r.At.Equal(at) {
		t.Fatalf("marker: %+v %v", r, ok)
	}
}

// finch R8: a marker that is not JSON is no marker: the extension does not end
// pig for it and the supervisor stops.
func TestGarbageMarkerIsNoMarker(t *testing.T) {
	p := filepath.Join(t.TempDir(), "wren.json")
	os.WriteFile(p, []byte("garbage"), 0o644)
	if RestartPending(p) {
		t.Fatal("a garbage file counts as pending")
	}
	if _, ok := TakeRestart(p); ok {
		t.Fatal("a garbage file restarts")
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
