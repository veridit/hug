package tui

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/editor"
)

// editorExec is the one way hug runs the user's editor (vj1wrm): on the real
// terminal for stdin and stdout, with the editor's stderr kept to its last
// line so a failure can say why (capture_unix.go: a pty, so stderr stays a
// terminal). It is a tea.ExecCommand.
type editorExec struct {
	cmd   *exec.Cmd
	words []string // the editor command as typed, without the files
	files []string
	noun  string // "task file", "file", "task files"
	// changed: after Run, a file's bytes differ from before; known: every
	// file could be compared (a folder cannot).
	changed, known bool
	errOut         io.Writer
}

// newEditorExec builds the editor command on files; noun names them in the
// failure message.
func newEditorExec(noun string, files ...string) *editorExec {
	args := editor.Command()
	cmd := exec.Command(args[0], append(append([]string(nil), args[1:]...), files...)...)
	return &editorExec{cmd: cmd, words: args, files: files, noun: noun, errOut: os.Stderr}
}

// teaCmd runs the editor and brings its result back as the message done
// makes from it: nil error, or an *editorError. changed says whether the
// files differ after a failure, so the caller may treat the edit as made.
func (e *editorExec) teaCmd(done func(err error, changed bool) tea.Msg) tea.Cmd {
	return tea.Exec(e, func(err error) tea.Msg { return done(err, e.changed) })
}

// SetStdin and SetStdout are given what the program reads and writes. When
// the program reads the terminal itself (its input has a file descriptor:
// the answer reader, the key translator) the editor gets the terminal, not a
// pipe bubbletea would fill from that reader; a program with another input
// (a pipe in a test) hands it on as bubbletea does.
func (e *editorExec) SetStdin(r io.Reader) {
	if e.cmd.Stdin != nil {
		return // the caller chose (the box: always the terminal itself)
	}
	if _, ok := r.(interface{ Fd() uintptr }); ok {
		e.cmd.Stdin = os.Stdin
		return
	}
	e.cmd.Stdin = r
}

func (e *editorExec) SetStdout(w io.Writer) { e.cmd.Stdout = w }

// SetStderr: the editor's stderr is run's own (a pty, copied to w).
func (e *editorExec) SetStderr(w io.Writer) { e.errOut = w }

// Run is the editor, from start to the program's exit. The terminal is
// the real one: bubbletea would copy its reader into a pipe, which an editor
// cannot use.
func (e *editorExec) Run() error {
	if e.cmd.Stdin == nil {
		e.cmd.Stdin = os.Stdin
	}
	if e.cmd.Stdout == nil {
		e.cmd.Stdout = os.Stdout
	}
	before := e.snapshot()
	last, err := runCapturingStderr(e.cmd, e.errOut)
	after := e.snapshot()
	e.changed, e.known = false, before != nil && after != nil
	if e.known {
		for i := range before {
			if !bytes.Equal(before[i], after[i]) {
				e.changed = true
			}
		}
	}
	if err == nil {
		return nil
	}
	return &editorError{words: e.words, last: last, err: err, noun: e.noun, changed: e.changed, known: e.known}
}

// snapshot is each file's bytes; nil when one cannot be read (a folder).
func (e *editorExec) snapshot() [][]byte {
	out := make([][]byte, len(e.files))
	for i, f := range e.files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil
		}
		out[i] = b
	}
	return out
}

// editorError is a failed editor: the command, the last line it printed on
// stderr, how it ended, and what became of the file.
type editorError struct {
	words   []string
	last    string
	err     error
	noun    string
	changed bool
	known   bool
}

func (e *editorError) Unwrap() error { return e.err }

func (e *editorError) how() string {
	var x *exec.ExitError
	if errors.As(e.err, &x) {
		if x.ExitCode() < 0 {
			return x.String() // "signal: killed": there is no exit code
		}
		return fmt.Sprintf("exit %d", x.ExitCode())
	}
	return e.err.Error()
}

// Error is the one line: "subl --wait failed: LAST (exit 1)".
func (e *editorError) Error() string {
	cmd := strings.Join(e.words, " ")
	var x *exec.ExitError
	if !errors.As(e.err, &x) {
		return cmd + " could not be run: " + e.err.Error()
	}
	if e.last == "" {
		return cmd + " failed (" + e.how() + ")"
	}
	return cmd + " failed: " + e.last + " (" + e.how() + ")"
}

// footerRoom is what the message line has left of the width: the page's rule
// puts "↓── • " before it and a rule after.
const footerRoom = 9

// Message is what the footer shows: the line, and under it the fix: line
// that says what became of the file and what to try. Each fits width: when
// the line is too long the exit code goes first (the text is what matters),
// then the end of the text.
func (e *editorError) Message(width int) string {
	cmd := strings.Join(e.words, " ")
	state := e.noun + " unchanged"
	switch {
	case !e.known:
		state = "check the " + e.noun + " with hug task show"
	case e.changed:
		state = e.noun + " changed and kept"
	}
	fix := "fix: " + state + "; EDITOR=vi hug tui (or try " + cmd + " in a terminal)"
	first := e.Error()
	if width > 0 {
		if ansi.StringWidth(first) > width-footerRoom {
			if short := e.line(); short != "" {
				first = short
			}
		}
		first = ansi.Truncate(first, width-footerRoom, "…")
		fix = ansi.Truncate(fix, width-2, "…")
	}
	return first + "\n" + fix
}

// line is Error without the exit code ("" when there is nothing to leave out).
func (e *editorError) line() string {
	var x *exec.ExitError
	if e.last == "" || !errors.As(e.err, &x) {
		return ""
	}
	return strings.Join(e.words, " ") + " failed: " + e.last
}

// lastErrLine is the last non-empty line of what an editor printed, without
// escape codes, at most 200 bytes.
func lastErrLine(b []byte) string {
	s := ansi.Strip(string(b))
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if l == "" {
			continue
		}
		if len(l) > 200 {
			l = l[:200]
			for len(l) > 0 && l[len(l)-1] >= 0x80 && l[len(l)-1] < 0xC0 {
				l = l[:len(l)-1]
			}
		}
		return l
	}
	return ""
}

// tailKeep keeps the last tailMax bytes written to it.
const tailMax = 4096

type tailBuf struct{ b []byte }

func (t *tailBuf) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > tailMax {
		t.b = append([]byte(nil), t.b[len(t.b)-tailMax:]...)
	}
	return len(p), nil
}
