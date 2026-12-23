package tui

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"aaa.invalid/hugquiet"
	tea "github.com/charmbracelet/bubbletea"
)

// rkp98x: the colour answer is taken out of the input whole, in however many
// reads it comes, and nothing else is taken or delayed.

const (
	ansBEL   = "\x07"
	ansST    = "\x1b\\"
	ansDark  = "\x1b]11;rgb:0000/0000/0000"
	ansLight = "\x1b]11;rgb:ffff/ffff/ffff"
	ansFocus = "\x1b[I"
	ansMouse = "\x1b[<35;10;10M"
	ansCPR   = "\x1b[1;1R"
)

// fakeInput is an answerReader over chunks, one terminal read each; more is
// true while chunks are left (a read that comes within the lookahead).
func fakeInput(chunks ...string) (*answerReader, chan bool) {
	q := append([]string(nil), chunks...)
	answers := make(chan bool, 16)
	t0 := time.Unix(1e9, 0)
	r := &answerReader{gotIt: make(chan struct{}), asked: t0, now: func() time.Time { return t0 }} // the question is out, the clock stands still
	r.src = func(p []byte) (int, error) {
		if len(q) == 0 {
			return 0, io.EOF
		}
		n := copy(p, q[0])
		if n < len(q[0]) {
			q[0] = q[0][n:]
		} else {
			q = q[1:]
		}
		return n, nil
	}
	r.more = func(time.Duration) bool { return len(q) > 0 }
	r.send = func(m tea.Msg) { answers <- m.(colourMsg).dark }
	return r, answers
}

// readAll is what the program sees: every Read of a 256-byte buffer.
func readAll(t *testing.T, r *answerReader) string {
	t.Helper()
	var got strings.Builder
	buf := make([]byte, 256)
	for i := 0; i < 1000; i++ {
		n, err := r.Read(buf)
		got.Write(buf[:n])
		if err == io.EOF {
			return got.String()
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("the reader never ended")
	return ""
}

// wantAnswers receives n answers and says them; the wait is a failure bound.
func wantAnswers(t *testing.T, ch chan bool, n int) []bool {
	t.Helper()
	var got []bool
	for len(got) < n {
		select {
		case d := <-ch:
			got = append(got, d)
		case <-time.After(5 * time.Second):
			t.Fatalf("%d of %d answers came", len(got), n)
		}
	}
	select {
	case d := <-ch:
		t.Fatalf("an answer too many: %v", d)
	default:
	}
	return got
}

func TestStripRepliesWholeInOneRead(t *testing.T) {
	for _, tc := range []struct {
		name, in, out string
		dark          []bool
	}{
		{"keys only", "jj", "jj", nil},
		{"ST", ansDark + ansST, "", []bool{true}},
		{"BEL", ansLight + ansBEL, "", []bool{false}},
		{"short digits", "\x1b]11;rgb:f/f/f" + ansST, "", []bool{false}},
		{"R before", "R" + ansDark + ansST, "R", []bool{true}},
		{"R after", ansDark + ansST + "R", "R", []bool{true}},
		{"R both sides", "R" + ansDark + ansBEL + "R", "RR", []bool{true}},
		{"after a focus event", ansFocus + ansDark + ansST, ansFocus, []bool{true}},
		{"before a cursor report", ansDark + ansST + ansCPR, ansCPR, []bool{true}},
		{"behind a cursor report", ansCPR + ansDark + ansST, ansCPR, []bool{true}},
		{"between mouse moves", ansMouse + ansDark + ansST + ansMouse, ansMouse + ansMouse, []bool{true}},
		{"two replies", ansDark + ansST + ansLight + ansBEL, "", []bool{true, false}},
		{"another OSC is not ours", "\x1b]10;rgb:0000/0000/0000" + ansST, "\x1b]10;rgb:0000/0000/0000" + ansST, nil},
		{"ESC then a key", "\x1bj", "\x1bj", nil},
		{"Alt-] then a key", "\x1b]x", "\x1b]x", nil},
		{"malformed: a letter in the body", "\x1b]11;rgb:zz" + ansST + "jj", "\x1b]11;rgb:zz" + ansST + "jj", nil},
		{"malformed: no colour in it", "\x1b]11;rgb:00/00" + ansBEL + "jj", "\x1b]11;rgb:00/00" + ansBEL + "jj", nil},
		{"malformed: a key inside it", "\x1b]11;rgb:00jj", "\x1b]11;rgb:00jj", nil},
		{"malformed: too long", "\x1b]11;rgb:" + strings.Repeat("0", 100) + "jj", "\x1b]11;rgb:" + strings.Repeat("0", 100) + "jj", nil},
		{"malformed: ESC inside it", "\x1b]11;rgb:00\x1bj", "\x1b]11;rgb:00\x1bj", nil},
		{"malformed: not rgb", "\x1b]11;?" + ansST, "\x1b]11;?" + ansST, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, held, d := stripReplies([]byte(tc.in), false)
			if string(out) != tc.out || len(held) != 0 || !equalBools(d, tc.dark) {
				t.Errorf("stripReplies(%q) = out %q, held %q, dark %v; want out %q, no held, dark %v", tc.in, out, held, d, tc.out, tc.dark)
			}
		})
	}
}

// A reply cut anywhere, in two reads or in one read per byte, with keys on
// both sides, is taken out whole and the keys pass in order: also a cut right
// after the ESC or after ESC ], where a lone ESC or Alt-] would end.
func TestReaderTakesAReplyCutAnywhere(t *testing.T) {
	for _, end := range []string{ansST, ansBEL} {
		in := "R" + ansLight + end + "R"
		for cut := 1; cut < len(in); cut++ {
			r, answers := fakeInput(in[:cut], in[cut:])
			if got := readAll(t, r); got != "RR" {
				t.Errorf("cut at %d of %q: the program reads %q, want \"RR\"", cut, in, got)
			}
			if a := wantAnswers(t, answers, 1); a[0] {
				t.Errorf("cut at %d: a light answer read as dark", cut)
			}
		}
		var bytewise []string
		for i := 0; i < len(in); i++ {
			bytewise = append(bytewise, in[i:i+1])
		}
		r, answers := fakeInput(bytewise...)
		if got := readAll(t, r); got != "RR" {
			t.Errorf("bytewise %q: the program reads %q, want \"RR\"", in, got)
		}
		wantAnswers(t, answers, 1)
	}
}

// Every pair of cuts too.
func TestReaderTakesAReplyCutTwice(t *testing.T) {
	in := "a" + ansDark + ansST + "b"
	for i := 1; i < len(in); i++ {
		for j := i + 1; j < len(in); j++ {
			r, answers := fakeInput(in[:i], in[i:j], in[j:])
			if got := readAll(t, r); got != "ab" {
				t.Errorf("cuts at %d, %d: the program reads %q, want \"ab\"", i, j, got)
			}
			wantAnswers(t, answers, 1)
		}
	}
}

// A read that fills the buffer and ends in the start of a reply (mouse events
// or a paste in front of the answer) does not pass the start as keys: it is
// carried to the next Read, with R before and after.
func TestReaderCarriesAStartCutByTheBuffer(t *testing.T) {
	for _, start := range []string{"\x1b", "\x1b]", "\x1b]11;", "\x1b]11;rgb:ffff/"} {
		rest := ("\x1b]11;rgb:ffff/ffff/ffff" + ansST)[len(start):]
		for fill := 256 - reserve - len(start) - 3; fill < 256-len(start)+3; fill++ {
			in := strings.Repeat("R", fill) + start + rest + "R"
			r, answers := fakeInput(in) // the fake hands over what fits: the rest stays
			want := strings.Repeat("R", fill) + "R"
			if got := readAll(t, r); got != want {
				t.Errorf("%d keys then a reply cut after %q: the program reads %d bytes %q..., want %d keys", fill, start, len(got), tail(got, 12), len(want))
			}
			wantAnswers(t, answers, 1)
		}
	}
}

func tail(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

// A lone ESC and Alt-] pass: at once when the answer is in or the window is
// over, and after the lookahead alone while it is awaited; and then a key
// that follows them in another read is not merged into them.
func TestReaderPassesLoneEscAndAltBracket(t *testing.T) {
	for _, key := range []string{"\x1b", "\x1b]", "\x1b]1", "\x1b]11;rgb:00"} {
		r, _ := fakeInput(key) // unanswered: looks ahead, finds nothing
		if got := readAll(t, r); got != key {
			t.Errorf("%q alone, answer awaited: the program reads %q", key, got)
		}
		r, _ = fakeInput(key)
		r.answered = true
		r.more = func(time.Duration) bool { t.Errorf("%q: looked ahead though the answer is in", key); return false }
		if got := readAll(t, r); got != key {
			t.Errorf("%q alone, answer in: the program reads %q", key, got)
		}
	}
	// The window over: no lookahead, and Esc and the key after it stay two reads.
	r, _ := fakeInput("\x1b", "j")
	r.now = func() time.Time { return r.asked.Add(askWindow) }
	r.more = func(time.Duration) bool { t.Error("looked ahead after the window"); return false }
	buf := make([]byte, 256)
	if n, _ := r.Read(buf); string(buf[:n]) != "\x1b" {
		t.Errorf("Esc after the window: the first read is %q, want a lone Esc", buf[:n])
	}
	// A key right after them is theirs, not a reply's.
	r, _ = fakeInput("\x1b", "j")
	if got := readAll(t, r); got != "\x1bj" {
		t.Errorf("Esc then j: the program reads %q", got)
	}
	r, _ = fakeInput("\x1b]", "x")
	if got := readAll(t, r); got != "\x1b]x" {
		t.Errorf("Alt-] then x: the program reads %q", got)
	}
}

// Malformed input never swallows keys, however it is cut.
func TestReaderNeverSwallowsKeysAfterMalformedStart(t *testing.T) {
	for _, bad := range []string{"\x1b]11;rgb:zz", "\x1b]11;rgb:00/00" + ansBEL, "\x1b]11;rgb:0000/0000/0000/0000" + ansST, "\x1b]11;rgb:" + strings.Repeat("f", 200), "\x1b]11;rgb:00\x1bx"} {
		in := bad + "jjkk"
		for cut := 1; cut < len(in); cut++ {
			r, answers := fakeInput(in[:cut], in[cut:])
			if got := readAll(t, r); got != in {
				t.Errorf("%q cut at %d: the program reads %q, want it all", in, cut, got)
			}
			if len(answers) != 0 {
				t.Errorf("%q cut at %d: an answer came out of malformed input", in, cut)
			}
		}
	}
}

// A start that never ends passes as keys once nothing more comes.
func TestReaderFlushesATruncatedReply(t *testing.T) {
	in := "x" + "\x1b]11;rgb:0000/00"
	r, answers := fakeInput(in)
	if got := readAll(t, r); got != in {
		t.Errorf("the program reads %q, want %q", got, in)
	}
	if len(answers) != 0 {
		t.Error("an answer came out of a truncated reply")
	}
}

// R after the colour answer is a key: with the answer in front, in one write
// or cut, a newer hug known, the program reloads and no request line opens
// (the failure of rkp98x: the answer's bytes were typed, and R with them).
func TestRAfterTheColourAnswerReloads(t *testing.T) {
	for _, tc := range []struct {
		name   string
		writes []string
	}{
		{"one write", []string{ansDark + ansST + "R"}},
		{"two writes", []string{ansDark + ansST, "R"}},
		{"cut in the reply", []string{"\x1b", "]11;rgb:0000/0000/0000\x1b", "\\R"}},
		{"after a focus event", []string{ansFocus + ansDark + ansST + "R"}},
		{"BEL", []string{ansDark + ansBEL + "R"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := reloadModel(t)
			m, _ = step(t, m, binaryMsg{})
			pr, pw, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer pr.Close()
			defer pw.Close()
			ar := newReaderOf(pr)
			t0 := time.Unix(1e9, 0) // the question is out, the clock stands still
			ar.now, ar.asked = func() time.Time { return t0 }, t0
			go func() {
				for _, w := range tc.writes {
					pw.WriteString(w)
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			ar.setSend(func(tea.Msg) {})
			done, err := runOnce(ctx, m, tea.WithInput(ar), tea.WithOutput(io.Discard), tea.WithoutRenderer())
			if err != nil {
				t.Fatal(err)
			}
			if done.reloadTo != "v0.7.34" || done.prompt != "" {
				t.Errorf("reloadTo %q, prompt %q, message %q: R did not reload", done.reloadTo, done.prompt, done.message)
			}
		})
	}
}

// The quit gate holds a quit that comes before the answer, until it is in.
func TestQuitGateWaitsForTheAnswerOnce(t *testing.T) {
	r := &answerReader{gotIt: make(chan struct{}), asked: time.Now(), now: func() time.Time { return time.Unix(0, 0).Add(0) }}
	r.asked = r.now()
	sent := make(chan tea.Msg, 4)
	r.send = func(m tea.Msg) { sent <- m }
	gate := r.quitGate()
	if gate(nil, tea.KeyMsg{}) == nil {
		t.Fatal("the gate dropped a key")
	}
	if gate(nil, tea.Quit()) != nil || gate(nil, tea.Quit()) != nil {
		t.Fatal("a quit before the answer passed")
	}
	select {
	case <-sent:
		t.Fatal("the quit came before the answer")
	default:
	}
	r.answer([]bool{true})
	var quit tea.Msg
	colour := false
	for i := 0; i < 2; i++ {
		select {
		case m := <-sent:
			if _, ok := m.(colourMsg); ok {
				colour = true
			} else {
				quit = m
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the colour and the held quit did not both come")
		}
	}
	if !colour || quit == nil {
		t.Fatalf("colour %v, quit %v: want both", colour, quit)
	}
	if gate(nil, quit) == nil {
		t.Error("the released quit did not pass")
	}
}

func TestGuessDarkFromCOLORFGBG(t *testing.T) {
	for in, want := range map[string]bool{"": true, "15;0": true, "0;15": false, "0;7": false, "15;default;0": true, "x": true} {
		if got := hugquiet.GuessDark(in); got != want {
			t.Errorf("GuessDark(%q) = %v, want %v", in, got, want)
		}
	}
}

func equalBools(a, b []bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
