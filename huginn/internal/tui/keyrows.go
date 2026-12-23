package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Key rows (chevj1, crab kaskyc): the keys the bar no longer names, each a
// row of the ':' palette with its key. A row runs by sending its key
// through the keyboard's own handler, so it can never behave differently,
// and shows only where its key does something. They come after the global
// commands, so typing 'd' still finds done first.

type keyRow struct {
	word, key, desc string
	avail           func(m model) bool
}

func inRows(m model) bool   { return !m.detail }
func inTask(m model) bool   { return m.detail && !m.glance }
func inAny(model) bool      { return true }
func inDetail(m model) bool { return m.detail }

// inRing is a task page with somewhere for h/l to go, or a list with panes.
func inRing(m model) bool {
	if m.glance {
		return false
	}
	if !m.detail {
		return m.paneCount() > 1
	}
	t, _ := m.selected()
	return len(m.focusRing(t)) > 1
}

// inZoom is a picture the terminal draws: + - 0 act on it.
func inZoom(m model) bool { return m.glance && m.glancePicture() && m.zoomable() }

// inMarkdown is a Markdown file shown in the file frame.
func inMarkdown(m model) bool { return m.glance && m.glanceMD.eligible }

var keyRows = []keyRow{
	{"next section", "l", "Focus the next section", inRing},
	{"previous section", "h", "Focus the previous section", inRing},
	{"next column", "L", "Mark the next column", inRows},
	{"previous column", "H", "Mark the previous column", inRows},
	{"order", "o", "Order by the marked column; again flips it", inRows},
	{"up to the epic", "u", "Up one level, as Esc does", inDetail},
	{"next heading", "L", "Jump to the next heading; a tall section opens", inTask},
	{"previous heading", "H", "Jump to the previous heading", inTask},
	{"page down", "J", "Scroll half a page down", inTask},
	{"page up", "K", "Scroll half a page up", inTask},
	{"find", "/", "Find in this page or file; n / N step the matches", inDetail},
	{"raw source", "M", "Markdown: raw source / formatted text", inMarkdown},
	{"zoom in", "+", "Zoom the picture in, a step from fit", inZoom},
	{"zoom out", "-", "Zoom the picture out", inZoom},
	{"fit", "0", "Fit the picture to the frame", inZoom},
	{"quit", "q", "Leave hug", inAny},
}

// keyRowCompletions are the key rows whose words start with what is typed.
func (m model) keyRowCompletions(value string) []completion {
	value = strings.ToLower(strings.TrimLeft(value, " "))
	var out []completion
	for _, r := range keyRows {
		if r.avail(m) && strings.HasPrefix(r.word, value) {
			out = append(out, completion{value: r.word, description: r.desc, key: r.key})
		}
	}
	return out
}

// keyRowNamed is the available key row the typed line names whole.
func (m model) keyRowNamed(value string) (keyRow, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	for _, r := range keyRows {
		if r.word == value && r.avail(m) {
			return r, true
		}
	}
	return keyRow{}, false
}

// run presses the row's key: the key arrives as the next message, so the
// keyboard's own handler takes it, with the palette already closed.
func (r keyRow) run() tea.Cmd {
	return func() tea.Msg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(r.key)} }
}
