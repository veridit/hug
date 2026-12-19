package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// tuiEdit runs hug tui, presses e on the first task and lets the editor
// (useEditor) change the file; it returns when done reports true, then quits.
func tuiEdit(t *testing.T, a *App, id string, done func() bool) {
	t.Helper()
	ran := filepath.Join(t.TempDir(), "ran")
	a.Env[editLog] = ran
	// The TUI starts the editor from the process's environment, not a's:
	// give it what useEditor set.
	for _, k := range []string{"VISUAL", editFrom, editTo, editLog} {
		t.Setenv(k, a.Env[k])
	}
	in, w := io.Pipe()
	finished := make(chan error, 1)
	errb := &bytes.Buffer{}
	go func() {
		c := &App{Cwd: a.Cwd, In: in, Out: &bytes.Buffer{}, Err: errb, Env: a.Env}
		_, e := c.Execute(context.Background(), []string{"tui"})
		finished <- e
	}()
	// As the other hug tui tests: the board is up before the first key.
	time.Sleep(300 * time.Millisecond)
	for _, k := range []string{"vl", "e", "\r"} {
		if _, e := w.Write([]byte(k)); e != nil {
			t.Fatalf("key %q: %v", k, e)
		}
	}
	deadline := time.Now().Add(60 * time.Second)
	wait := func(what string, ok func() bool) {
		t.Helper()
		for !ok() {
			if time.Now().After(deadline) {
				t.Logf("DIAG status %q log %q file:\n%s", git(t, filepath.Join(a.Cwd, TaskDir), "--no-optional-locks", "status", "--porcelain"), git(t, filepath.Join(a.Cwd, TaskDir), "log", "--oneline", "-4"), heldByFile(t, a, id))
				t.Fatalf("%s never happened; stderr %q", what, errb.String())
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	wait("the editor", func() bool { _, err := os.Stat(ran); return err == nil })
	// The editor's stdin is the pipe: hug waits for a read of it to fail
	// before it sees the editor exit, and that read fails on a write the
	// exited editor cannot take. One byte no key is bound to, until it has.
	wait("the edit's result", func() bool {
		if done() {
			return true
		}
		if _, e := w.Write([]byte("\x00")); e != nil {
			t.Fatal(e)
		}
		return done()
	})
	if _, e := w.Write([]byte("q")); e != nil {
		t.Fatal(e)
	}
	select {
	case e := <-finished:
		if e != nil {
			t.Fatalf("tui: %v", e)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("the TUI did not quit")
	}
	w.Close()
}

// zknz8h round 3 (finch): e in the TUI makes the reader a doing assignee and
// back; held_by records it, in the edit's commit, as hug task edit does.
func TestTUIEditRecordsHolderInTheEditsCommit(t *testing.T) {
	a, one, _ := costBoard(t)
	editAs(t, a, one, editDoingTester[:2]...) // doing, no assignee yet
	a.Env["HUG_USER"] = "tester"
	useEditor(t, a, "assignee: []", `assignee: ["tester"]`)
	board := filepath.Join(a.Cwd, TaskDir)
	tuiEdit(t, a, one, func() bool {
		return len(heldByLines(heldByFile(t, a, one), "held_by")) > 0 && git(t, board, "--no-optional-locks", "status", "--porcelain") == ""
	})
	if st := git(t, board, "status", "--porcelain"); st != "" {
		t.Fatalf("the task checkout is not clean after e:\n%s", st)
	}
	if log := git(t, board, "log", "-1", "-p", "--format=%s"); !strings.Contains(log, "held_by") {
		t.Fatalf("held_by is not in the last commit:\n%s", log)
	}
}

// e changing a budget line as a holder is refused and the file restored.
func TestTUIEditRefusedForHolderRestoresFile(t *testing.T) {
	a, one, _ := costBoard(t)
	editAs(t, a, one, editDoingTester...)
	before := heldByFile(t, a, one)
	a.Env["HUG_USER"] = "tester"
	useEditor(t, a, "state: doing", "state: doing\nbudget: 500")
	// The file is back to what it was when the refusal has put it there (the
	// editor's change is made before it is logged and done is asked).
	tuiEdit(t, a, one, func() bool { return heldByFile(t, a, one) == before })
	if st := git(t, filepath.Join(a.Cwd, TaskDir), "status", "--porcelain"); st != "" {
		t.Fatalf("the task checkout is not clean after the refusal:\n%s", st)
	}
}
