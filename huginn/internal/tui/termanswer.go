package tui

import (
	"bytes"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/term"
)

// The terminal's answer to the colour question (rkp98x, Jørgen 2026-12-23:
// "on opening the TUI a request line stands open with 'gb:0000/0000/0000\'
// in it, and R does not reload but types an R").
//
// One reader of the terminal: this file. Nothing else in hug asks the
// terminal anything (internal/hugquiet keeps Bubble Tea's import-time
// question from being asked; the theme guesses from COLORFGBG). The TUI asks
// once, "ESC ] 11 ; ? ESC \", from Init, after the program has the keyboard,
// and never waits for the answer: the first frame is the guess (COLORFGBG,
// else dark), and the answer, when it comes, repaints if the answer says
// otherwise.
//
// The answer comes back as input, in front of or behind any key or mouse
// event, in any order with other replies, and in as many reads as the
// terminal or the line makes of it. answerReader is the input the program
// reads: it takes each whole OSC 11 reply ("ESC ] 11 ; rgb:R/G/B", ended by
// BEL or ESC \) out of the bytes before Bubble Tea sees them. An OSC string
// is never typed, so this guesses nothing about keys.
//
// What is not a reply passes, a lone ESC and Alt-] included. The one
// ambiguity: a read that ends in the start of a reply (ESC, ESC ], or more)
// may be a key or the front of a reply whose rest is on its way. While the
// question is out and the answer expected the reader looks ahead, at most lookahead (20 ms,
// bounded, once per byte run), for the rest: it comes, and the reply is
// taken out whole; it does not, and the held bytes pass as the keys they
// were. Once the answer is in, or askWindow has passed since the question, nothing
// is held: a lone ESC is at once. A
// start that cannot become a reply (a byte not in "rgb:" hex digits or "/")
// passes on the spot: malformed input never swallows a key.

const (
	colourQuestion = "\x1b]11;?\x1b\\"
	colourStart    = "\x1b]11;rgb:"
	// maxReply is the longest reply: ESC ] 11 ; rgb: and three four-digit
	// parts, with their slashes, and an ST.
	maxReply = len(colourStart) + 4*3 + 2 + 2
	// reserve is what Read keeps free in its buffer for a held start.
	reserve = maxReply + 2
	// lookahead is how long a held start waits for the rest of its reply.
	lookahead = 20 * time.Millisecond
)

// askWindow is how long after the question an answer is awaited before the
// program ends (quitGate); later, a terminal that has not answered will not.
// A test sets HUG_TEST_ASK_WINDOW.
var askWindow = func() time.Duration {
	if d, err := time.ParseDuration(os.Getenv("HUG_TEST_ASK_WINDOW")); err == nil && d > 0 {
		return d
	}
	return 400 * time.Millisecond
}()

// colourMsg is the terminal's answer: whether its background is dark.
type colourMsg struct{ dark bool }

// answerReader is the TUI's input: the terminal, with the colour answer taken
// out. It embeds the *os.File so Bubble Tea still sees a terminal (raw mode,
// cancel, editor hand-over) and overrides Read.
type answerReader struct {
	*os.File
	// src reads the terminal; more says whether bytes come within d. A test
	// replaces them.
	src  func(p []byte) (int, error)
	more func(d time.Duration) bool

	now func() time.Time // the clock; a test sets it

	mu       sync.Mutex
	asked    time.Time
	answered bool
	gotIt    chan struct{} // closed with the answer
	send     func(tea.Msg)
	spill    []byte // bytes that did not fit in the last Read's buffer
	carry    []byte // a start of a reply cut by the size of the buffer
	quitting bool   // a quit is held, waiting for the answer
	released bool   // the wait is over
}

// newAnswerReader is the reader of stdin when hug may ask the terminal for
// its colour: stdin and stdout are terminals, TERM is not dumb, screen or
// tmux (OSC cannot pass those: termenv's rule), NO_COLOR is not set. Else nil,
// and the program reads stdin itself as before.
func newAnswerReader(in *os.File) *answerReader {
	if in == nil || !planFor(in).colour {
		return nil
	}
	return newReaderOf(in)
}

// planFor is planInput for this process: stdin and stdout are terminals.
func planFor(in *os.File) inputPlan {
	tty := in != nil && term.IsTerminal(in.Fd()) && term.IsTerminal(os.Stdout.Fd())
	return planInput(runtime.GOOS, os.Getenv("NO_COLOR") != "", os.Getenv("TERM"), tty)
}

func (r *answerReader) clock() time.Time {
	if r.now != nil {
		return r.now()
	}
	return time.Now()
}

func newReaderOf(f *os.File) *answerReader {
	return &answerReader{File: f, src: f.Read, more: func(d time.Duration) bool { return readableWithin(f, d) }, gotIt: make(chan struct{})}
}

// expecting is whether an answer is still awaited: the question is out, no
// answer has come, and askWindow is not over. Only then may a held start be
// the front of one; a terminal that has not answered by then is taken not to,
// and an Esc is a key at once (and is not merged with the key that follows).
func (r *answerReader) expecting() bool {
	return r.pending() > 0
}

// Read reads the terminal and returns it without the colour answer. It
// returns no start of a reply it is still unsure of, unless it waits at most
// lookahead for the rest, while an answer is expected (expecting). It reads no more than len(p) less reserve, so that
// what is held always fits when it has to pass; a start that is cut by the
// size of p, with the rest in the terminal, is carried to the next Read.
func (r *answerReader) Read(p []byte) (int, error) {
	if len(r.spill) > 0 {
		n := copy(p, r.spill)
		r.spill = r.spill[n:]
		return n, nil
	}
	limit := max(1, len(p)-reserve)
	out, held := []byte(nil), r.carry
	r.carry = nil
	for {
		room := limit - len(out) - len(held)
		if room < 1 {
			if len(held) > 0 && r.more(lookahead) {
				r.carry = held // its rest is in the terminal: the next Read has it
				return r.give(p, out, nil)
			}
			return r.give(p, append(out, held...), nil)
		}
		buf := make([]byte, room)
		n, err := r.src(buf)
		pass, rest, dark := stripReplies(append(held, buf[:n]...), !r.expecting())
		out, held = append(out, pass...), rest
		r.answer(dark)
		if err != nil {
			return r.give(p, append(out, held...), err)
		}
		if len(held) == 0 && (len(out) > 0 || n > 0) {
			return r.give(p, out, nil)
		}
		if len(held) > 0 && !r.more(lookahead) {
			// The rest did not come: what is held was keys.
			return r.give(p, append(out, held...), nil)
		}
	}
}

// give returns out in p; what does not fit (only when p is small) is returned
// by the next Read.
func (r *answerReader) give(p, out []byte, err error) (int, error) {
	n := copy(p, out)
	r.spill = append([]byte(nil), out[n:]...)
	return n, err
}

// answer records the answers found in a read and hands them to the program.
func (r *answerReader) answer(dark []bool) {
	if len(dark) == 0 {
		return
	}
	r.mu.Lock()
	if !r.answered {
		r.answered = true
		close(r.gotIt)
	}
	send := r.send
	r.mu.Unlock()
	for _, d := range dark {
		if send != nil {
			// Off the read: the event loop may be busy, and the next key
			// must not wait for it.
			go send(colourMsg{d})
		}
	}
}

// setSend says where the answer goes: the running program.
func (r *answerReader) setSend(f func(tea.Msg)) {
	r.mu.Lock()
	r.send = f
	r.mu.Unlock()
}

// ask writes the question, once for the life of the process.
func (r *answerReader) ask(w *os.File) {
	r.mu.Lock()
	if !r.asked.IsZero() {
		r.mu.Unlock()
		return
	}
	r.asked = r.clock()
	r.mu.Unlock()
	w.WriteString(colourQuestion) //nolint:errcheck
}

// askCmd is the command Init runs: the program has the keyboard by then.
func (r *answerReader) askCmd() tea.Cmd {
	return func() tea.Msg {
		r.ask(os.Stdout)
		return nil
	}
}

// pending is how much of askWindow is left, when the question is out and not
// answered; else 0.
func (r *answerReader) pending() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.asked.IsZero() || r.answered {
		return 0
	}
	return max(0, askWindow-r.clock().Sub(r.asked))
}

// quitGate is the program's filter. A quit (and R's reload quits) that comes
// while the answer is still on its way is held, with the program running and
// reading as ever, until the answer is in or askWindow is over since the
// question: the answer is then read by the program, not left in the terminal
// for the shell or the next hug. Nothing is read and dropped after the
// program ends: every byte is the program's, as before. A terminal that has
// not answered within askWindow of the question is taken not to answer.
func (r *answerReader) quitGate() func(tea.Model, tea.Msg) tea.Msg {
	return func(_ tea.Model, msg tea.Msg) tea.Msg {
		if _, ok := msg.(tea.QuitMsg); !ok {
			return msg
		}
		d := r.pending()
		r.mu.Lock()
		defer r.mu.Unlock()
		switch {
		case r.released:
			return msg // the wait is over: this is the quit it held
		case r.quitting:
			return nil // already waiting
		case d <= 0 || r.send == nil:
			return msg
		}
		r.quitting = true
		send := r.send
		go func() {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-r.gotIt:
			case <-t.C:
			}
			r.mu.Lock()
			r.released = true
			r.mu.Unlock()
			send(tea.Quit())
		}()
		return nil
	}
}

// stripReplies cuts every whole OSC 11 reply out of b. It returns what is not
// a reply, the start of a reply that has not ended (to be put in front of the
// next bytes; none when final says nothing more is waited for), and the
// answers: whether each reply's colour is dark.
func stripReplies(b []byte, final bool) (out, held []byte, dark []bool) {
	for len(b) > 0 {
		i := bytes.IndexByte(b, 0x1b)
		if i < 0 {
			return append(out, b...), nil, dark
		}
		out = append(out, b[:i]...)
		b = b[i:]
		n, d, state := matchReply(b)
		switch state {
		case replyWhole:
			dark = append(dark, d)
			b = b[n:]
		case replyStart:
			if final {
				return append(out, b...), nil, dark
			}
			return out, b, dark
		default:
			out = append(out, b[0])
			b = b[1:]
		}
	}
	return out, nil, dark
}

const (
	replyNone  = iota // b does not start a colour reply
	replyStart        // b is the start of one, and may go on
	replyWhole        // b starts with a whole one
)

// matchReply says whether b, which starts with ESC, starts a colour reply:
// ESC ] 1 1 ; r g b : then three parts of one to four hex digits split by
// "/", ended by BEL or ESC \. A start is any prefix of that; the first byte
// that cannot belong makes it replyNone.
func matchReply(b []byte) (n int, dark bool, state int) {
	for i := 0; i < len(b) && i < len(colourStart); i++ {
		if b[i] != colourStart[i] {
			return 0, false, replyNone
		}
	}
	if len(b) < len(colourStart) {
		return 0, false, replyStart
	}
	for i := len(colourStart); i < len(b); i++ {
		switch c := b[i]; {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F', c == '/':
		case c == 0x07:
			d, ok := parseColour(string(b[len(colourStart):i]))
			if !ok {
				return 0, false, replyNone
			}
			return i + 1, d, replyWhole
		case c == 0x1b:
			if i+1 == len(b) {
				return 0, false, replyStart
			}
			if b[i+1] != '\\' {
				return 0, false, replyNone
			}
			d, ok := parseColour(string(b[len(colourStart):i]))
			if !ok {
				return 0, false, replyNone
			}
			return i + 2, d, replyWhole
		default:
			return 0, false, replyNone
		}
		if i >= maxReply {
			return 0, false, replyNone
		}
	}
	return 0, false, replyStart
}

// parseColour reads "R/G/B" (one to four hex digits each) and says whether
// its lightness is below one half, as termenv does.
func parseColour(s string) (dark, ok bool) {
	parts := strings.Split(s, "/")
	if len(parts) != 3 {
		return false, false
	}
	var c [3]float64
	for i, p := range parts {
		if len(p) < 1 || len(p) > 4 {
			return false, false
		}
		v, err := strconv.ParseUint(p, 16, 16)
		if err != nil {
			return false, false
		}
		c[i] = float64(v) / float64(uint64(1)<<(4*len(p))-1)
	}
	hi, lo := max(c[0], c[1], c[2]), min(c[0], c[1], c[2])
	return (hi+lo)/2 < 0.5, true
}
