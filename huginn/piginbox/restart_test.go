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
	board := t.TempDir()
	for name, c := range map[string]struct {
		env   map[string]string
		task  string
		board string
		want  bool
	}{
		"run and member":     {map[string]string{RestartEnv: p, BoardEnv: board, "HUG_USER": "wren"}, "abc123", board, true},
		"not under team run": {map[string]string{BoardEnv: board, "HUG_USER": "wren"}, "abc123", board, false},
		"not a member":       {map[string]string{RestartEnv: p, BoardEnv: board}, "abc123", board, false},
		"blank member":       {map[string]string{RestartEnv: p, BoardEnv: board, "HUG_USER": "  "}, "abc123", board, false},
		"no task":            {map[string]string{RestartEnv: p, BoardEnv: board, "HUG_USER": "wren"}, "", board, false},
		"another board":      {map[string]string{RestartEnv: p, BoardEnv: board, "HUG_USER": "wren"}, "abc123", t.TempDir(), false},
		"no board named":     {map[string]string{RestartEnv: p, "HUG_USER": "wren"}, "abc123", board, false},
		"no board done":      {map[string]string{RestartEnv: p, BoardEnv: board, "HUG_USER": "wren"}, "abc123", "", false},
	} {
		os.Remove(p)
		got, err := LeaveRestart(env(c.env), c.board, c.task, at)
		if err != nil || got != c.want || RestartPending(p) != c.want {
			t.Errorf("%s: left=%v err=%v pending=%v, want %v", name, got, err, RestartPending(p), c.want)
		}
	}
	os.Remove(p)
	LeaveRestart(env(map[string]string{RestartEnv: p, BoardEnv: board, "HUG_USER": "wren"}), board, "abc123", at)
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

// finch L5: a marker without a task is no marker, for the extension and for
// the supervisor alike.
func TestMarkerWithoutATaskIsNoMarker(t *testing.T) {
	p := filepath.Join(t.TempDir(), "wren.json")
	os.WriteFile(p, []byte(`{"member":"wren","task":"","at":"2030-01-02T03:04:05Z"}`), 0o644)
	if RestartPending(p) {
		t.Fatal("a marker with no task is pending")
	}
	if _, ok := TakeRestart(p); ok {
		t.Fatal("a marker with no task restarts")
	}
}

// finch S1: pig ends at the end of a run with nothing after it; a retry or a
// queued message waits, the marker stays, the next end ends pig.
func TestEndNowWaitsForBusyRuns(t *testing.T) {
	p := filepath.Join(t.TempDir(), "wren.json")
	if EndNow(p, false) {
		t.Fatal("no marker, yet it ends")
	}
	WriteRestart(p, Restart{Member: "wren", Task: "abc123", At: time.Now()})
	if EndNow(p, true) {
		t.Fatal("a busy run ends with a marker")
	}
	if !RestartPending(p) {
		t.Fatal("waiting removed the marker")
	}
	if !EndNow(p, false) {
		t.Fatal("the next end, not busy, does not end pig")
	}
	if EndNow("", false) {
		t.Fatal("no marker path, yet it ends")
	}
}

// tm86js: a handover leaves the same marker with the flag; a done's has none.
func TestLeaveHandoverFlagsTheMarker(t *testing.T) {
	p := filepath.Join(t.TempDir(), "wren.json")
	board := t.TempDir()
	at := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	env := func(k string) string {
		return map[string]string{RestartEnv: p, BoardEnv: board, "HUG_USER": "wren"}[k]
	}
	if got, err := LeaveHandover(env, board, "abc123", at); err != nil || !got {
		t.Fatalf("LeaveHandover = %v, %v, want true", got, err)
	}
	if r, ok := TakeRestart(p); !ok || !r.Handover || r.Task != "abc123" || r.Member != "wren" {
		t.Fatalf("marker: %+v %v, want a handover marker for abc123", r, ok)
	}
	LeaveRestart(env, board, "abc123", at)
	if r, ok := TakeRestart(p); !ok || r.Handover {
		t.Fatalf("a done's marker: %+v %v, want no handover flag", r, ok)
	}
	// Not under hug team run: nothing.
	if got, _ := LeaveHandover(func(k string) string { return map[string]string{"HUG_USER": "wren"}[k] }, board, "abc123", at); got {
		t.Fatal("a handover outside hug team run left a marker")
	}
	if RestartPending(p) {
		t.Fatal("a marker is pending")
	}
}
