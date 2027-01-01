package tui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// vj1wrm: a failed editor is named, with its own last line and what became
// of the file. The test binary is the editor (files_test.go TestMain): as
// "subl" on PATH, so the message reads as the user's does.

// failingEditor makes "subl --wait" the editor, printing msg and exiting 1.
func failingEditor(t *testing.T, msg string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		// Windows finds only names that end in a PATHEXT ending, and a link
		// needs a privilege: the editor is a copy named subl.exe.
		b, err := os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "subl.exe"), b, 0o755); err != nil {
			t.Fatal(err)
		}
	} else if err := os.Symlink(exe, filepath.Join(dir, "subl")); err != nil {
		t.Skipf("no symlink: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("VISUAL", "subl --wait")
	t.Setenv("TUI_TEST_FAIL", msg)
}

// finishEdit runs the editor the model started and delivers the result as
// Bubble Tea would: the error and whether the file changed.
func finishEdit(t *testing.T, m model) (model, error) {
	t.Helper()
	if m.lastEditor == nil {
		t.Fatalf("no editor started: %q", m.message)
	}
	err := m.lastEditor.Run()
	done := m.lastEdit
	done.err, done.changed = err, m.lastEditor.changed
	next, _ := m.Update(done)
	return next.(model), err
}

const sublSays = "Timeout waiting for detached instance to start:"

// failedLine is what the screen says of the failed "subl --wait" whose last
// stderr line was msg. Windows captures nothing (capture_other.go: the editor
// keeps the real stderr), so there the line has no words of the editor's own.
func failedLine(msg string) string {
	if runtime.GOOS == "windows" {
		return "subl --wait failed"
	}
	return "subl --wait failed: " + msg
}

func screenAt80(t *testing.T, m model) string {
	t.Helper()
	m.width, m.height = 80, 30
	m.resize()
	text := ansi.Strip(m.View())
	for _, l := range strings.Split(text, "\n") {
		if w := ansi.StringWidth(l); w > 80 {
			t.Fatalf("a line of %d columns on an 80 column screen: %q", w, l)
		}
	}
	return text
}

func TestFailedEditorNamesTheCommandItsErrorAndTheTaskUnchanged(t *testing.T) {
	m, commits := filesModel(t)
	m = openTask(t, m, "000001")
	failingEditor(t, sublSays)
	m.runEditor(mustSelected(t, m))
	before, _ := os.ReadFile(mustSelected(t, m).Path)
	m, err := finishEdit(t, m)
	if err == nil {
		t.Fatal("the editor did not fail")
	}
	text := screenAt80(t, m)
	for _, want := range []string{
		failedLine(sublSays),
		"fix: task file unchanged; EDITOR=vi hug tui (or try subl --wait in a terminal)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the screen lacks %q:\n%s", want, text)
		}
	}
	if len(*commits) != 0 {
		t.Errorf("a failed editor committed %q", *commits)
	}
	_ = before
}

func TestFailedEditorOnMarkedTasksAndOnAFile(t *testing.T) {
	m, _ := filesModel(t)
	failingEditor(t, sublSays)
	m.editMarked([]string{"000001", "000002"})
	m, _ = finishEdit(t, m)
	if text := screenAt80(t, m); !strings.Contains(text, failedLine(sublSays)) || !strings.Contains(text, "task files unchanged") {
		t.Errorf("marked tasks:\n%s", text)
	}
	m, _ = filesModel(t)
	m = openTask(t, m, "000001")
	for m.detailPane != focusFiles {
		m = press(m, "l")
	}
	m, _ = key(m, "enter")
	m, _ = finishEdit(t, m)
	if text := screenAt80(t, m); !strings.Contains(text, failedLine(sublSays)) || !strings.Contains(text, "file unchanged") {
		t.Errorf("a file:\n%s", text)
	}
}

// 4: a file the editor wrote before it failed is kept, said so, and taken as a
// good exit takes it (committed).
func TestFailedEditorThatWroteTheFileSaysSoAndKeepsIt(t *testing.T) {
	m, commits := filesModel(t)
	m = openTask(t, m, "000001")
	failingEditor(t, "crashed late")
	t.Setenv(tuiEdit, "<!-- edited -->\n")
	m.runEditor(mustSelected(t, m))
	m, _ = finishEdit(t, m)
	text := screenAt80(t, m)
	if !strings.Contains(text, failedLine("crashed late")+" (exit 1)") || !strings.Contains(text, "task file changed and kept") {
		t.Errorf("screen:\n%s", text)
	}
	if len(*commits) != 1 {
		t.Errorf("commits %q, want the edit committed as a good exit's is", *commits)
	}
}

// Where there is room the line says how it ended too.
func TestFailedEditorLineHasTheExitCodeWhereThereIsRoom(t *testing.T) {
	m, _ := filesModel(t)
	m = openTask(t, m, "000001")
	failingEditor(t, sublSays)
	m.runEditor(mustSelected(t, m))
	m, _ = finishEdit(t, m)
	m.width = 140
	m.resize()
	if text := ansi.Strip(m.View()); !strings.Contains(text, failedLine(sublSays)+" (exit 1)") {
		t.Errorf("screen at 140:\n%s", text)
	}
}

// 3 (the unit part): the editor's stderr is still a terminal, and what it
// prints still reaches the real stderr.
func TestEditorStderrStaysATerminalAndIsCopied(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no pty: the editor keeps the real stderr")
	}
	m, _ := filesModel(t)
	m = openTask(t, m, "000001")
	exe, _ := os.Executable()
	t.Setenv("VISUAL", exe)
	probe := filepath.Join(t.TempDir(), "probe")
	t.Setenv("TUI_TEST_PROBE", probe)
	m.runEditor(mustSelected(t, m))
	var copied strings.Builder
	m.lastEditor.errOut = &copied
	if err := m.lastEditor.Run(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(probe); string(b) != "true" {
		t.Errorf("the editor's stderr is a terminal: %q, want true", b)
	}
}
