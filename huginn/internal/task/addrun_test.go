package task

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 03jf9f: AddRun, the pig runs a Liveness counts.
func TestAddRun(t *testing.T) {
	now := time.Now()
	roots := []string{t.TempDir()}
	// The folder exists: inRoots resolves symlinks (macOS /var), which a
	// missing path escapes.
	sub := filepath.Join(roots[0], "sub")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	known := func() *Liveness {
		return &Liveness{Names: map[string]Session{"macaque": {Seen: now}}, Aliases: map[string]string{}}
	}
	t.Run("live run replaces an old closed session of the name", func(t *testing.T) {
		l := known()
		l.Names["finch"] = Session{Seen: now.Add(-10 * 24 * time.Hour), Closed: true}
		l.AddRun("finch", sub, roots, now)
		if gone, ok := l.Gone("finch", now); gone || !ok {
			t.Fatalf("gone=%v known=%v", gone, ok)
		}
	})
	t.Run("no name is no session", func(t *testing.T) {
		l := known()
		l.AddRun("", sub, roots, now)
		l.AddRun("  ", sub, roots, now)
		if _, ok := l.Names[""]; ok || len(l.Names) != 1 {
			t.Fatalf("%v", l.Names)
		}
	})
	t.Run("name is trimmed and lower case", func(t *testing.T) {
		l := known()
		l.AddRun(" Finch ", sub, roots, now)
		if _, ok := l.Names["finch"]; !ok {
			t.Fatalf("%v", l.Names)
		}
	})
	t.Run("a run with no folder counts in no repository", func(t *testing.T) {
		l := known()
		l.AddRun("wren", "", roots, now)
		if _, ok := l.Names["wren"]; ok {
			t.Fatalf("%v", l.Names)
		}
	})
	t.Run("another repository's run does not count", func(t *testing.T) {
		l := known()
		l.AddRun("wren", t.TempDir(), roots, now)
		if _, ok := l.Names["wren"]; ok {
			t.Fatalf("%v", l.Names)
		}
	})
	t.Run("no session list read stays silent", func(t *testing.T) {
		var nilL *Liveness
		nilL.AddRun("finch", sub, roots, now)
		empty := &Liveness{Names: map[string]Session{}, Aliases: map[string]string{}}
		empty.AddRun("finch", sub, roots, now)
		if len(empty.Names) != 0 || empty.Known() {
			t.Fatalf("%v", empty.Names)
		}
	})
}

// ztqsn7: Known is a liveness source read, not a non-empty name map.
func TestLivenessKnown(t *testing.T) {
	var nilL *Liveness
	if nilL.Known() {
		t.Error("nil is known")
	}
	if (&Liveness{Names: map[string]Session{}}).Known() {
		t.Error("an empty jcode list and no pig runs is known")
	}
	if !(&Liveness{Names: map[string]Session{"macaque": {}}}).Known() {
		t.Error("a jcode list with a session is not known")
	}
	l := &Liveness{PigRead: true}
	if !l.Known() {
		t.Error("a pig run list read is not known")
	}
	now := time.Now()
	root := t.TempDir()
	l.AddRun("finch", root, []string{root}, now)
	if gone, ok := l.Gone("finch", now); gone || !ok {
		t.Errorf("finch with a live run: gone=%v known=%v", gone, ok)
	}
	if _, ok := l.Gone("heron", now); ok {
		t.Error("heron, with no run, is known to the list")
	}
}
