package tui

import (
	"io"
	"os"
	"strconv"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

// The keyboard mode of the answer and request boxes (6729a8). A terminal
// reports Shift-Enter as a plain Enter unless asked, and then Enter sends
// the half-written text. While a box is open hug pushes kitty keyboard flag 1
// ("disambiguate escape codes", ESC[>1u), so a terminal that knows it
// (iTerm2, kitty, WezTerm) reports Shift-Enter as ESC[13;2u; it pops the mode
// (ESC[<u) when the box closes, before an editor or a new hug starts, and
// before bubbletea leaves the alternate screen (the protocol keeps one stack
// per screen). A terminal that does not know the mode ignores it. Only flag
// 1 is asked: text keys, Enter, Tab and Backspace stay as they were; Esc,
// Ctrl-letters and Alt-keys come as CSI u, which translateCSIu turns back into
// the keys bubbletea 1.3.10 would have made.
const (
	kittyPush = "\x1b[>1u"
	kittyPop  = "\x1b[<u"
)

// keyMode is the mode's state, shared by every copy of the model. A nil
// *keyMode (the tests' models) asks for nothing.
type keyMode struct {
	mu  sync.Mutex
	out io.Writer
	on  bool // pushed and not yet popped: only what we pushed is popped
}

func newKeyMode(out io.Writer) *keyMode { return &keyMode{out: out} }

// inputPlan is the one choice of how the program reads the terminal and
// whether the keyboard mode is asked for: the mode only where the input goes
// through the translator, so the two cannot part (gjkmzc, crab's review).
type inputPlan struct {
	colour bool // the answer reader: hug may ask the terminal for its colour
	keys   bool // the translator, and with it the keyboard mode
}

// planInput: nothing on Windows (bubbletea reads the console's events),
// where stdin or stdout is no terminal, and for TERM screen*, tmux*, dumb* or
// empty (they do not know the mode and OSC cannot pass them). Otherwise the
// translator and the mode; the colour question too unless NO_COLOR is set.
func planInput(goos string, noColor bool, term string, tty bool) inputPlan {
	if goos == "windows" || !tty || term == "" || strings.HasPrefix(term, "screen") || strings.HasPrefix(term, "tmux") || strings.HasPrefix(term, "dumb") {
		return inputPlan{}
	}
	return inputPlan{colour: !noColor, keys: true}
}

// csiuPlain is the translator over the terminal itself (no colour question):
// it keeps the *os.File's methods so bubbletea still sees a terminal.
type csiuPlain struct {
	*os.File
	keys *keyMode
}

func (c csiuPlain) Read(p []byte) (int, error) {
	n, err := c.File.Read(p)
	if n > 0 && c.keys.active() {
		n = translateInput(p[:n])
	}
	return n, err
}

// set pushes or pops, once per change.
func (k *keyMode) set(want bool) {
	if k == nil {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.on == want || k.out == nil {
		return
	}
	k.on = want
	if want {
		_, _ = io.WriteString(k.out, kittyPush)
	} else {
		_, _ = io.WriteString(k.out, kittyPop)
	}
}

func (k *keyMode) active() bool {
	if k == nil {
		return false
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.on
}

// filter gives the mode back when the program is told to quit, while it
// is still on the alternate screen; next is the filter it wraps, or nil.
func (k *keyMode) filter(next func(tea.Model, tea.Msg) tea.Msg) func(tea.Model, tea.Msg) tea.Msg {
	return func(m tea.Model, msg tea.Msg) tea.Msg {
		if _, ok := msg.(tea.QuitMsg); ok {
			k.set(false)
		}
		if next != nil {
			return next(m, msg)
		}
		return msg
	}
}

// wantKeyMode says the mode is wanted now: a box is open and no other
// program has the terminal.
func (m model) wantKeyMode() bool { return m.boxPrompt() && !m.keyHeld }

// csiuReader is the program's input with each ESC[code;modsu sequence the
// terminal sends while the mode is on put back to the bytes a terminal without
// the mode sends for that key: ESC[13;2u (Shift-Enter) becomes ESC CR, which
// bubbletea reads as Alt-Enter, the new line. It works on the bytes, before
// bubbletea reads them: bubbletea 1.3.10 reports a sequence it does not know
// in a slice of its read buffer, which its next read overwrites. One read
// holds whole sequences (a terminal sends a key's bytes together).
type csiuReader struct {
	r    io.Reader
	keys *keyMode
}

func (c *csiuReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if n > 0 && c.keys.active() {
		n = translateInput(p[:n])
	}
	return n, err
}

// csiuFile is the same over the terminal's reader: it keeps the *os.File's
// methods (Fd, Close, ...), so bubbletea still sees a terminal.
type csiuFile struct {
	*answerReader
	keys *keyMode
}

func (c csiuFile) Read(p []byte) (int, error) {
	n, err := c.answerReader.Read(p)
	if n > 0 && c.keys.active() {
		n = translateInput(p[:n])
	}
	return n, err
}

// translateInput rewrites the CSI u sequences of b in place, an unknown one
// dropped (never typed into the box), and returns the new length. Every
// translation is shorter than its sequence.
func translateInput(b []byte) int {
	out := 0
	for i := 0; i < len(b); {
		if b[i] == 0x1b && i+2 < len(b) && b[i+1] == '[' {
			j := i + 2
			for j < len(b) && (b[j] >= '0' && b[j] <= '9' || b[j] == ';' || b[j] == ':') {
				j++
			}
			if j < len(b) && b[j] == 'u' && j > i+2 {
				out += copy(b[out:], translateCSIu(b[i:j+1]))
				i = j + 1
				continue
			}
			if j < len(b) && j > i+2 {
				if fixed, ok := unlockedKey(b[i : j+1]); ok {
					out += copy(b[out:], fixed)
					i = j + 1
					continue
				}
			}
		}
		b[out] = b[i]
		out++
		i++
	}
	return out
}

// unlockedKey is a key without text (an arrow, Home, End, F1-F4, Delete,
// Page keys) the terminal reported with Caps Lock or Num Lock in its modifier
// field: ESC[1;65D, ESC[3;129~. With flag 1 on the terminal adds the lock
// bits to these, and bubbletea does not know such a sequence. They are taken
// off (64 and 128), and the field with them when nothing else is left; F1-F4
// then go back to ESC O P..S. ok is false for a sequence with no lock bit.
func unlockedKey(seq []byte) ([]byte, bool) {
	final := seq[len(seq)-1]
	if !strings.ContainsRune("ABCDEFHPQS~", rune(final)) {
		return nil, false
	}
	f := strings.Split(string(seq[2:len(seq)-1]), ";")
	if len(f) != 2 || f[0] == "" {
		return nil, false
	}
	v, err := strconv.Atoi(strings.Split(f[1], ":")[0])
	if err != nil || v < 1 || (v-1)&(64|128) == 0 {
		return nil, false
	}
	mods := (v-1)&^(64|128) + 1
	switch {
	case final == '~' && mods == 1:
		return []byte("\x1b[" + f[0] + "~"), true
	case final == '~':
		return []byte("\x1b[" + f[0] + ";" + strconv.Itoa(mods) + "~"), true
	case mods == 1 && strings.ContainsRune("PQS", rune(final)):
		return []byte("\x1bO" + string(final)), true
	case mods == 1 && f[0] == "1":
		return []byte("\x1b[" + string(final)), true
	case f[0] == "1":
		return []byte("\x1b[1;" + strconv.Itoa(mods) + string(final)), true
	}
	return nil, false
}

// translateCSIu is the bytes a terminal without the mode sends for the key an
// ESC[code;modsu sequence stands for, nil for one hug does not know. The
// modifier field is 1 plus bits: shift 1, alt 2, ctrl 4, super 8, hyper 16,
// meta 32; Caps Lock 64 and Num Lock 128 say nothing about the key and are
// masked.
func translateCSIu(seq []byte) []byte {
	s := string(seq)
	if !strings.HasPrefix(s, "\x1b[") || !strings.HasSuffix(s, "u") {
		return nil
	}
	f := strings.Split(strings.TrimSuffix(strings.TrimPrefix(s, "\x1b["), "u"), ";")
	code, err := strconv.Atoi(strings.Split(f[0], ":")[0])
	if err != nil {
		return nil
	}
	mods := 0
	if len(f) > 1 && f[1] != "" {
		parts := strings.Split(f[1], ":")
		v, err := strconv.Atoi(parts[0])
		if err != nil || v < 1 {
			return nil
		}
		mods = (v - 1) &^ (64 | 128)
		if len(parts) > 1 && parts[1] == "3" {
			return nil // a release
		}
	}
	shift, alt, ctrl := mods&1 != 0, mods&2 != 0, mods&4 != 0
	if mods&^7 != 0 {
		return nil // super, hyper, meta
	}
	esc := ""
	if alt {
		esc = "\x1b"
	}
	switch {
	case code == 27:
		return []byte(esc + "\x1b")
	case code == 13:
		if shift || alt || ctrl {
			return []byte("\x1b\r") // a new line, never a send
		}
		return []byte("\r")
	case code == 9:
		if shift {
			return []byte("\x1b[Z")
		}
		return []byte(esc + "\t")
	case code == 127 || code == 8:
		return []byte(esc + "\x7f")
	case ctrl && code >= 'a' && code <= 'z':
		return []byte(esc + string(rune(code-'a'+1)))
	case ctrl && code == ' ':
		return []byte(esc + "\x00")
	case ctrl, code < 32, code >= 0xE000 && code <= 0xF8FF, code > 0x10FFFF, code >= 0xD800 && code <= 0xDFFF:
		return nil
	}
	r := rune(code)
	if shift && r >= 'a' && r <= 'z' {
		r -= 'a' - 'A'
	}
	return []byte(esc + string(r))
}

// Update is bubbletea's: the box's keyboard mode follows what updateAll did,
// and a panic gives the mode back before it goes on.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	defer func() {
		if r := recover(); r != nil {
			m.keys.set(false)
			panic(r)
		}
	}()
	if e, ok := msg.(boxEditedMsg); ok {
		m = m.boxEdited(e)
		m.keys.set(m.wantKeyMode())
		return m, nil
	}
	next, cmd := m.updateAll(msg)
	if nm, ok := next.(model); ok {
		m.keys.set(nm.wantKeyMode())
	}
	return next, cmd
}
