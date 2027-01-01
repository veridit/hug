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

// selfPart is the foreman's own head of the panel (y63jfs): "🦀 crab ·
// foreman", the one place hug says who this session is.
func selfPart(self, role string, withRole bool) string {
	self, role = Clean(self), Clean(role)
	s := Icon(self) + " " + self
	if withRole && role != "" {
		s += " · " + role
	}
	return s
}

// foldedOthers lays the other members out in width, the waiting first; what
// does not fit is "+N", and no name or task id is cut. firstLevel is the
// detail the first member got (0 all, 3 icon and name), 4 when it did not fit.
func foldedOthers(others []Row, width int) (line string, firstLevel int) {
	firstLevel = 4
	const sep = " · "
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
				if i == 0 {
					firstLevel = level
				}
				break
			}
		}
		if !placed {
			more := fmt.Sprintf("+%d", len(others)-i)
			if line != "" {
				more = line + sep + more
			}
			return Truncate(more, width), firstLevel
		}
	}
	return line, firstLevel
}

// PanelFolded is the panel at rest: one line of at most width cells that
// starts with this session itself ("🦀 crab · foreman"), then the members
// other than self, the waiting first; what does not fit is "+N", and no name
// or task id is cut. When narrow the role goes first, the name never. With
// nobody else live the row is the session alone.
func PanelFolded(rows []Row, self, role string, width int) string {
	others := panelOthers(rows, self)
	const bar = " │ "
	if len(others) == 0 {
		if p := selfPart(self, role, true); Cells(p) <= width {
			return p
		}
		return Truncate(selfPart(self, role, false), width)
	}
	for _, withRole := range []bool{true, false} {
		head := selfPart(self, role, withRole) + bar
		line, level := foldedOthers(others, width-Cells(head))
		// The role goes first: kept only while the first member still shows
		// its task.
		if level <= 2 || !withRole || role == "" {
			return Truncate(head+line, width)
		}
	}
	return ""
}

// PanelOpen is the list F2 opens: this session on the first row, then one row
// per member other than self, the waiting first, a waiting member showing its
// wait instead of its check, at most a third of the screen's height in all
// (height 0: 24 rows), the last row "+N more" when members are left out.
func PanelOpen(rows []Row, self, role string, width, height int, now time.Time) []string {
	others := panelOthers(rows, self)
	if height <= 0 {
		height = 24
	}
	limit := max(height/3, 1)
	out := []string{Truncate(selfPart(self, role, true), width)}
	room := limit - 1 // rows left under the first
	if len(others) == 0 || room == 0 {
		return out
	}
	shown := others
	if len(others) > room {
		shown = others[:room-1]
	}
	var nameW, idW, dotW int
	for _, r := range shown {
		nameW, idW, dotW = max(nameW, Cells(r.Name)), max(idW, Cells(r.Task)), max(dotW, Cells(dots(r.Done, r.Total)))
	}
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

// PanelRows is the panel at rest (0rj6k2): this session's row, one row per
// member other than self, a rule over the width. Stub: red tests first.
func PanelRows(rows []Row, self, role string, width int, now time.Time) []string { return nil }

// Folded reports whether F2 has folded the rows to the one line.
func (p *PanelState) Folded() bool { return false }

// ToggleFold is F2: rows to one line and back.
func (p *PanelState) ToggleFold() bool { return false }
