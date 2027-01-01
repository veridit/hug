package tui

import (
	"maps"
	"strconv"

	"github.com/veridit/hug/huginn/internal/task"
)

// detailPlace is a task page left by following an id, a dependency or a
// link, and where on it the focus and the scroll were (vw1y3s, Jørgen
// 2026-12-19): Esc comes back to the row it left, so walking an epic's
// children is Enter, Esc, Tab, Enter, not a scroll down each time.
type detailPlace struct {
	path                                     string
	pane, acceptance, dependency, link, idAt int
	file, question, fold, yOffset            int
	unfolded                                 map[string]bool
	// entered: j/k stepped through the list with the focus (yd8wd1).
	entered bool
	// focused names what had the focus (focusKey), so a page whose rows
	// changed meanwhile is not left with the focus on another row.
	focused string
}

// placeOf is where the open page's focus and scroll are now, for path.
func (m *model) placeOf(path string) detailPlace {
	t, _ := m.selected()
	return detailPlace{
		path: path, pane: m.detailPane, acceptance: m.acceptance, dependency: m.dependency,
		link: m.link, idAt: m.idAt, file: m.file, question: m.question, fold: m.fold,
		yOffset: m.viewport.YOffset, unfolded: maps.Clone(m.unfolded), entered: m.entered, focused: m.focusKey(t),
	}
}

// focusKey names the row with the focus on t's page: the pane, its place,
// and for an id, a dependency or a link the task it names.
func (m model) focusKey(t task.Task) string {
	k := strconv.Itoa(m.detailPane) + "|"
	switch m.detailPane {
	case focusIDs:
		if s, ok := m.markedStop(t); ok {
			return k + s.where + "|" + strconv.Itoa(s.index) + "|" + s.shown
		}
	case focusDeps:
		if m.dependency >= 0 && m.dependency < len(t.Dependencies) {
			return k + t.Dependencies[m.dependency].Ref
		}
	case focusLinks:
		if ls := m.links(t); m.link >= 0 && m.link < len(ls) {
			return k + ls[m.link].ID
		}
	}
	return k + strconv.Itoa(m.ringAt(m.focusRing(t)))
}

// restorePlace opens p's page as it was left. When that row is gone (the
// page changed meanwhile), the page opens as a fresh one does.
func (m *model) restorePlace(p detailPlace) {
	m.startFocus()
	m.detailPane, m.acceptance, m.dependency, m.link, m.idAt = p.pane, p.acceptance, p.dependency, p.link, p.idAt
	m.file, m.question, m.fold, m.entered = p.file, p.question, p.fold, p.entered
	if p.unfolded != nil {
		m.unfolded = maps.Clone(p.unfolded)
	}
	m.syncDetail()
	if t, ok := m.selected(); !ok || m.ringAt(m.focusRing(t)) < 0 || m.focusKey(t) != p.focused {
		m.unfolded = nil
		m.startFocus()
		m.syncDetail()
		m.openTop()
		return
	}
	m.viewport.SetYOffset(p.yOffset)
}
