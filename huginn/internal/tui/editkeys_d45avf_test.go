package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// d45avf: every editing key of the answer box works in each form it arrives
// in (plain bytes, xterm CSI with modifiers, kitty CSI u, with lock bits),
// and F1 in the box lists them. Text "alpha beta gamma", the key, then "|"
// shows where the cursor was.
func TestEditingKeysInTheBoxInEachForm(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, c := range []struct{ name, key, want string }{
		{"ctrl+w", "\x17", "alpha beta |"},
		{"ctrl+a", "\x01", "|alpha beta gamma"},
		{"Home", "\x1b[H", "|alpha beta gamma"},
		{"Home kitty-xterm", "\x1b[1~", "|alpha beta gamma"},
		{"ctrl+a kitty", "\x1b[97;5u", "|alpha beta gamma"},
		{"ctrl+e", "\x01\x05", "alpha beta gamma|"},
		{"End", "\x01\x1b[F", "alpha beta gamma|"},
		{"ctrl+u", "\x15", "|"},
		{"ctrl+k", "\x01\x0b", "|"},
		{"alt+b", "\x1bb", "alpha beta |gamma"},
		{"alt+left ESC b", "\x1bb", "alpha beta |gamma"},
		{"alt+left CSI", "\x1b[1;3D", "alpha beta |gamma"},
		{"alt+left CSI caps lock", "\x1b[1;67D", "alpha beta |gamma"},
		{"alt+left kitty", "\x1b[98;3u", "alpha beta |gamma"},
		{"alt+left twice", "\x1b[1;3D\x1b[1;3D", "alpha |beta gamma"},
		{"alt+f", "\x01\x1bf", "alpha| beta gamma"},
		{"alt+right ESC f", "\x01\x1bf", "alpha| beta gamma"},
		{"alt+right CSI", "\x01\x1b[1;3C", "alpha| beta gamma"},
		{"alt+right CSI num lock", "\x01\x1b[1;131C", "alpha| beta gamma"},
		{"alt+right kitty", "\x01\x1b[102;3u", "alpha| beta gamma"},
		{"alt+d", "\x01\x1bd", "| beta gamma"},
		{"alt+backspace", "\x1b\x7f", "alpha beta |"},
		{"alt+backspace kitty", "\x1b[127;3u", "alpha beta |"},
		{"ctrl+b", "\x02", "alpha beta gamm|a"},
		{"ctrl+f", "\x01\x06", "a|lpha beta gamma"},
		{"ctrl+h", "\x08", "alpha beta gamm|"},
		{"Left", "\x1b[D", "alpha beta gamm|a"},
	} {
		final, _ := boxRun(t, []string{"r", "alpha beta gamma", c.key, "|", "\r", "\x03"})
		if got := requestTexts(t, final); len(got) != 1 || got[0] != c.want {
			t.Errorf("%s (%q): stored %q, want %q", c.name, c.key, got, c.want)
		}
	}
}

func TestHelpInTheBoxListsTheEditingKeys(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	m.opts.User = "jhf"
	m.width, m.height = 120, 50
	m.resize()
	m.setView("list")
	m.clamp()
	m = selectRow(t, m, "ffffff")
	m = press(m, "r")
	m = press(m, "f1")
	screen := ansi.Strip(m.View())
	for _, want := range []string{"alt-left", "alt-right", "ctrl-w", "ctrl-a", "ctrl-e", "ctrl-u", "ctrl-k", "alt-backspace", "Home", "End"} {
		if !strings.Contains(screen, want) {
			t.Errorf("F1 in the box lacks %q:\n%s", want, screen)
		}
	}
}
