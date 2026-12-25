package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/veridit/hug/huginn/internal/task"
)

// Moving an acceptance check (sz4vk6), as a task is moved in a list (3xcesq):
// m grabs the check marked >, j/k move it on screen with nothing written,
// Enter writes the move once (hug task set ID --move-check N --to M --expect
// TEXT, the same store write), Esc puts it back. J and K stay what they are
// on the page: scrolling.
type checkGrab struct {
	active   bool
	path, id string
	text     string // the check as grabbed: the move names it (--expect)
	from     int    // its place when grabbed, 0-based
	cur      int    // its place now on screen
}

// grabbedPlace is where the check that stood at old (0-based) stands while
// from is on screen at cur: the same shift the store makes.
func grabbedPlace(from, cur, old int) int {
	switch {
	case old == from:
		return cur
	case from < cur && old > from && old <= cur:
		return old - 1
	case from > cur && old >= cur && old < from:
		return old + 1
	}
	return old
}

// grabbedView is t as the page draws it while a check is grabbed: the checks
// in their on-screen order, and what asks about a check by number following
// it, so a question stays under its own check.
func (m model) grabbedView(t task.Task) task.Task {
	g := m.cgrab
	n := len(t.Acceptance)
	// After a reload with fewer checks the grab may point past the list:
	// the page is then drawn as it is.
	if !g.active || t.Path != g.path || n == 0 || g.from < 0 || g.from >= n || g.cur < 0 || g.cur >= n {
		return t
	}
	view := t
	view.Acceptance = make([]task.Acceptance, len(t.Acceptance))
	for i, a := range t.Acceptance {
		view.Acceptance[grabbedPlace(g.from, g.cur, i)] = a
	}
	view.Questions = append([]task.AskedQuestion(nil), t.Questions...)
	for i, q := range view.Questions {
		if q.Check >= 1 && q.Check <= len(t.Acceptance) {
			view.Questions[i].Check = grabbedPlace(g.from, g.cur, q.Check-1) + 1
		}
	}
	view.Fields = map[string]string{}
	for k, v := range t.Fields {
		view.Fields[k] = v
	}
	for _, k := range []string{"asked_check", "waiting_ask_check"} {
		if n, err := strconv.Atoi(strings.TrimSpace(t.Fields[k])); err == nil && n >= 1 && n <= len(t.Acceptance) {
			view.Fields[k] = strconv.Itoa(grabbedPlace(g.from, g.cur, n-1) + 1)
		}
	}
	return view
}

// startCheckGrab grabs the check marked > (m, with the checks focused).
func (m *model) startCheckGrab() {
	t, ok := m.selected()
	if !ok || len(t.Acceptance) == 0 {
		m.message = "no acceptance checks to move"
		return
	}
	if len(t.Acceptance) == 1 {
		m.message = "one check: nothing to move it past"
		return
	}
	n := min(m.acceptance, len(t.Acceptance)-1)
	m.cgrab = checkGrab{active: true, path: t.Path, id: t.ID, text: t.Acceptance[n].Text, from: n, cur: n}
	m.acceptance = n
	m.message = fmt.Sprintf("moving check %d: j/k move it · Enter drops it · Esc cancels", n+1)
	m.syncDetail()
	m.showMarked()
}

// cancelCheckGrab puts the grabbed check back where it was.
func (m *model) cancelCheckGrab() {
	g := m.cgrab
	m.cgrab = checkGrab{}
	m.acceptance = g.from
	m.syncDetail()
	m.showMarked()
	m.message = "move cancelled; nothing changed"
}

func (m model) updateCheckGrab(k string) (tea.Model, tea.Cmd) {
	t, ok := m.selected()
	if !ok || t.Path != m.cgrab.path {
		m.cgrab = checkGrab{}
		return m, nil
	}
	last := len(t.Acceptance) - 1
	move := func(to int) {
		m.cgrab.cur = max(0, min(last, to))
		m.acceptance = m.cgrab.cur
		m.syncDetail()
		m.showMarked() // the whole row, wrapped lines and all, stays in view
	}
	switch k {
	case "j", "down":
		move(m.cgrab.cur + 1)
	case "k", "up":
		move(m.cgrab.cur - 1)
	case "g", "home":
		move(0)
	case "G", "end":
		move(last)
	case "enter":
		m.dropCheckGrab(t)
	case "esc":
		m.cancelCheckGrab()
	default:
		m.message = fmt.Sprintf("moving check %d: j/k move it · Enter drops it · Esc cancels", m.cgrab.cur+1)
	}
	return m, nil
}

// dropCheckGrab writes the move with one commit, or nothing when the check
// is where it started. The store refuses it, saying what the check reads
// now, when someone else changed that check meanwhile.
func (m *model) dropCheckGrab(t task.Task) {
	g := m.cgrab
	m.cgrab = checkGrab{}
	if g.cur == g.from {
		m.acceptance = g.from
		m.syncDetail()
		m.message = "dropped where it was; nothing changed"
		return
	}
	release := m.hold()
	r, err := m.store.MoveCheck(g.id, g.from+1, g.cur+1, g.text)
	release()
	if err != nil {
		m.refresh(t.Path)
		m.acceptance = min(g.from, max(0, len(alphaOrAll(m, t.Path))-1))
		m.syncDetail()
		m.message = "check not moved: " + err.Error()
		return
	}
	commitFailed := false
	if r.Changed && m.opts.Commit != nil {
		if e := m.opts.Commit("hug task set " + g.id + " --move-check " + strconv.Itoa(g.from+1) + " --to " + strconv.Itoa(g.cur+1)); e != nil {
			m.message, commitFailed = e.Error(), true
		}
	}
	m.refresh(r.Task.Path)
	m.detailPane, m.acceptance = focusAcceptance, g.cur
	m.syncDetail()
	m.showMarked()
	if !commitFailed {
		m.message = fmt.Sprintf("check %d is now %d: %s", g.from+1, g.cur+1, oneLine(g.text))
	}
}

// alphaOrAll is the number of checks the task at path has now.
func alphaOrAll(m *model, path string) []task.Acceptance {
	for _, x := range m.all {
		if x.Path == path {
			return x.Acceptance
		}
	}
	return nil
}
