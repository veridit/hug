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
// WHAT THE ROWS COST, measured (probe of 26 December, pig fullscreen, 100x30,
// a floating panel of N rows at the top, NonCapturing): the panel covers the
// first N rows of every viewport. PageUp/PageDown move 20 lines and show 23
// without a panel, so N rows leave 23-N visible: up to 3 rows nothing is
// skipped. Ctrl+Up (previous prompt) puts the prompt on row 1: a panel of 2 or
// more rows hides the prompt it jumped to; Ctrl+Home covers the first N rows
// of the banner. Jorgen chose that on 1 January (0rj6k2: the rows at the top,
// a rule below; F2 folds them to the one row that hides only the blank row).
// pig does not tell an extension of PageUp, Ctrl+Up or the wheel, so the rows
// cannot fold by themselves while he scrolls.

// panelOthers are the members other than self, the ones that wait on self
// first, then the other waiting ones, then the ones that work; a stable order.
func panelOthers(rows []Row, self string) []Row {
	var out []Row
	seen := map[string]bool{} // hug team ls may name a member twice: one row each (0rj6k2)
	for _, r := range rows {
		if r.Name != self && !seen[r.Name] {
			seen[r.Name] = true
			r.Name, r.Task, r.Check, r.Wait = Clean(r.Name), Clean(r.Task), Clean(r.Check), Clean(r.Wait)
			r.Slug, r.Tags = Clean(r.Slug), cleanTags(r.Tags)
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

// PanelOpen is the list /team-panel opens: this session on the first row, then one row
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
	var slugW, tagW int
	for _, r := range shown {
		nameW, idW, dotW = max(nameW, Cells(r.Name)), max(idW, Cells(r.Task)), max(dotW, Cells(dots(r.Done, r.Total)))
		slugW, tagW = max(slugW, Cells(r.Slug)), max(tagW, Cells(tagsText(r.Tags)))
	}
	// The slug and tags join the head while 12 cells are left for the text
	// (0rj6k2): the tags go first.
	base := 2 + 1 + nameW + 2 + idW + 1 + dotW + 2
	withSlug, withTags := slugW > 0 && base+slugW+2+12 <= width, tagW > 0 && base+slugW+2+tagW+2+12 <= width
	for _, r := range shown {
		head := pad(Icon(r.Name), 2) + " " + pad(r.Name, nameW) + "  " + pad(r.Task, idW) + " " + pad(dots(r.Done, r.Total), dotW) + "  "
		if withSlug {
			head += pad(r.Slug, slugW) + "  "
			if withTags {
				head += pad(tagsText(r.Tags), tagW) + "  "
			}
		}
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

// cleanTags is the tags as they show: clean, none empty.
func cleanTags(tags []string) []string {
	var out []string
	for _, t := range tags {
		if t = Clean(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// tagsText is the first two tags as "#a #b" ("" when none); a row's tags are
// clean already.
func tagsText(tags []string) string {
	var parts []string
	for _, t := range tags[:min(len(tags), 2)] {
		parts = append(parts, "#"+t)
	}
	return strings.Join(parts, " ")
}

// waitWords is a wait in two or three words: "waits on crab", "waits".
func waitWords(wait string) string {
	switch {
	case wait == "":
		return ""
	case WaitsOn(wait) != "":
		return "waits on " + WaitsOn(wait)
	}
	return "waits"
}

// PanelRows is the panel at rest (0rj6k2, Jorgen's choice A: at the top):
// this session's row, one row per member other than self (at most three, the
// ones that wait on this session first, then "+N more"), and a rule over the
// width. A row is icon, name, task id, count, slug, tags, what it waits on,
// in columns. The wait gets the room left on its own row, cut with "…"; when
// narrow the wait is cut first, then the tags go, then the slug (the same for
// every row so the columns stay), then the wait is the word "waits"; a name,
// an id and a count never. A part is whole or left out.
func PanelRows(rows []Row, self, role string, width int) []string {
	out := []string{Truncate(selfPart(self, role, true), width)}
	others := panelOthers(rows, self)
	const most = 3
	shown := others[:min(len(others), most)]
	if len(shown) > 0 {
		out = append(out, memberRows(shown, width)...)
	}
	if len(others) > len(shown) {
		out = append(out, Truncate(fmt.Sprintf("+%d more", len(others)-len(shown)), width))
	}
	return append(out, strings.Repeat("─", max(width, 1)))
}

// memberRows lays the rows out at the fullest level that fits width: 0 slug
// and tags, 1 slug, 2 neither. A wait is not part of the level: it gets the
// room left on its own row, cut with "…" (a wait never pushes out the slug or
// the tags, crab's point on 0rj6k2). The first level where every wait has 12
// cells is the one; when none has, the last level, where a wait with under 12
// cells left is the one word "waits", and with no room for that it goes.
func memberRows(rows []Row, width int) []string {
	var lines []string
	for level := 0; level <= 2; level++ {
		lines, fits := memberLines(rows, level, width, level == 2)
		if fits {
			return lines
		}
	}
	lines, _ = memberLines(rows, 2, width, true)
	return lines
}

func memberLines(rows []Row, level, width int, last bool) ([]string, bool) {
	const minWait = 12
	var nameW, idW, cntW, slugW, tagW int
	counts := make([]string, len(rows))
	for i, r := range rows {
		id := r.Task
		if id == "" {
			id = "no task"
		}
		if r.Total > 0 {
			counts[i] = fmt.Sprintf("%d/%d", r.Done, r.Total)
		}
		nameW, idW, cntW = max(nameW, Cells(r.Name)), max(idW, Cells(id)), max(cntW, Cells(counts[i]))
		slugW, tagW = max(slugW, Cells(r.Slug)), max(tagW, Cells(tagsText(r.Tags)))
	}
	out := make([]string, len(rows))
	fits := true
	for i, r := range rows {
		id := r.Task
		if id == "" {
			id = "no task"
		}
		l := pad(Icon(r.Name), 2) + " " + pad(r.Name, nameW) + "  " + pad(id, idW) + " " + pad(counts[i], cntW)
		if level <= 1 && slugW > 0 {
			l += "  " + pad(r.Slug, slugW)
		}
		if level == 0 && tagW > 0 {
			l += "  " + pad(tagsText(r.Tags), tagW)
		}
		// The columns are padded, and the row is trimmed only after the wait
		// is added, so every wait starts in one column.
		if w := waitWords(r.Wait); w != "" {
			left := width - Cells(l) - 2
			switch {
			case left >= minWait:
				l += "  " + Truncate(w, left)
			case !last:
				fits = false
			case left >= Cells("waits"):
				l += "  waits"
			}
		}
		l = strings.TrimRight(l, " ")
		out[i] = l
		if Cells(l) > width {
			fits = false
		}
	}
	if last {
		for i := range out {
			out[i] = Truncate(out[i], width)
		}
		return out, true
	}
	return out, fits
}

// PanelState is whether the panel is open. A new session starts folded and
// nothing is kept: an open panel that stayed would hide the prompt Ctrl+Up
// jumps to.
type PanelState struct {
	mu     sync.Mutex
	open   bool
	folded bool
}

// Folded reports whether F2 has folded the rows to the one line.
func (p *PanelState) Folded() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.folded
}

// ToggleFold is F2: the rows fold to the one line and open again. With the
// list open it closes the list and shows the rows. It returns whether the
// panel is folded now.
func (p *PanelState) ToggleFold() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.open {
		p.open, p.folded = false, false
		return false
	}
	p.folded = !p.folded
	return p.folded
}

// Reset is a new session: the rows, nothing folded or open.
func (p *PanelState) Reset() {
	p.mu.Lock()
	p.open, p.folded = false, false
	p.mu.Unlock()
}

// Open reports whether the list is open.
func (p *PanelState) Open() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open
}

// Toggle is /team-panel, the list: it returns whether the panel is open now.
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
func (p *PanelState) Input(source, text string) {
	if source != "extension" {
		p.Fold()
	}
}
