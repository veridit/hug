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

// ayvw9p: e in the TUI opens the reader's draft of the task, not the task
// file; when the editor closes the draft is saved and committed as hug task
// edit --save does, and nothing is left behind.
func TestTUIEditOpensTheDraftSavesAndCommits(t *testing.T) {
	a, one, _ := costBoard(t)
	a.Env["HUG_USER"] = "tester"
	useEditor(t, a, "First", "First, edited")
	board := filepath.Join(a.Cwd, TaskDir)
	draft := filepath.Join(a.Cwd, ".hug", "drafts", "tester", one+".md")
	tuiEdit(t, a, one, func() bool {
		return strings.Contains(git(t, board, "log", "-1", "--format=%s"), "hug task edit") && git(t, board, "--no-optional-locks", "status", "--porcelain") == ""
	})
	if file := heldByFile(t, a, one); !strings.Contains(file, `title: "First, edited"`) {
		t.Fatalf("the edit made in the draft is not in the task file:\n%s", file)
	}
	if _, err := os.Stat(draft); err == nil {
		t.Fatalf("the saved draft %s is left behind", draft)
	}
}
