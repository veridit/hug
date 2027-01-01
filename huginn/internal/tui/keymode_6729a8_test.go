package tui

import (
	"bufio"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// 6729a8 checks 2 and 3: Shift-Enter (ESC[13;2u, asked of the terminal with
// kitty flag 1 while a box is open) starts a new line and never sends; the
// mode is given back on every way out.

func TestTranslateCSIu6729a8(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		seq  string
		want string // the bytes a terminal without the mode sends; "" when dropped
	}{
		{"\x1b[13;2u", "\x1b\r"}, // Shift-Enter: a new line (Alt-Enter's bytes)
		{"\x1b[13;3u", "\x1b\r"},
		{"\x1b[13;5u", "\x1b\r"},
		{"\x1b[13;66u", "\x1b\r"},  // Shift with Caps Lock (64)
		{"\x1b[13;130u", "\x1b\r"}, // Shift with Num Lock (128)
		{"\x1b[13u", "\r"},
		{"\x1b[27u", "\x1b"},
		{"\x1b[27;129u", "\x1b"}, // Esc with Num Lock on
		{"\x1b[27;65u", "\x1b"},  // Esc with Caps Lock on
		{"\x1b[27;193u", "\x1b"}, // both
		{"\x1b[99;5u", "\x03"},
		{"\x1b[99;69u", "\x03"},  // Caps Lock
		{"\x1b[99;133u", "\x03"}, // Num Lock
		{"\x1b[106;5u", "\n"},
		{"\x1b[120;3u", "\x1bx"},
		{"\x1b[120;2u", "X"},
		{"\x1b[233;3u", "\x1b\u00e9"},
		{"\x1b[9;2u", "\x1b[Z"},
		{"\x1b[127;3u", "\x1b\x7f"},
		{"\x1b[97;9u", ""},      // super
		{"\x1b[57441;2u", ""},   // a modifier key alone (private use)
		{"\x1b[13;2:3u", ""},    // a release
		{"\x1b[99;5;x", ""},     // not a CSI u
		{"\x1b[99;0u", ""},      // modifier field below 1
		{"\x1b[1114112;1u", ""}, // past Unicode
		{"\x1b[7;5u", ""},       // a control code with ctrl
	} {
		if got := string(translateCSIu([]byte(c.seq))); got != c.want {
			t.Errorf("%q: got %q, want %q", c.seq, got, c.want)
		}
	}
}

// translateInput rewrites in place and never grows, text around it stays.
func TestTranslateInputKeepsTheTextAround6729a8(t *testing.T) {
	t.Parallel()
	in := []byte("å[ø\x1b[13;2u{æ\x1b[57441;2u\x1b[A\x1b[27;129u!")
	n := translateInput(in)
	if got, want := string(in[:n]), "å[ø\x1b\r{æ\x1b[A\x1b!"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// keyRecorder is the program's output, each write told on wrote.
type keyRecorder struct {
	mu    sync.Mutex
	out   strings.Builder
	wrote chan struct{}
}

func (r *keyRecorder) Write(p []byte) (int, error) {
	r.mu.Lock()
	r.out.Write(p)
	r.mu.Unlock()
	select {
	case r.wrote <- struct{}{}:
	default:
	}
	return len(p), nil
}

func (r *keyRecorder) text() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.out.String()
}

// boxRun runs a real tea.Program on a board: each step is bytes written to
// its input, the last one ends the program (Ctrl-C). It returns the final
// model and what the program wrote.
func boxRun(t *testing.T, steps []string) (model, string) {
	t.Helper()
	return boxRunWith(t, steps, tea.WithoutRenderer())
}

// boxRunWith is boxRun with the program options opt (the renderer or not).
func boxRunWith(t *testing.T, steps []string, opt tea.ProgramOption) (model, string) {
	t.Helper()
	return boxRunHook(t, steps, opt, nil)
}

// chunkInput is the program's input as a test writes it: every write is one
// read, and a write never blocks (a program that has ended, or is slow to
// start reading after an editor, cannot hold the test).
type chunkInput struct{ ch chan []byte }

func newChunkInput() (*chunkInput, *chunkInput) {
	c := &chunkInput{ch: make(chan []byte, 256)}
	return c, c
}

func (c *chunkInput) write(s string) { c.ch <- []byte(s) }

func (c *chunkInput) Read(p []byte) (int, error) {
	b := <-c.ch
	return copy(p, b), nil
}

// boxProg is the running program a hook may drive. Every wait on it ends
// with the program's end, never on a clock.
type boxProg struct {
	p      *tea.Program
	cancel func()
	rec    *keyRecorder
	edited chan struct{} // closed when the editor's result reached the program
	mark   chan struct{} // closed when a settleMsg reached the program
	ended  chan struct{} // closed when Run returned
	once   sync.Once
}

type settleMsg struct{}

// waitEdited blocks until the editor's message is in the program.
func (b *boxProg) waitEdited() {
	select {
	case <-b.edited:
	case <-b.ended:
	}
}

// settle blocks until the program has handled every message it had: a
// message sent now is filtered only after the Update of those before it.
func (b *boxProg) settle() {
	b.p.Send(settleMsg{})
	select {
	case <-b.mark:
	case <-b.ended:
	}
}

// boxRunHook is boxRunWith calling after(i, prog) once step i is written.
func boxRunHook(t *testing.T, steps []string, opt tea.ProgramOption, after func(i int, b *boxProg)) (model, string) {
	t.Helper()
	m := stageBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 80, 30
	m.resize()
	m.setView("list")
	m.clamp()
	m = selectRow(t, m, "ffffff")
	rec := &keyRecorder{wrote: make(chan struct{}, 1)}
	m.keys = newKeyMode(rec)
	pr, pw := newChunkInput()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := &boxProg{cancel: cancel, rec: rec, edited: make(chan struct{}), mark: make(chan struct{}), ended: make(chan struct{})}
	filter := func(mm tea.Model, msg tea.Msg) tea.Msg {
		switch msg.(type) {
		case boxEditedMsg:
			b.once.Do(func() { close(b.edited) })
		case settleMsg:
			close(b.mark)
		}
		return m.keys.filter(nil)(mm, msg)
	}
	b.p = tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(&csiuReader{r: pr, keys: m.keys}), tea.WithOutput(rec), opt, tea.WithFilter(filter))
	done := make(chan model, 1)
	go func() {
		final, _ := b.p.Run()
		m.keys.set(false) // as runOnce does, for a killed program
		close(b.ended)
		fm, _ := final.(model)
		done <- fm
	}()
	for i, s := range steps {
		pw.write(s)
		if after != nil {
			after(i, b)
		}
	}
	final := <-done
	return final, rec.text()
}

func requestTexts(t *testing.T, m model) []string {
	t.Helper()
	var out []string
	for _, r := range mustSelected(t, m).Requests {
		out = append(out, r.Text)
	}
	return out
}

func TestShiftEnterIsANewLineAndNeverSends6729a8(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	// r opens the box (the mode is pushed); two lines with Shift-Enter and
	// with Alt-Enter between; Enter sends (the mode is given back); q quits.
	final, out := boxRun(t,
		[]string{"r", "one", "\x1b[13;2u", "two", "\x1b[13;130u", "three", "\r", "\x03"})
	if got := requestTexts(t, final); len(got) != 1 || got[0] != "one\ntwo\nthree" {
		t.Errorf("stored %q, want one request \"one\\ntwo\\nthree\"", got)
	}
	if out != kittyPush+kittyPop {
		t.Errorf("the terminal was told %q, want one push then one pop", out)
	}
}

func TestPlainTextArrivesAsTyped6729a8(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	// å ø æ, right-Option characters, an unknown sequence (dropped, never
	// typed) and a bracketed paste of several lines.
	typed := "å ø æ [ { ] } | \\ @"
	if runtime.GOOS == "windows" {
		// There bubbletea reads the console's events, and only a non-console
		// input goes through localereader, which decodes byte by byte with the
		// system code page (bubbletea key_windows.go): å ø æ arrive as Ã¥ Ã¸ Ã¦.
		// translateInput's byte test keeps them on every OS.
		typed = "[ { ] } | \\ @"
	}
	final, _ := boxRun(t,
		[]string{"r", typed, "\x1b[57441;2u", "\x1b[200~p1\np2\np3\x1b[201~", "\r", "\x03"})
	want := typed + "p1\np2\np3"
	if got := requestTexts(t, final); len(got) != 1 || got[0] != want {
		t.Errorf("stored %q, want %q", got, want)
	}
}

func TestKeyModeIsGivenBack6729a8(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, c := range []struct {
		name  string
		steps []string
	}{
		{"Esc", []string{"r", "half", "\x1b", "\x03"}},
		{"Esc as CSI u with Num Lock", []string{"r", "half", "\x1b[27;129u", "\x03"}},
		{"quit with the box open", []string{"r", "half", "\x1b[99;5u", "\x03"}},
	} {
		final, out := boxRun(t, c.steps)
		if out != kittyPush+kittyPop {
			t.Errorf("%s: the terminal was told %q, want one push then one pop", c.name, out)
		}
		if got := requestTexts(t, final); len(got) != 0 {
			t.Errorf("%s: a request was stored: %q", c.name, got)
		}
	}
}

func TestKeyModeIsGivenBackOnPanic6729a8(t *testing.T) {
	t.Parallel()
	rec := &keyRecorder{wrote: make(chan struct{}, 1)}
	m := model{keys: newKeyMode(rec)} // a model never built: a window size panics
	m.keys.set(true)
	defer func() {
		if recover() == nil {
			t.Error("the panic was swallowed")
		}
		if got := rec.text(); got != kittyPush+kittyPop {
			t.Errorf("the terminal was told %q, want a push then a pop", got)
		}
	}()
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
}

// The mode is given back when the quit is announced, before bubbletea
// leaves the alternate screen (the protocol keeps a stack per screen); the
// pop after Run only covers a killed program.
func TestQuitGivesTheKeyModeBackFirst6729a8(t *testing.T) {
	t.Parallel()
	rec := &keyRecorder{wrote: make(chan struct{}, 1)}
	k := newKeyMode(rec)
	k.set(true)
	if msg := k.filter(nil)(nil, tea.QuitMsg{}); msg == nil {
		t.Error("the filter swallowed the quit")
	}
	if got := rec.text(); got != kittyPush+kittyPop {
		t.Errorf("the terminal was told %q on the quit, want a push then a pop", got)
	}
}

// The protocol keeps one key-mode stack per screen: the mode is pushed after
// the alternate screen is entered and popped before it is left, on a quit
// with the box open, as in the output the terminal gets.
func TestKeyModeStaysInsideTheAlternateScreen6729a8(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	_, out := boxRunWith(t, []string{"r", "half", "\x03"}, tea.WithAltScreen())
	enter, leave := strings.Index(out, "\x1b[?1049h"), strings.LastIndex(out, "\x1b[?1049l")
	push, pop := strings.Index(out, kittyPush), strings.LastIndex(out, kittyPop)
	if enter < 0 || leave < 0 || push < 0 || pop < 0 {
		t.Fatalf("the output lacks a screen switch or a mode change: %q", out)
	}
	if !(enter < push && push < pop && pop < leave) {
		t.Errorf("order wrong: enter %d, push %d, pop %d, leave %d in %q", enter, push, pop, leave, out)
	}
	if strings.Count(out, kittyPush) != 1 || strings.Count(out, kittyPop) != 1 {
		t.Errorf("want one push and one pop in %q", out)
	}
}

// 6729a8 check 5 and check 3 (the editor): Ctrl-X opens the text so far in
// the editor; the keyboard mode is given back before the editor starts (the
// editor is held open here until the test has looked), asked for again when
// the box is back, and the edited text is in the box, unsent.
func TestEditorTakesTheBoxTextAndBringsItBackUnsent6729a8(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the editor here is a sh script held open by fifos")
	}
	t.Setenv("NO_COLOR", "1")
	dir := t.TempDir()
	started, release, seen := filepath.Join(dir, "started"), filepath.Join(dir, "release"), filepath.Join(dir, "seen")
	// Both fifos are opened read-write here, which never blocks, and stay
	// open until the test ends: a line written is kept for the script's
	// read, whenever it comes, and a script left over is freed by cleanup.
	var fifos []*os.File
	for _, f := range []string{started, release} {
		if err := exec.Command("mkfifo", f).Run(); err != nil {
			t.Skip("no mkfifo: " + err.Error())
		}
		h, err := os.OpenFile(f, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		fifos = append(fifos, h)
	}
	startedF, releaseF := fifos[0], fifos[1]
	t.Cleanup(func() {
		_, _ = releaseF.WriteString("end\n") // frees a script still waiting
		for _, h := range fifos {
			_ = h.Close()
		}
	})
	script := filepath.Join(dir, "editor.sh")
	body := "#!/bin/sh\ncat \"$1\" > '" + seen + "'\necho started > '" + started + "'\nread line < '" + release + "'\nprintf 'one\\n- two\\n- **three**\\n' > \"$1\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", script)
	t.Setenv("EDITOR", "")
	// A failure bound, never waited for: a step that never comes (the editor
	// or its fifo, the program's end) stood still for 19 minutes once.
	wd := time.AfterFunc(time.Minute, func() {
		panic("TestEditorTakesTheBoxTextAndBringsItBackUnsent6729a8: no end after a minute: a step waits (the editor start, its release, or the program's end)")
	})
	defer wd.Stop()
	final, out := boxRunHook(t, []string{"r", "typed so far", "\x18"}, tea.WithoutRenderer(), func(i int, b *boxProg) {
		if i != 2 {
			return
		}
		line, err := bufio.NewReader(startedF).ReadString('\n') // the editor is running
		if err != nil || strings.TrimSpace(line) != "started" {
			t.Errorf("the editor did not start: %q %v", line, err)
		}
		if got := b.rec.text(); got != kittyPush+kittyPop {
			t.Errorf("while the editor runs the terminal was told %q, want the mode given back (push, pop)", got)
		}
		if _, err := releaseF.WriteString("go\n"); err != nil {
			t.Error(err)
		}
		b.waitEdited()
		b.settle()
		b.cancel() // the pipe cannot be read again after the editor, so the program is ended, not typed at
	})
	if b, _ := os.ReadFile(seen); strings.TrimSpace(string(b)) != "typed so far" {
		t.Errorf("the editor was given %q, want the text so far", b)
	}
	// Back in the box the mode was asked for again (and given back once the
	// program ended); the text was not sent by the editor closing.
	if out != kittyPush+kittyPop+kittyPush+kittyPop {
		t.Errorf("the terminal was told %q, want push, pop, push, pop", out)
	}
	if final.prompt != requestPrompt || final.answerBox.Value() != "one\n- two\n- **three**" {
		t.Errorf("box %q holds %q, want the edited text, still open", final.prompt, final.answerBox.Value())
	}
	if got := requestTexts(t, final); len(got) != 0 {
		t.Errorf("the editor closing sent %q", got)
	}
}

// A hug that starts (or reloads into itself) with a box open asks for the
// mode on its first message; none is asked while another program has the
// terminal.
func TestKeyModeIsAskedForAgainWhenTheBoxIsThere6729a8(t *testing.T) {
	rec := &keyRecorder{wrote: make(chan struct{}, 1)}
	m := stageBoard(t)
	m.keys = newKeyMode(rec)
	m.prompt = requestPrompt
	m.keyHeld = true
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	if got := rec.text(); got != "" {
		t.Errorf("another program has the terminal, yet the terminal was told %q", got)
	}
	m = next.(model)
	m.keyHeld = false
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	if got := rec.text(); got != kittyPush {
		t.Errorf("the terminal was told %q, want the push", got)
	}
	_ = next
}

// 6729a8 check 5: F1 in the open box names the editor key and the new line.
func TestHelpInTheBoxNamesTheEditorKey6729a8(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 100, 40
	m.resize()
	m.setView("list")
	m.clamp()
	m = selectRow(t, m, "ffffff")
	m = press(m, "r")
	m = press(m, "f1")
	screen := ansi.Strip(m.View())
	for _, want := range []string{"ctrl-x", "go on in the editor", "Shift-Enter too"} {
		if !strings.Contains(screen, want) {
			t.Errorf("F1 in the box lacks %q:\n%s", want, screen)
		}
	}
}

// crab's review, point 1: with flag 1 on, a key without text comes with the
// lock bits (64, 128) in its modifier field, which bubbletea does not know:
// they are taken off, the field with them when nothing is left.
func TestLockBitsAreTakenOffKeysWithoutText6729a8(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ in, want string }{
		{"\x1b[1;65D", "\x1b[D"},    // Left, Caps Lock
		{"\x1b[1;129C", "\x1b[C"},   // Right, Num Lock
		{"\x1b[1;193A", "\x1b[A"},   // both
		{"\x1b[1;65H", "\x1b[H"},    // Home
		{"\x1b[1;65F", "\x1b[F"},    // End
		{"\x1b[1;65P", "\x1bOP"},    // F1
		{"\x1b[1;129S", "\x1bOS"},   // F4
		{"\x1b[3;65~", "\x1b[3~"},   // Delete
		{"\x1b[5;129~", "\x1b[5~"},  // Page Up
		{"\x1b[1;67D", "\x1b[1;3D"}, // Alt-Left with Caps Lock: Alt stays
		{"\x1b[3;69~", "\x1b[3;5~"},
		{"\x1b[1;3D", "\x1b[1;3D"}, // no lock bit: untouched
		{"\x1b[3~", "\x1b[3~"},
		{"\x1b[1;5P", "\x1b[1;5P"},
		{"\x1b[15;65~", "\x1b[15~"}, // F5
	} {
		b := []byte(c.in)
		if got := string(b[:translateInput(b)]); got != c.want {
			t.Errorf("%q: got %q, want %q", c.in, got, c.want)
		}
	}
}

func TestArrowWithCapsLockMovesTheCursorInTheBox6729a8(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	final, _ := boxRun(t, []string{"r", "abc", "\x1b[1;65D", "\x1b[1;129D", "X", "\r", "\x03"})
	if got := requestTexts(t, final); len(got) != 1 || got[0] != "aXbc" {
		t.Errorf("stored %q, want \"aXbc\" (Left twice with Caps and Num Lock, then X)", got)
	}
}

// Point 2: a failed editor's file is kept when it holds what he wrote.
func TestFailedEditorKeepsWhatItWrote6729a8(t *testing.T) {
	box := func() model {
		m := stageBoard(t)
		m.prompt = requestPrompt
		m.answerBox.SetValue("old text")
		return m
	}
	write := func(text string) string {
		p := filepath.Join(t.TempDir(), "hug-box.md")
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	fail := errors.New("exit status 1")

	p := write("old text\nwhat he typed\n")
	m := box().boxEdited(boxEditedMsg{path: p, given: "old text\n", err: fail})
	if _, err := os.Stat(p); err != nil {
		t.Errorf("the file with his text was removed: %v", err)
	}
	if m.boxKept != p || m.answerBox.Value() != "old text" {
		t.Errorf("kept %q, box %q: want the file named and the old text kept", m.boxKept, m.answerBox.Value())
	}

	p = write("old text\n") // unchanged: nothing to keep
	m = box().boxEdited(boxEditedMsg{path: p, given: "old text\n", err: fail})
	if _, err := os.Stat(p); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("an unchanged file was kept: %v", err)
	}

	p = write("new text\n") // success: its text is in the box, the file goes
	m = box().boxEdited(boxEditedMsg{path: p, given: "old text\n"})
	if _, err := os.Stat(p); !errors.Is(err, fs.ErrNotExist) || m.answerBox.Value() != "new text" {
		t.Errorf("after a good edit: file %v, box %q", err, m.answerBox.Value())
	}
}

// crab's review, round 2: a kept file's path is on the screen whole while the
// box is open, wrapped rather than cut, with the box and its bottom line.
func TestKeptFilePathIsShownWholeUnderTheBox6729a8(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, w := range []int{80, 100} {
		m := stageBoard(t)
		m.opts.User = "jhf"
		m.width, m.height = w, 44
		m.resize()
		m.setView("list")
		m.clamp()
		m = selectRow(t, m, "ffffff")
		m = press(m, "r")
		for _, r := range "old text" {
			m = press(m, string(r))
		}
		dir := t.TempDir()
		name := "hug-box-"
		for len(filepath.Join(dir, name)) < 75 {
			name += "x"
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("old text\nwhat he typed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		m = m.boxEdited(boxEditedMsg{path: path, given: "old text\n", err: errors.New("exit status 1")})
		screen := ansi.Strip(m.View())
		squeezed := strings.Join(strings.Fields(screen), "")
		if !strings.Contains(squeezed, strings.Join(strings.Fields(path), "")) {
			t.Errorf("at %d the path (%d chars) is not whole on the screen:\n%s", w, len(path), screen)
		}
		if !strings.Contains(screen, "kept: ") {
			t.Errorf("at %d no 'kept:' line:\n%s", w, screen)
		}
		for _, l := range strings.Split(screen, "\n") {
			if ansi.StringWidth(l) > w {
				t.Errorf("at %d a line is %d wide: %q", w, ansi.StringWidth(l), l)
			}
		}
		for _, want := range []string{"request: old text", "Enter send", "Ctrl-X editor"} {
			if !strings.Contains(screen, want) {
				t.Errorf("at %d the screen lacks %q:\n%s", w, want, screen)
			}
		}
	}
}

// gjkmzc: one function says reader and mode together (crab's review).
func TestInputPlanAsksForTheModeOnlyWhereKeysAreTranslated(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		goos    string
		noColor bool
		term    string
		tty     bool
		want    inputPlan
	}{
		{"linux", false, "xterm-256color", true, inputPlan{colour: true, keys: true}},
		{"darwin", true, "xterm-256color", true, inputPlan{colour: false, keys: true}},
		{"windows", false, "xterm-256color", true, inputPlan{}},
		{"windows", true, "", true, inputPlan{}},
		{"linux", false, "screen-256color", true, inputPlan{}},
		{"linux", true, "tmux-256color", true, inputPlan{}},
		{"linux", false, "dumb", true, inputPlan{}},
		{"linux", false, "", true, inputPlan{}},
		{"linux", false, "xterm-256color", false, inputPlan{}},
	} {
		if got := planInput(c.goos, c.noColor, c.term, c.tty); got != c.want {
			t.Errorf("planInput(%s, NO_COLOR=%v, TERM=%q, tty=%v) = %+v, want %+v", c.goos, c.noColor, c.term, c.tty, got, c.want)
		}
	}
	// Never the colour question without the translator.
	for _, goos := range []string{"linux", "windows"} {
		for _, nc := range []bool{false, true} {
			for _, term := range []string{"xterm", "screen", ""} {
				if p := planInput(goos, nc, term, true); p.colour && !p.keys {
					t.Errorf("colour without keys: %+v", p)
				}
			}
		}
	}
}

// Esc as CSI u closes the box through the plain translator too (NO_COLOR).
func TestCsiuPlainTranslatesAndKeepsTheFile6729a8(t *testing.T) {
	t.Parallel()
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()
	k := newKeyMode(io.Discard)
	k.set(true)
	var in io.Reader = csiuPlain{pr, k}
	if _, ok := in.(interface{ Fd() uintptr }); !ok {
		t.Error("the translator lost the *os.File's methods")
	}
	pw.WriteString("\x1b[27u")
	buf := make([]byte, 16)
	n, _ := in.Read(buf)
	pw.Close()
	if string(buf[:n]) != "\x1b" {
		t.Errorf("read %q, want ESC", buf[:n])
	}
}
