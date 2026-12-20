package piginbox

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// h31csj: at the end of a turn that nothing follows, a member whose task is
// doing and active (no wait, no question, no review) leaves the idle marker;
// hug team run tells the coordinator when it has stood for IdleGrace.
func TestMarkIdleLeavesTheMarkerForAnActiveTask(t *testing.T) {
	p := filepath.Join(t.TempDir(), "team", "idle", "wren.json")
	now := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	rows := []byte(`{"id":"abc123","stage":"waiting","state":"doing"}` + "\n" + `{"id":"def456","stage":"active","state":"doing"}` + "\n")
	if !MarkIdle(p, "wren", false, rows, now) {
		t.Fatal("an active doing task left no marker")
	}
	got, ok := ReadIdle(p)
	if !ok || got.Task != "def456" || got.Member != "wren" || !got.At.Equal(now) {
		t.Fatalf("marker = %+v, %v; want wren, def456 at %s", got, ok, now)
	}
}

func TestMarkIdleSaysNothingWhenTheTaskWaitsOrWorkFollows(t *testing.T) {
	now := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	for name, c := range map[string]struct {
		busy bool
		rows string
	}{
		"waiting": {false, `{"id":"a","stage":"waiting","state":"doing"}`},
		"asked":   {false, `{"id":"a","stage":"asked","state":"doing"}`},
		"review":  {false, `{"id":"a","stage":"review","state":"doing"}`},
		"no task": {false, ``},
		"garbage": {false, `not json`},
		"busy":    {true, `{"id":"a","stage":"active","state":"doing"}`},
	} {
		p := filepath.Join(t.TempDir(), "idle.json")
		if MarkIdle(p, "wren", c.busy, []byte(c.rows), now) {
			t.Errorf("%s: marked idle", name)
		}
		if _, ok := ReadIdle(p); ok {
			t.Errorf("%s: left a marker", name)
		}
	}
}

// A task that went on to wait clears the marker an earlier end left; a busy
// end leaves it for the next end to decide.
func TestMarkIdleClearsWhenTheTaskNowWaits(t *testing.T) {
	p := filepath.Join(t.TempDir(), "idle.json")
	now := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	WriteIdle(p, Idle{Member: "wren", Task: "a", At: now})
	MarkIdle(p, "wren", true, []byte(`{"id":"a","stage":"active","state":"doing"}`), now.Add(time.Minute))
	if _, ok := ReadIdle(p); !ok {
		t.Fatal("a busy end removed the marker")
	}
	MarkIdle(p, "wren", false, []byte(`{"id":"a","stage":"waiting","state":"doing"}`), now.Add(2*time.Minute))
	if _, err := os.Stat(p); err == nil {
		t.Fatal("the marker stands though the task now waits")
	}
}

func TestClearIdleRemovesTheMarker(t *testing.T) {
	p := filepath.Join(t.TempDir(), "idle.json")
	WriteIdle(p, Idle{Member: "wren", Task: "a", At: time.Now()})
	ClearIdle(p)
	if _, ok := ReadIdle(p); ok {
		t.Fatal("marker still there")
	}
	ClearIdle("") // no path: nothing to do, no panic
}
