package tui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// colourModel is manyModel drawn in true colour on a dark background, w
// wide, in view.
func colourModel(t *testing.T, w int, view string) model {
	t.Helper()
	m := manyModel(t)
	m.styles = newTheme()
	m.styles.renderer.SetColorProfile(termenv.TrueColor)
	m.styles.renderer.SetHasDarkBackground(true)
	styleAnswerCursor(&m.answerBox, m.styles.cursor)
	m.width, m.height = w, 24
	m.resize()
	m.setView(view)
	return m
}

// qh9ep1 check 9, 911j70 check 3, as r80svs has it (Jørgen 2026-11-19
// 11:09Z, 11:11Z): one cue per meaning on the view line. Bold is a key you
// can press, colour the step (v the accent, o l b ! violet), underline the
// state: the active view's whole word at rest; after v, v steady and o l
// b ! blinking (checkCues has the cells). Nothing has a background, the
// colours are stable (v recolours no cell), and there is no cursor after
// 'view:' (a82j3n).
func TestViewLineMarksActiveView(t *testing.T) {
	t.Parallel()
	for _, w := range []int{80, 140} {
		for _, v := range views {
			m := colourModel(t, w, v.name)
			idle := m.viewLine(m.stateCounts())
			pending := press(m, "v")
			lit := pending.viewLine(pending.stateCounts())
			text := ansi.Strip(idle)
			end := strings.Index(text, "lint") + len("lint")
			for col := 0; col < end; col++ {
				if a, b := sgrAt(idle, col), sgrAt(lit, col); a.fg != b.fg || a.bg != b.bg || a.bold != b.bold {
					t.Fatalf("at %d in %s v recoloured column %d:\nidle    %q\npending %q", w, v.name, col, cellAt(idle, col), cellAt(lit, col))
				}
			}
			for _, s := range []model{m, pending} {
				if cell, on := cursorSlot(t, s); on {
					t.Fatalf("at %d in %s a cursor stands after 'view:': %q", w, v.name, cell)
				}
			}
			where := fmt.Sprintf("at %d in %s", w, v.name)
			checkCues(t, where+" idle", idle, cueState{view: v.name}, true)
			checkCues(t, where+" after v", lit, cueState{view: v.name, pending: true, shown: true}, true)
		}
	}
}

// keyAt says whether column col of the view line's text is a view's key
// letter: the l of list, the ! of !lint.
func keyAt(text string, col int) bool {
	for _, v := range views {
		label := v.name
		at := strings.Index(v.name, v.key)
		if at < 0 {
			label, at = v.key+v.name, 0
		}
		if i := strings.Index(text, " "+label); i >= 0 && col == i+1+at {
			return true
		}
	}
	return false
}

// sgrColour is a #rrggbb foreground as the renderer writes it.
func sgrColour(hex string) string {
	var r, g, b int
	fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	return fmt.Sprintf("38;2;%d;%d;%d", r, g, b)
}

// cell is what a terminal draws a character with.
type cell struct {
	bold, underline, bg bool
	fg                  string
}

// sgrAt is the attributes in effect at column col of a one-line s.
func sgrAt(s string, col int) cell {
	var c cell
	for _, code := range regexp.MustCompile(`\x1b\[([0-9;]*)m`).FindAllStringSubmatch(cellAt(s, col), -1) {
		ps := strings.Split(code[1], ";")
		for i := 0; i < len(ps); i++ {
			switch p := ps[i]; {
			case p == "" || p == "0":
				c = cell{}
			case p == "1":
				c.bold = true
			case p == "22":
				c.bold = false
			case p == "4":
				c.underline = true
			case p == "24":
				c.underline = false
			case p == "39":
				c.fg = ""
			case p == "49":
				c.bg = false
			case (p == "38" || p == "48") && i+4 < len(ps) && ps[i+1] == "2":
				if p == "38" {
					c.fg = strings.Join(ps[i:i+5], ";")
				} else {
					c.bg = true
				}
				i += 4
			case len(p) == 2 && p[0] == '4', len(p) == 3 && p[:2] == "10":
				c.bg = true // 40-47, 100-107
			case len(p) == 2 && (p[0] == '3' || p[0] == '9'):
				c.fg = p
			}
		}
	}
	return c
}

// cursorSlot is the cell after 'view:' with its codes, and whether the
// one cursor (theme.cursor: underlined, the accent) is drawn there.
func cursorSlot(t *testing.T, m model) (string, bool) {
	t.Helper()
	line := m.viewLine(m.stateCounts())
	if !strings.HasPrefix(ansi.Strip(line), "view: ") {
		t.Fatalf("view line reads %q", ansi.Strip(line))
	}
	cell := cellAt(line, 5)
	under := strings.Contains(cell, "\x1b[4") || strings.Contains(cell, ";4m") || strings.Contains(cell, ";4;")
	return cell, under && strings.Contains(cell, "38;2;0;191;255")
}

// cellAt is the visible character at column col of a one-line s, after
// the codes in effect for it (those since the last reset).
func cellAt(s string, col int) string {
	active, at := "", 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			j := strings.IndexByte(s[i:], 'm')
			if j < 0 {
				break
			}
			if code := s[i : i+j+1]; code == "\x1b[0m" || code == "\x1b[m" {
				active = ""
			} else {
				active += code
			}
			i += j + 1
			continue
		}
		_, n := utf8.DecodeRuneInString(s[i:])
		if at == col {
			return active + s[i:i+n]
		}
		at++
		i += n
	}
	return ""
}

// vBlinkTick is the blink message the view cursor waits for, taken from
// its own blink command without waiting, and m expecting it. At blink
// speed 0 the command's deadline has passed when it is made: no timer
// starts and no clock is waited on (6zhyq2).
func vBlinkTick(t *testing.T, m model) (model, tea.Msg) {
	t.Helper()
	c := m.vCursor
	c.BlinkSpeed = 0
	msg := c.BlinkCmd()()
	if _, ok := msg.(cursor.BlinkMsg); !ok {
		t.Fatalf("blink command gave %T", msg)
	}
	c.BlinkSpeed = 530 * time.Millisecond
	m.vCursor = c
	return m, msg
}

// 911j70 check 3, as a82j3n has it: after v the blink (vCursor, bubbles'
// cursor at 530 ms, no timer of its own) drives the underlines of o l b !;
// no cursor stands after 'view:' in either phase. Chosen or cancelled,
// the blink stops (TestViewKeysSteadyAfterSecondKey has the look).
func TestViewCursorBlinksAfterV(t *testing.T) {
	t.Parallel()
	m := colourModel(t, 140, "overview")
	m, cmd := key(m, "v")
	if cmd == nil {
		t.Fatal("v returned no command: the blink never starts")
	}
	if m.vCursor.Mode() != cursor.CursorBlink || m.vCursor.BlinkSpeed != 530*time.Millisecond {
		t.Fatalf("view blink mode %v speed %v, want blink at 530ms", m.vCursor.Mode(), m.vCursor.BlinkSpeed)
	}
	underlined := func(m model) bool {
		line := m.viewLine(m.stateCounts())
		return sgrAt(line, strings.Index(ansi.Strip(line), "list")).underline
	}
	// One tick blinks the underlines off and asks for the next; the next
	// brings them back. No phase draws a cursor after 'view:'.
	if cell, on := cursorSlot(t, m); on || !underlined(m) {
		t.Fatalf("after v: cursor %q, l underlined %v", cell, underlined(m))
	}
	m, tick := vBlinkTick(t, m)
	next, again := m.Update(tick)
	off := next.(model)
	if _, on := cursorSlot(t, off); on || underlined(off) || again == nil {
		t.Fatalf("one tick: cursor %v, l underlined %v, stopped %v", on, underlined(off), again == nil)
	}
	off, tick = vBlinkTick(t, off)
	next, again = off.Update(tick)
	if !underlined(next.(model)) || again == nil {
		t.Fatal("the second tick did not bring the underlines back")
	}
	for _, k := range []string{"o", "esc", "x"} {
		done, tick := vBlinkTick(t, press(m, k))
		if _, c := done.Update(tick); c != nil {
			t.Fatalf("after v %s the underlines keep blinking", k)
		}
	}
	// The box's blink and the view cursor's do not cross: a tick of the
	// view cursor leaves a closed box alone and the reverse.
	if _, c := m.Update(cursor.BlinkMsg{}); c != nil {
		t.Fatal("a blink no cursor expects was answered")
	}
}

// 911j70 check 3 golden: the view line at 80 and 140 in the overview,
// idle, after v (underlines on, then off one blink later; a82j3n) and
// after v l, as text and with its codes visible.
func TestViewCursorGolden(t *testing.T) {
	var golden []string
	for _, w := range []int{80, 140} {
		m := colourModel(t, w, "overview")
		pending := press(m, "v")
		p2, tick := vBlinkTick(t, pending)
		next, _ := p2.Update(tick)
		blinked := next.(model)
		chosen := press(pending, "l")
		golden = append(golden, "== "+strconv.Itoa(w))
		for _, s := range []struct {
			name string
			m    model
		}{{"idle", m}, {"after v", pending}, {"after v, blink off", blinked}, {"after v l", chosen}} {
			line := s.m.viewLine(s.m.stateCounts())
			golden = append(golden, s.name+": "+ansi.Strip(line), "  "+strconv.Quote(line))
		}
		// NO_COLOR: no colour; the bold and underlines stay (r80svs).
		t.Setenv("NO_COLOR", "1")
		plain := m
		plain.styles = newTheme()
		plainV := press(plain, "v")
		for _, s := range []struct {
			name string
			m    model
		}{{"NO_COLOR idle", plain}, {"NO_COLOR after v", plainV}} {
			golden = append(golden, s.name+": "+strconv.Quote(s.m.viewLine(s.m.stateCounts())))
		}
	}
	goldenFile(t, "testdata/header/view-cursor.txt", strings.Join(golden, "\n")+"\n")
}
