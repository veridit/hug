//go:build darwin || linux

package main

import (
	"strings"
	"testing"
)

// gjkmzc (crab's review of 6729a8): the keyboard mode is asked for only where
// the program's input goes through the translator. On a terminal that knows
// the mode, ESC[27u is Esc: it closes the box with the colour question on and
// with NO_COLOR set.
func TestEscAsCSIuClosesTheBoxWithAndWithoutNoColor(t *testing.T) {
	fx := newTUIFixture(t)
	for _, noColor := range []bool{false, true} {
		name := "colour"
		env := fx.env
		if noColor {
			name = "NO_COLOR"
			env = append(append([]string(nil), fx.env...), "NO_COLOR=1")
		}
		t.Run(name, func(t *testing.T) {
			f := newFarEnd(t)
			f.answer = darkBG
			f.startShell(fx.bin, fx.dir, env, "tui")
			f.waitFor("the board", func(o string) bool { return strings.Contains(o, "Colour answer fixture") })
			f.release()
			f.write("\r")
			f.write("r")
			f.waitFor("the mode asked for with the box open", func(o string) bool { return strings.Contains(o, "\x1b[>1u") })
			f.write("\x1b[27u") // Esc, as a terminal in the mode sends it
			// The mode is given back when the box closes; only then ? (in the
			// same read as the Esc it would be Alt-?, and in a box it is typed).
			f.waitFor("the mode given back: ESC[27u must have closed the box", func(o string) bool { return strings.Contains(o, "\x1b[<u") })
			f.write("?")
			f.waitFor("the help page", func(o string) bool { return strings.Contains(o, "this help (F1 in a text field)") })
			f.write("q")
			if status := f.ended(); status != "0" {
				t.Fatalf("hug tui ended with status %s; the terminal got:\n%q", status, tail(f.output(), 1500))
			}
		})
	}
}

// Where nothing translates the keys, the mode is never asked for: TERM=screen
// (tmux's own), tmux and dumb know no mode and send no ESC[27u.
func TestKeyModeIsNotAskedForWhereNothingTranslates(t *testing.T) {
	fx := newTUIFixture(t)
	for _, term := range []string{"screen-256color", "tmux-256color", "dumb"} {
		t.Run(term, func(t *testing.T) {
			env := append(append([]string(nil), fx.env...), "TERM="+term)
			f := newFarEnd(t)
			f.startShell(fx.bin, fx.dir, env, "tui")
			f.waitFor("the board", func(o string) bool { return strings.Contains(o, "Colour answer fixture") })
			f.write("\r")
			f.write("r")
			f.waitFor("the box", func(o string) bool { return strings.Contains(o, "request:") })
			f.write("\x03") // Ctrl-C quits with the box open
			if status := f.ended(); status != "0" {
				t.Fatalf("hug tui ended with status %s; the terminal got:\n%q", status, tail(f.output(), 1500))
			}
			if strings.Contains(f.output(), "\x1b[>1u") {
				t.Errorf("TERM=%s: the terminal was told ESC[>1u:\n%q", term, tail(f.output(), 800))
			}
		})
	}
}
