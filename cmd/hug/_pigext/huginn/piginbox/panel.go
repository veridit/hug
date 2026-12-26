package piginbox

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// The coordinator's team panel (h89d0c): a floating panel at the top of pig's
// screen, drawn by pig/hug/panel.go from these pure functions.
//
// THE PANEL AT REST IS ONE ROW, never two, and that is measured, not taste
// (probe of 26 December, pig fullscreen, 100x30, a floating panel of N rows
// at the top, NonCapturing): the panel covers the first N rows of every
// viewport. PageUp/PageDown move 20 lines and show 23 without a panel, so a
// panel of N rows leaves 23-N visible: up to 3 rows nothing is skipped, 5 rows
// skip 2 lines per page that no default key reaches (the line-scroll actions
// are unbound). Ctrl+Up (previous prompt) puts the prompt on row 1 of the
// viewport (row 0 is blank): a panel of 2 or more rows hides the prompt it
// jumped to, one row hides only the blank row. Ctrl+Home covers the first N
// rows of the banner. So at rest the panel is one row; F2 opens the list, the
// user asked to look, and it folds when he sends a message, so an open panel
// never stays over the prompt Ctrl+Up jumps to.

// panelOthers are the members other than self, the ones that wait on self
// first, then the other waiting ones, then the ones that work; a stable order.
func panelOthers(rows []Row, self string) []Row {
	var out []Row
	for _, r := range rows {
		if r.Name != self {
			r.Name, r.Task, r.Check, r.Wait = Clean(r.Name), Clean(r.Task), Clean(r.Check), Clean(r.Wait)
			out = append(out, r)
		}
	}
	rank := func(r Row) int {
		switch {
		case r.Wait == "":
			return 2
		case WaitsOn(r.Wait) == self:
			return 0
		}
		return 1
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) < rank(out[j]) })
	return out
}

// WaitsOn names who a wait is on ("" when the wait does not say): "in review
// by crab" and "asked crab: why" are on crab, "waiting on a CI run" on a CI run.
func WaitsOn(wait string) string {
	switch {
	case strings.HasPrefix(wait, "in review by "):
		return strings.TrimPrefix(wait, "in review by ")
	case strings.HasPrefix(wait, "asked "):
		who, _, _ := strings.Cut(strings.TrimPrefix(wait, "asked "), ":")
		return strings.TrimSpace(who)
	case strings.HasPrefix(wait, "waiting on "):
		return strings.TrimPrefix(wait, "waiting on ")
	}
	return ""
}

// foldedItem is one member on the folded line, at a level of detail: 0 all,
// 1 without the check count, 2 icon, name and task, 3 icon and name.
func foldedItem(r Row, level int) string {
	s := Icon(r.Name) + " " + r.Name
	if level <= 2 && r.Task != "" {
		s += " " + r.Task
	}
	if level <= 1 && r.Total > 0 {
		s += fmt.Sprintf(" %d/%d", r.Done, r.Total)
	}
	if level <= 2 && r.Wait != "" {
		if on := WaitsOn(r.Wait); on != "" {
			s += " waits on " + on
		} else {
			s += " waits"
		}
	}
	return s
}

// PanelFolded is the panel at rest: one line of at most width cells that holds
// the members other than self, the waiting first; what does not fit is "+N",
// and no name or task id is cut. "" when nobody else is live.
func PanelFolded(rows []Row, self string, width int) string {
	others := panelOthers(rows, self)
	if len(others) == 0 {
		return ""
	}
	const sep = " · "
	var line string
	for i, r := range others {
		left := len(others) - i - 1
		reserve := 0
		if left > 0 {
			reserve = Cells(sep + fmt.Sprintf("+%d", left))
		}
		placed := false
		for level := 0; level <= 3; level++ {
			item := foldedItem(r, level)
			next := item
			if line != "" {
				next = line + sep + item
			}
			if Cells(next)+reserve <= width {
				line, placed = next, true
				break
			}
		}
		if !placed {
			more := fmt.Sprintf("+%d", len(others)-i)
			if line != "" {
				more = line + sep + more
			}
			return Truncate(more, width)
		}
	}
	return line
}

// PanelOpen is the list F2 opens: one row per member other than self, the
// waiting first, a waiting member showing its wait instead of its check, at
// most a third of the screen's height (height 0: 24 rows), the last row "+N
// more" when members are left out. nil when nobody else is live.
func PanelOpen(rows []Row, self string, width, height int, now time.Time) []string {
	others := panelOthers(rows, self)
	if len(others) == 0 {
		return nil
	}
	if height <= 0 {
		height = 24
	}
	limit := max(height/3, 1)
	shown := others
	if len(others) > limit {
		shown = others[:limit-1]
	}
	var nameW, idW, dotW int
	for _, r := range shown {
		nameW, idW, dotW = max(nameW, Cells(r.Name)), max(idW, Cells(r.Task)), max(dotW, Cells(dots(r.Done, r.Total)))
	}
	var out []string
	for _, r := range shown {
		head := pad(Icon(r.Name), 2) + " " + pad(r.Name, nameW) + "  " + pad(r.Task, idW) + " " + pad(dots(r.Done, r.Total), dotW) + "  "
		text := r.Check
		switch {
		case r.Wait != "":
			text = waitText(r, now, max(width-Cells(head), 1))
		case r.Task == "":
			text = "no task"
		case text != "":
		case r.Total == 0:
			text = "no checks"
		default:
			text = "all checks ticked"
		}
		out = append(out, strings.TrimRight(Truncate(head+Truncate(text, max(width-Cells(head), 1)), width), " "))
	}
	if len(shown) < len(others) {
		out = append(out, Truncate(fmt.Sprintf("+%d more", len(others)-len(shown)), width))
	}
	return out
}

// PanelState is whether the panel is open. A new session starts folded and
// nothing is kept: an open panel that stayed would hide the prompt Ctrl+Up
// jumps to.
type PanelState struct {
	mu   sync.Mutex
	open bool
}

// Open reports whether the list is open.
func (p *PanelState) Open() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open
}

// Toggle is F2 and /team-panel: it returns whether the panel is open now.
func (p *PanelState) Toggle() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.open = !p.open
	return p.open
}

// Fold closes the list.
func (p *PanelState) Fold() {
	p.mu.Lock()
	p.open = false
	p.mu.Unlock()
}

// Input is a message that reached the session; source is pig's: a message the
// user sent folds the panel, one an extension sent (hug's inbox) does not.
func (p *PanelState) Input(source string) {
	if source != "extension" {
		p.Fold()
	}
}
