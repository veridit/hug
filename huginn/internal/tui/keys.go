package tui

import (
	"strings"

	bkey "github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func binding(keys []string, label, description string) bkey.Binding {
	return bkey.NewBinding(bkey.WithKeys(keys...), bkey.WithHelp(label, description))
}

var keys = struct{ down, up, top, bottom, prev, next bkey.Binding }{
	binding([]string{"j", "down"}, "j/k ↑/↓", "move / scroll"),
	binding([]string{"k", "up"}, "k/↑", "up"),
	binding([]string{"<", "home"}, "< / Home", "top"),
	binding([]string{">", "end"}, "> / End", "bottom"),
	binding([]string{"h", "left"}, "h/←", "previous section / pane"),
	binding([]string{"l", "right"}, "l/→", "next section / pane"),
}

func hint(label, description string) bkey.Binding {
	return binding([]string{label}, label, description)
}
func (m model) keyBar() string {
	// Never wider than the terminal. A planned bar (chevj1) lays ': cmd'
	// and '? help' out first from the right and drops whole context keys
	// from the least common end; any other bar drops trailing hints and
	// shows "…" (2026-11-16: the footer ran to 75 columns at width 70). A
	// letter key is marked in its word, and neighbours sharing a last word
	// are one item (e3sevr, Jørgen 00:44-00:45): footer.go.
	bar, _ := m.renderHintsShown(m.barHints(), m.width)
	return m.withVersion(bar)
}

// cmdHelp ends every planned bar: the palette and general help, never cut.
func cmdHelp() []bkey.Binding { return []bkey.Binding{hint(":", "cmd"), hint("?", "help")} }

// listPlan is the context keys of the overview, list, board and lint,
// most common first: at most 4 (chevj1). Everything else is a row of the
// ':' palette and of '?' help (keyrows.go, helpkeys.go).
func listPlan() []bkey.Binding {
	return []bkey.Binding{hint("j/k", "move"), hint("Enter", "open"), hint("Space", "mark"), hint("/", "find")}
}

// fitBar is a planned bar that fits the width: ': cmd' and '? help' stay,
// the context keys drop whole from the least common end. Room for the
// news in the corner (a newer hug, a reload) is kept, so nothing is cut
// with "…" afterwards (withVersion).
func (m model) fitBar(ctx []bkey.Binding) []bkey.Binding {
	room := m.width
	if corner := m.corner(); corner != "" && (m.newer != "" || m.reloaded != "") {
		room -= lipgloss.Width(corner) + 3
	}
	for n := len(ctx); n > 0; n-- {
		hints := append(append([]bkey.Binding{}, ctx[:n]...), cmdHelp()...)
		if bar, _ := m.renderHintsShown(hints, 0); lipgloss.Width(bar) <= room {
			return hints
		}
	}
	return cmdHelp()
}

// barHints are the hints the key bar offers here, before any are cut.
func (m model) barHints() []bkey.Binding {
	var hints []bkey.Binding
	switch {
	case m.help:
		if m.helpTyping {
			hints = []bkey.Binding{hint("type", "find"), hint("Enter", "keep"), hint("Esc", "clear")}
			break
		}
		hints = []bkey.Binding{hint("/", "find"), hint("j/k", "scroll"), hint("</>", "ends"), hint("PgUp/PgDn", "page"), hint("Esc", "back"), hint(m.helpKey(), "close")}
		if m.prompt == "" {
			hints = append(hints, hint("q", "quit"))
		}
	case m.pendingV:
		// v waits for its view (qh9ep1): only its branches and Esc.
		// The footer above lists the branches (viewPrefix).
		hints = []bkey.Binding{hint("Esc", "cancel"), hint("?", "help")}
	case m.confirm != "":
		hints = []bkey.Binding{hint("Enter", "confirm"), hint("Esc", "cancel"), hint("?", "help"), hint("q", "quit")}
	case m.prompt == capturePrompt:
		// hjbfzd: s and c are on the line above, beside the field.
		hints = []bkey.Binding{hint("Enter", "attach"), hint("Tab", "complete"), hint("Esc", "not attached"), hint(m.helpKey(), "help")}
	case m.prompt == captureTitlePrompt:
		hints = []bkey.Binding{hint("Enter", "create and attach"), hint("Esc", "back"), hint(m.helpKey(), "help")}
	case m.picking && m.prompt == "" && !m.help:
		hints = []bkey.Binding{hint("j/k", "move"), hint("Enter", "attach here"), hint("/", "find"), hint("#", "id"), hint("Esc", "not attached")}
	case m.cgrab.active:
		hints = []bkey.Binding{hint("j/k", "move"), hint("Enter", "drop"), hint("Esc", "cancel")}
	case m.grab.active:
		// Only the keys that work while a task is grabbed (3xcesq).
		hints = []bkey.Binding{hint("j/k", "move"), hint("< >", "top/bottom"), hint("Enter", "drop"), hint("Esc", "cancel")}
	case m.yanked != "" && m.prompt == "" && !m.detail:
		hints = []bkey.Binding{hint("j/k", "select"), hint("P", "paste above"), hint("Esc", "forget "+m.yanked)}
	case m.prompt == ":":
		hints = []bkey.Binding{hint("Tab/Enter", "complete/run"), hint("↑↓ ^n/^p", "pick"), hint("Esc", "up/close"), hint(m.helpKey(), "help")}
	case m.prompt == "#":
		hints = []bkey.Binding{hint("Enter", "open"), hint("Tab", "complete"), hint("↑↓ ^n/^p", "pick"), hint("Esc", "back"), hint(m.helpKey(), "help")}
	case m.prompt == "filter":
		hints = []bkey.Binding{hint("j/k ↑↓", "pick"), hint("Enter", "add chip"), hint("!", "not"), hint("type", "narrow"), hint("Esc", "back"), hint(m.helpKey(), "help")}
	case m.prompt == "sort":
		// The filter picker's movement keys first (17w9r6): the same
		// words in both footers.
		hints = []bkey.Binding{hint("j/k ↑↓", "pick"), hint("Space", "add / flip"), hint("Enter", "apply"), hint("⌫", "remove last"), hint("Esc", "keep order"), hint(m.helpKey(), "help")}
	case m.prompt == findPrompt:
		hints = []bkey.Binding{hint("type", "find"), hint("Enter", "keep"), hint("↑↓", "match"), hint("Esc", "clear"), hint(m.helpKey(), "help")}
	case m.prompt == "/":
		hints = []bkey.Binding{hint("↑↓", "pick"), hint("Enter", "results"), hint("Tab", "keep as filter"), hint("Esc", "cancel"), hint(m.helpKey(), "help")}
	case m.boxPrompt():
		hints = []bkey.Binding{hint("Enter", "send"), hint("Alt-Enter", "new line"), hint("Ctrl-X", "editor"), hint("Esc", "cancel"), hint(m.helpKey(), "help")}
	case m.prompt == "new title" && m.newParent != "" && m.newWaiter != "":
		// kmrp2g: the small line under the prompt says where the task goes and
		// what Tab takes away.
		hints = []bkey.Binding{hint(m.inEpic(), ""), hint("Tab", "without the link"), hint("Esc", "cancel"), hint(m.helpKey(), "help")}
	case m.prompt == "new title" && m.newParent != "" && strings.HasPrefix(m.input.Prompt, "new task: "):
		hints = []bkey.Binding{hint(m.inEpic(), ""), hint("Tab", "without the epic"), hint("Esc", "cancel"), hint(m.helpKey(), "help")}
	case m.prompt != "":
		hints = []bkey.Binding{hint("Enter", "submit"), hint("Esc", "cancel"), hint(m.helpKey(), "help")}
	case m.teamVisible():
		back := "Ctrl+Q"
		if m.opts.Team != nil {
			back = m.opts.Team.Back()
		}
		return m.fitBar([]bkey.Binding{hint("Enter", "open ("+back+" back)"), hint("m", "message"), hint("Space", "peek"), hint("s", "stop")})
	case m.detail:
		hints = m.detailHints()
		if _, planned := m.detailPlan(); planned {
			return m.fitBar(hints[:len(hints)-2])
		}
	case m.resultsShown():
		// Enter's results (5cjy88): the keys that walk and leave them.
		hints = []bkey.Binding{hint("j/k", "match"), hint("Enter", "open"), hint("Esc", "all tasks"), hint("m", "move"), hint("/", "refine"), hint("?", "help"), hint("q", "quit")}
	default:
		// h/l are the panes, as Tab and Shift-Tab are (e3sevr); they,
		// N new, f filter, H/L column, o order, r request and q quit are
		// rows of the ':' palette and of ? help (chevj1).
		return m.fitBar(listPlan())
	}
	return hints
}

// withVersion ends the key bar with "hug vX.Y.Z", right-aligned and dim,
// when the hints leave room for it and two spaces. On a narrow line the
// version is dropped first: it never pushes a hint off (Jørgen, 2026-11-16).
func (m model) withVersion(bar string) string {
	corner := m.corner()
	if corner == "" {
		return bar
	}
	gap := m.width - lipgloss.Width(bar) - lipgloss.Width(corner)
	if gap < 2 && (m.newer != "" || m.reloaded != "") {
		// A newer hug, or the reload just done, is news: it takes the
		// room of the last hints (vm3vm8: the overview's bar is full).
		bar = ansi.Truncate(bar, max(0, m.width-lipgloss.Width(corner)-3), "…")
		gap = m.width - lipgloss.Width(bar) - lipgloss.Width(corner)
	}
	if gap < 2 {
		return bar
	}
	style := m.styles.dim
	if m.newer != "" {
		style = m.styles.focus // seen from across the room (mmfw71)
	}
	return bar + strings.Repeat(" ", gap) + style.Render(corner)
}

// detailHints are the keys the bar offers in the open task: its plan, then
// ': cmd' and '? help'; with a find on (4s3g5q), its own keys, as in less.
func (m model) detailHints() []bkey.Binding {
	ctx, planned := m.detailPlan()
	if !planned {
		return ctx
	}
	return append(ctx, cmdHelp()...)
}

// detailPlan is the context keys of the open task or file, most common
// first and at most 4 (chevj1), and whether the bar is planned: with a find
// on it is not (4s3g5q), and lists its own keys. Moving to another task or
// file, and Esc, are on every page; the focus's own keys come first, and j/k
// say what they move (2026-11-16, user). Take, done, drop, edit, request,
// up, the pages and the rest are palette rows (palettetree.go, keyrows.go).
func (m model) detailPlan() ([]bkey.Binding, bool) {
	t, _ := m.selected()
	if m.find.text != "" {
		hints := []bkey.Binding{hint("n", "next match"), hint("N", "previous match"), hint("/", "find again")}
		if m.glance && m.glanceMD.eligible {
			hints = append(hints, m.markdownHint())
		}
		return append(hints, hint("Esc", "clear"), hint("?", "help"), hint("q", "quit")), false
	}
	if m.glance {
		if m.glancePicture() {
			// A picture (33v71x): zoom while the terminal draws it, open
			// it in the viewer always.
			var hints []bkey.Binding
			if m.zoomable() {
				hints = append(hints, hint("+/-", "zoom"))
			}
			return append(hints, hint("n/p", "file"), hint("o", "open in "+viewerName()), hint("Esc", "back")), true
		}
		return []bkey.Binding{hint("n/p", "file"), hint("Enter", "edit"), hint("Esc", "back")}, true
	}
	var hints []bkey.Binding
	switch m.detailPane {
	case focusAcceptance:
		// j/k scroll until the list is entered with l, h or Enter (zq6pwa).
		if m.listEntered() {
			hints = append(hints, hint("j/k", "check"), hint("Space", "tick"))
		} else {
			hints = append(hints, hint("j/k", "scroll"), hint("Space", "tick"))
		}
	case focusDeps:
		hints = append(hints, m.stepHint("needs"), hint("Enter", "follow"))
	case focusLinks:
		hints = append(hints, m.stepHint("link"), hint("Enter", "follow"))
	case focusIDs:
		if _, ok := m.markedFile(t); ok {
			// A file link (zbdbtm): Space shows it in line, Enter in the
			// file frame; open in line, Esc folds it.
			if m.inline != nil {
				hints = append(hints, hint("Space/Esc", "close"), hint("Enter", "open file"))
			} else {
				hints = append(hints, hint("Space", "show"), hint("Enter", "open file"))
			}
			break
		}
		hints = append(hints, hint("j/k", "scroll"), hint("Enter", "open"))
	case focusQuestion:
		// a answers, named first: it is what the question is for (0gztsy).
		hints = append(hints, hint("a", "answer"), hint("j/k", "scroll"))
	case focusFold:
		hints = append(hints, hint("Enter", "open/fold"), hint("j/k", "scroll"))
	case focusFiles:
		hints = append(hints, m.stepHint("file"), hint("Space", "show"))
	default:
		hints = append(hints, hint("j/k", "scroll"))
		// The question asks you (3jtfw9): answering is what you do here.
		if m.forYou(t) {
			hints = append(hints, hint("a", "answer"))
		}
	}
	return append(hints, hint("n/p", "task"), hint("Esc", "back")), true
}

// stepHint is what j/k do in a list: step through its items once it is
// entered, else scroll the page (zq6pwa).
func (m model) stepHint(what string) bkey.Binding {
	if m.listEntered() {
		return hint("j/k", what)
	}
	return hint("j/k", "scroll")
}
