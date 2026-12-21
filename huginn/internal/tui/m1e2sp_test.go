package tui

import (
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// m1e2sp: N typed before the start's first board lands opens the new task's
// page. A load that began before N is dropped (the write reloaded, so its
// gen is old) and leaves pickPane set; the next load, the watcher's after
// the write, then picked the pane again under the open page: the crumb read
// 'overview › IN PROGRESS › ID · now NEXT UP'. The page keeps its pane.
func TestFirstBoardLandingKeepsTheOpenPagesPane(t *testing.T) {
	t.Parallel()
	s := &task.Store{Root: t.TempDir()}
	for _, o := range []task.NewOptions{
		{Title: "Doing task", Goal: "g", Purpose: "p", Principle: "p", Acceptance: []string{"a"}},
		{Title: "Todo task", Goal: "g", Purpose: "p", Principle: "p", Acceptance: []string{"a"}},
	} {
		if _, err := s.New(o); err != nil {
			t.Fatal(err)
		}
	}
	ts, err := s.Tasks()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Take(ts[0].ID, "tester"); err != nil {
		t.Fatal(err)
	}
	r := newSlowRefresh()
	m := newModel(s, Options{User: "tester", NoWatch: true, Initial: &Initial{}, Refresh: r.fn(s)})
	stale := loadedMsg{loadSnapshot(m.store, m.loads, m.closes, m.opts.Lint), m.gen}
	m = press(m, "N", "Fresh", "enter", "enter")
	if !m.detail {
		t.Fatalf("after N: no page open")
	}
	pane := m.pane
	next, _ := m.Update(stale) // the first load, begun before N: dropped
	m = next.(model)
	next, _ = m.Update(loadedMsg{loadSnapshot(m.store, m.loads, m.closes, m.opts.Lint), m.gen})
	after := next.(model)
	if !after.detail || after.pane != pane {
		t.Fatalf("after the watcher's load: detail %v pane %d, want the page open in pane %d", after.detail, after.pane, pane)
	}
}

// A pane the reader chose before the first board lands stays chosen: l moves
// to the next section, and the board that then arrives does not pick again.
func TestFirstBoardLandingKeepsAPaneTheReaderChose(t *testing.T) {
	t.Parallel()
	s := &task.Store{Root: t.TempDir()}
	if _, err := s.New(task.NewOptions{Title: "Todo task", Goal: "g", Purpose: "p", Principle: "p", Acceptance: []string{"a"}}); err != nil {
		t.Fatal(err)
	}
	r := newSlowRefresh()
	m := newModel(s, Options{User: "tester", NoWatch: true, Initial: &Initial{}, Refresh: r.fn(s)})
	m = press(m, "h")
	chosen := m.pane
	if chosen == sectionNext {
		t.Fatalf("h left the pane at %d: the test needs a pane that is not the first pick", chosen)
	}
	next, _ := m.Update(loadedMsg{loadSnapshot(m.store, m.loads, m.closes, m.opts.Lint), m.gen})
	after := next.(model)
	if after.pane != chosen {
		t.Fatalf("after the first board: pane %d, want the chosen %d", after.pane, chosen)
	}
}
