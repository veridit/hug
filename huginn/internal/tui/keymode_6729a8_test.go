package tui

import (
	"context"
	"io"
	"strings"
	"sync"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
	m := stageBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 80, 30
	m.resize()
	m.setView("list")
	m.clamp()
	m = selectRow(t, m, "ffffff")
	rec := &keyRecorder{wrote: make(chan struct{}, 1)}
	m.keys = newKeyMode(rec)
	pr, pw := io.Pipe()
	done := make(chan model, 1)
	go func() {
		final, _ := runOnce(context.Background(), m, tea.WithInput(&csiuReader{r: pr, keys: m.keys}), tea.WithOutput(rec), opt, tea.WithFilter(m.keys.filter(nil)))
		done <- final
	}()
	for _, s := range steps {
		if _, err := io.WriteString(pw, s); err != nil {
			t.Fatal(err)
		}
	}
	final := <-done
	_ = pw.Close()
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
		{"quit with the box open", []string{"r", "half", "\x1b[99;5u"}},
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
