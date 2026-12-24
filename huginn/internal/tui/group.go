package tui

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// Tag headings (0r39a5, Jørgen 2026-12-02 19:32Z, 19:37Z, 19:40Z; crab
// 01:00Z): rows that share a tag sit under it, always, in every section;
// there is no grouping to choose. In a run of rows (a section's rows in
// no epic block, or one epic's children) a tag on 2 or more of them gets
// a heading, "#docs  [2]", standing where its first row stands, its rows
// right under it in their order. A row with several shared tags goes
// under the one the most rows of the run share, tie a-z, never by the
// order hug.toml lists (19:37Z: that confused him); the next heading is
// counted from the rows left. A tag on one row makes no heading.
//
// Epics are no grouping either (s7yrr1): an epic's row heads its
// children that are in the same pane, drawn under it with ├ and └;
// children whose epic is elsewhere hang from a dim line naming it and
// where it is. Inside an epic's block its children get tag headings by
// the same rule, a level down:
//
//	  #docs  [2]
//	  ·d0c5aa   ├ ui · Docs one
//	  ·d0c5ab   └ Docs two
//	  ·gem59b   Launch
//	  ·d5y5q0   ├ Launch posts
//	            └ #ui  [2]
//	  ·ppvj03     ├ Launch mail
//	  ·k8j0n3     └ Launch site
//
// Headings and epic lines are not tasks: paneIndices stays the tasks,
// paneRows adds the headings, encoded as headRow(h) = -(h+2) so that -1
// stays "no row". No heading is a cursor stop and none folds.

// groupedRows is one section's rows under their headings.
type groupedRows struct {
	rows  []int // task rows as indices into visible, headings as headRow(h)
	tasks []int // the task rows, in the order drawn
	heads []groupHead
	// tree is a row's tree mark before its title: "├" or "└" under its
	// epic or tag heading (s7yrr1, 0r39a5), "│ ├" and the like a level
	// down (under a tag heading inside an epic's block).
	tree map[int]string
	// under is the tags of the heading a row is drawn under, which its own
	// tags leave out (the heading says them; vszsg6).
	under map[int][]string
	// liftID and liftDays name the task age lifted (yh3hpt), NEXT UP's
	// first row: its stage cell says how long it has waited.
	liftID   string
	liftDays int
}

// groupHead is a line that heads rows: a tag shared by count rows, or an
// epic whose children are here when the epic is not.
type groupHead struct {
	// tags are the tags every row under the heading has, in the order a
	// row shows them (vszsg6); none for a plan or epic line.
	tags  []string
	count int
	// mark is a tag heading's tree mark inside an epic's block ("├" or
	// "└"); "" for one at the top of the section.
	mark string
	// epic is set on an epic's line (s7yrr1): its children are in this
	// section and it is not (in another section, closed, or not
	// matched). The line names it and where it is.
	epic string
	// plan marks the plan's heading (pyb4x1): the list view's first rows.
	plan bool
	// release is a RELEASES heading's tag (75mxf3): count tickets drawn
	// under it, asked of them asked to the viewer.
	release string
	asked   int
}

func headRow(h int) int   { return -(h + 2) }
func headOf(row int) int  { return -row - 2 }
func isHead(row int) bool { return row < -1 }

// tagItem is one entry of a run after tagNest: one unit on its own (tag
// ""), or the units under a tag heading.
type tagItem struct {
	tags  []string
	units []int
}

// tagNest is the tag rule over a run of n units in their order (0r39a5):
// tags(u) are unit u's tags (none for a unit that is no row, such as an
// epic's block). Repeatedly, among the units not yet under a heading, the
// tag the most share (tie a-z) gets a heading over them, until no tag is
// on 2. The items keep the run's order: a heading stands where its first
// unit stands.
func tagNest(n int, tags func(u int) []string) []tagItem {
	under := make([]string, n)
	for {
		count := map[string]int{}
		for u := range n {
			if under[u] != "" {
				continue
			}
			seen := map[string]bool{}
			for _, tg := range tags(u) {
				if tg = oneLine(tg); tg != "" && !seen[tg] {
					seen[tg] = true
					count[tg]++
				}
			}
		}
		best := ""
		for tg, c := range count {
			if c > count[best] || c == count[best] && tg < best {
				best = tg
			}
		}
		if count[best] < 2 {
			break
		}
		for u := range n {
			if under[u] == "" && slices.ContainsFunc(tags(u), func(tg string) bool { return oneLine(tg) == best }) {
				under[u] = best
			}
		}
	}
	var out []tagItem
	at := map[string]int{}
	for u := range n {
		tg := under[u]
		if tg == "" {
			out = append(out, tagItem{units: []int{u}})
			continue
		}
		if i, ok := at[tg]; ok {
			out[i].units = append(out[i].units, u)
			continue
		}
		at[tg] = len(out)
		out = append(out, tagItem{tags: []string{tg}, units: []int{u}})
	}
	// The heading names every tag all its units have (vszsg6), not only
	// the one that grouped them: the first unit's tags that the others
	// have too, its chosen tag among them.
	for i := range out {
		if len(out[i].tags) == 0 {
			continue
		}
		var shared []string
		for _, tg := range tags(out[i].units[0]) {
			tg = oneLine(tg)
			if tg == "" || slices.Contains(shared, tg) {
				continue
			}
			if !slices.ContainsFunc(out[i].units[1:], func(u int) bool {
				return !slices.ContainsFunc(tags(u), func(x string) bool { return oneLine(x) == tg })
			}) {
				shared = append(shared, tg)
			}
		}
		out[i].tags = shared
	}
	return out
}

// nest is tagNest with each heading's tags in the order a row shows them.
func (m model) nest(n int, tags func(u int) []string) []tagItem {
	items := tagNest(n, tags)
	for i := range items {
		m.orderTags(items[i].tags)
	}
	return items
}

// epicKey is the epic whose block t is drawn in (s7yrr1): its own id for
// an epic (one that is itself a child, which lint flags, heads its own
// children: never two deep), its epic's id for a child, "" for neither.
func (m model) epicKey(t task.Task) string {
	if m.epics[strings.ToLower(t.ID)] {
		return t.ID
	}
	return m.epicOf[t.Path]
}

// buildGroups lays out raw, a section's rows in their order (s7yrr1,
// 0r39a5): a block per epic, where its first row stands, the epic's row
// on top (or, when the epic has no row in raw, a line naming it), its
// children after; the rows in no block under tag headings by tagNest, and
// each block's children too, one level down.
func (m model) buildGroups(raw []int) groupedRows {
	g := groupedRows{rows: []int{}, tasks: []int{}, tree: map[int]string{}, under: map[int][]string{}}
	// The plan (pyb4x1) leads the list view: its tasks under a PLAN heading,
	// each numbered by its place in the whole plan, in that order; they are
	// in no epic block or tag heading below.
	if m.view == "list" {
		at := map[string]int{}
		for n, id := range task.PlanIDsOf(m.all) {
			at[strings.ToLower(id)] = n + 1
		}
		var planned []int
		var rest []int
		for _, i := range raw {
			if at[strings.ToLower(m.visible[i].ID)] > 0 {
				planned = append(planned, i)
			} else {
				rest = append(rest, i)
			}
		}
		if len(planned) > 0 {
			sort.SliceStable(planned, func(a, b int) bool {
				return at[strings.ToLower(m.visible[planned[a]].ID)] < at[strings.ToLower(m.visible[planned[b]].ID)]
			})
			g.heads = append(g.heads, groupHead{plan: true, count: len(planned)})
			g.rows = append(g.rows, headRow(len(g.heads)-1))
			for _, i := range planned {
				g.tree[i], g.under[i] = strconv.Itoa(at[strings.ToLower(m.visible[i].ID)])+".", []string{task.PlanTag}
				g.rows, g.tasks = append(g.rows, i), append(g.tasks, i)
			}
			raw = rest
		}
	}
	// Age (yh3hpt): the task next lifts leads NEXT UP, in no epic block or
	// tag heading below, with no tree mark; its stage cell says how long it
	// has waited.
	if m.view == "overview" {
		if i, days, ok := m.liftedRow(raw); ok {
			g.liftID, g.liftDays = strings.ToLower(m.visible[i].ID), days
			g.rows, g.tasks = append(g.rows, i), append(g.tasks, i)
			rest := make([]int, 0, len(raw))
			for _, r := range raw {
				if r != i {
					rest = append(rest, r)
				}
			}
			raw = rest
		}
	}
	var order []string // blocks by first row: an epic id, or "#i" for a loose row
	members := map[string][]int{}
	head := map[string]int{} // the epic's own row in raw
	loose := map[string]int{}
	for _, i := range raw {
		t := m.visible[i]
		e := m.epicKey(t)
		key := e
		if e == "" {
			key = "#" + strconv.Itoa(i)
			loose[key] = i
		}
		if _, ok := members[key]; !ok {
			order = append(order, key)
			members[key] = nil
		}
		if e != "" && strings.EqualFold(t.ID, e) {
			head[key] = i
			continue
		}
		members[key] = append(members[key], i)
	}
	task := func(i int) {
		g.rows = append(g.rows, i)
		g.tasks = append(g.tasks, i)
	}
	heading := func(h groupHead) {
		g.heads = append(g.heads, h)
		g.rows = append(g.rows, headRow(len(g.heads)-1))
	}
	mark := func(n, of int) string {
		if n == of-1 {
			return "└"
		}
		return "├"
	}
	block := func(key string) {
		kids := members[key]
		if i, ok := head[key]; ok {
			task(i)
		} else {
			heading(groupHead{epic: key, count: len(kids)})
		}
		items := m.nest(len(kids), func(u int) []string { return m.visible[kids[u]].Labels })
		for n, it := range items {
			last := mark(n, len(items))
			if len(it.tags) == 0 {
				g.tree[kids[it.units[0]]] = last
				task(kids[it.units[0]])
				continue
			}
			heading(groupHead{tags: it.tags, count: len(it.units), mark: last})
			lead := "│ "
			if last == "└" {
				lead = "  "
			}
			for k, u := range it.units {
				i := kids[u]
				g.tree[i], g.under[i] = lead+mark(k, len(it.units)), it.tags
				task(i)
			}
		}
	}
	items := m.nest(len(order), func(u int) []string {
		if i, ok := loose[order[u]]; ok {
			return m.visible[i].Labels
		}
		return nil // an epic's block: its own row heads it, never a tag
	})
	for _, it := range items {
		if len(it.tags) == 0 {
			if i, ok := loose[order[it.units[0]]]; ok {
				task(i)
			} else {
				block(order[it.units[0]])
			}
			continue
		}
		heading(groupHead{tags: it.tags, count: len(it.units)})
		for k, u := range it.units {
			i := loose[order[u]]
			g.tree[i], g.under[i] = mark(k, len(it.units)), it.tags
			task(i)
		}
	}
	return g
}

// grouped is section p's rows under headings, built once per set of rows.
func (m model) grouped(p int) groupedRows {
	build := func(p int) groupedRows {
		if m.view == "overview" && p == sectionReleases {
			return m.buildReleaseGroups(m.rawPane(p))
		}
		return m.buildGroups(m.rawPane(p))
	}
	if m.panes == nil {
		return build(p)
	}
	return m.panes.groupsOf(m.visibleGen, m.view, p, build)
}

// paneRows is what section p draws, top to bottom: its tasks, epics
// heading their children, and when grouped the headings between them.
func (m model) paneRows(p int) []int {
	if m.view == "overview" && p == sectionReleases && p != m.pane {
		return m.grouped(p).headRows() // one line per release until the cursor opens it (75mxf3)
	}
	return slices.Clip(m.grouped(p).rows)
}

// headRows is the heading rows alone.
func (g groupedRows) headRows() []int {
	out := []int{}
	for _, r := range g.rows {
		if isHead(r) {
			out = append(out, r)
		}
	}
	return out
}

// buildReleaseGroups lays out RELEASES (75mxf3): a heading per release,
// newest first, and the tasks whose newest release it is under it with
// ├ and └. A task is drawn once, under its newest release; it is a member
// of the older ones too (hug task ls --release TAG lists them).
func (m model) buildReleaseGroups(raw []int) groupedRows {
	g := groupedRows{rows: []int{}, tasks: []int{}, tree: map[int]string{}, under: map[int][]string{}}
	by := map[string][]int{}
	var tags []string
	for _, i := range raw {
		tag := task.NewestRelease(m.visible[i])
		if _, ok := by[tag]; !ok {
			tags = append(tags, tag)
		}
		by[tag] = append(by[tag], i)
	}
	sort.SliceStable(tags, func(a, b int) bool { return task.TagAfter(tags[a], tags[b]) })
	for _, tag := range tags {
		asked := 0
		for _, i := range by[tag] {
			if m.forYou(m.visible[i]) {
				asked++
			}
		}
		g.heads = append(g.heads, groupHead{release: tag, count: len(by[tag]), asked: asked})
		g.rows = append(g.rows, headRow(len(g.heads)-1))
		for k, i := range by[tag] {
			g.tree[i] = "└"
			if k < len(by[tag])-1 {
				g.tree[i] = "├"
			}
			g.rows, g.tasks = append(g.rows, i), append(g.tasks, i)
		}
	}
	return g
}

// stop says whether row r of section p is one the cursor stops on: a
// task. No heading is (0r39a5): a tag heading or an epic's line only
// says what the rows under it share.
func (m model) stop(_, r int) bool { return !isHead(r) }

// paneTotal is how many tasks section p has.
func (m model) paneTotal(p int) int {
	if m.view == "overview" && p == sectionReleases {
		return len(m.grouped(p).heads) // releases, not their tasks
	}
	return len(m.rawPane(p))
}

// rowCursor is the row section p marks: the task under the cursor in the
// focused section, the remembered task elsewhere.
func (m model) rowCursor(p int) int {
	if p == m.pane {
		return m.cursor
	}
	if m.view == "overview" && p == sectionReleases {
		return -1 // its closed lines hold no task
	}
	return m.memoCursor(p)
}

// groupingRefused answers ': grouping' (0r39a5, crab 01:00Z): there is
// nothing to choose.
func (m *model) groupingRefused() bool {
	m.message = "grouping is automatic: rows sharing a tag sit under it, inside and outside an epic\nfix: : tag NAME (keep one tag's tasks)"
	return false
}

// headText draws heading row r of section p, width cells wide: a tag
// heading, dim, "#docs #api  [2]" in the id column (in an epic's block, in the
// title column after its tree mark); or an epic's line.
func (m model) headText(r, p, width int, _ bool) string {
	h := m.grouped(p).heads[headOf(r)]
	if h.epic != "" {
		return m.epicLine(h, width)
	}
	lead := strings.Repeat(" ", rowHead)
	if h.release != "" {
		text := h.release + "  " + plural(h.count, "ticket")
		if h.asked > 0 {
			text += fmt.Sprintf(" · %d asked to you", h.asked)
		}
		return fit(lead+m.styles.dim.Render(text), width)
	}
	if h.mark != "" {
		lead += strings.Repeat(" ", idCell) + m.styles.dim.Render(h.mark+" ")
	}
	count := fmt.Sprintf("  [%d]", h.count)
	if h.plan {
		return fit(lead+m.styles.dim.Render("PLAN"+count), width)
	}
	room := max(0, width-ansi.StringWidth(lead)-len(count)-1)
	return fit(lead+m.styles.dim.Render(ansi.Truncate(tagWords(h.tags), room, "…")+count), width)
}

// shownTasks is the "a–b shown" of rows start to end: tasks counted,
// headings not. ok is false when no task row is shown.
func shownTasks(rows []int, start, end int) (a, b int, ok bool) {
	for _, r := range rows[:start] {
		if !isHead(r) {
			a++
		}
	}
	b = a
	for _, r := range rows[start:end] {
		if !isHead(r) {
			b++
		}
	}
	return a + 1, b, b > a
}

// shownLabel is the section title's " · a–b shown" when rows are hidden.
func shownLabel(rows []int, start, end int) string {
	if end-start >= len(rows) {
		return ""
	}
	a, b, ok := shownTasks(rows, start, end)
	if !ok {
		return " · scrolled"
	}
	return shownText(a-1, b)
}

// epicLine draws the line over children whose epic has no row in the
// section (s7yrr1): "   gem59b   Launch · IN PROGRESS", dim, its id in
// the id column and its title in the title column, so the children's tree
// marks sit under the title's first letter (2xz3cp). Where the epic is
// follows (placeName), or "not shown" when the filters hide it.
func (m model) epicLine(h groupHead, width int) string {
	where := ""
	if t, ok := m.taskByID(h.epic); ok {
		if !m.shown(t) {
			where = "not shown"
		} else if name, _ := m.placeName(t); name != "" {
			where = name
		} else {
			where = t.State
		}
	}
	title := oneLine(m.epicTitle[strings.ToLower(h.epic)])
	if where != "" {
		title += " · " + where
	}
	return m.idTitleRow("", m.styles.dim.Render(fit(oneLine(h.epic), idCell-1)), "", m.styles.dim.Render(ansi.Truncate(title, max(0, width-rowHead-idCell), "…")), width)
}

// placeCell is where t belongs, before its text: "└gem59b" for an epic
// that is itself a child (lint flags it: it heads its own block, so it
// keeps its epic), else "" (kx2ndm): a child drawn under its epic leaves
// the epic out (s7yrr1). Groups are tags now (0r39a5), shown as tags.
func (m model) placeCell(t task.Task) string {
	if e := m.epicOf[t.Path]; e != "" && m.epics[strings.ToLower(t.ID)] {
		return "└" + e
	}
	return ""
}

// treeCols is c with row i's tree mark in section p ("├", "└", "│ ├"
// ...) when it is drawn under its epic or a tag heading (s7yrr1, 0r39a5),
// and the tag of that heading, which the row's tags leave out.
func (m model) treeCols(c rowCols, p, i int) rowCols {
	g := m.grouped(p)
	c.tree, c.under = g.tree[i], g.under[i]
	return c
}

// stickyHeads are the heading rows that head the group of the task row at
// start of indices (section p) when those headings are above the window
// (2qbtmw): a ├/└ row never hangs from nothing, so the headings are drawn
// above it, dim, like the rest of the group's lines. The epic line, and
// the tag heading too when the row sits under one inside an epic's block;
// nil for a row with no tree mark or a heading. Under an epic that is a
// task row of the section, its own row is the line (a task index).
func (m model) stickyHeads(p int, indices []int, start int) []int {
	return m.grouped(p).stickyAbove(indices, start)
}

// stickyIn is stickyHeads when lines lines have room for them and the
// row: on a section squeezed to its first row the headings give way.
func (m model) stickyIn(p int, indices []int, start, lines, sel int) []int {
	h := m.stickyHeads(p, indices, start)
	if len(h) == 0 || len(h)+m.heightOf(indices[start], sel) > lines {
		return nil
	}
	return h
}

func (g groupedRows) stickyAbove(indices []int, start int) []int {
	if start <= 0 || start >= len(indices) {
		return nil
	}
	r := indices[start]
	if isHead(r) || g.tree[r] == "" {
		return nil
	}
	var out []int
	k := start - 1
	if tags := g.under[r]; len(tags) > 0 {
		for ; k >= 0; k-- {
			if x := indices[k]; isHead(x) {
				if h := g.heads[headOf(x)]; slices.Equal(h.tags, tags) {
					break
				}
			} else if g.tree[x] == "" {
				return nil
			}
		}
		if k < 0 {
			return nil
		}
		out = append(out, indices[k])
		if g.heads[headOf(indices[k])].mark == "" {
			return out
		}
		k--
	}
	for ; k >= 0; k-- {
		x := indices[k]
		if !isHead(x) {
			if g.tree[x] == "" {
				// The epic's own row, above the window: it is the line too.
				return append([]int{x}, out...)
			}
			continue
		}
		h := g.heads[headOf(x)]
		if h.epic != "" {
			return append([]int{x}, out...)
		}
		if h.mark == "" {
			return nil
		}
	}
	return nil
}

// liftedRow is the row of raw that task.Lift picks (yh3hpt), the one next
// offers first: the same rule over the shown tasks, in NEXT UP's terms.
func (m model) liftedRow(raw []int) (int, int, bool) {
	if m.aging == nil || len(raw) == 0 || !m.inSection(m.visible[raw[0]], sectionNext) {
		return 0, 0, false
	}
	shown := map[string]int{}
	for _, i := range raw {
		shown[strings.ToLower(m.visible[i].ID)] = i
	}
	t, days, ok := task.Lift(m.all, *m.aging, task.Now(), func(t task.Task) bool {
		_, in := shown[strings.ToLower(t.ID)]
		return in && !m.epics[strings.ToLower(t.ID)]
	})
	if !ok {
		return 0, 0, false
	}
	return shown[strings.ToLower(t.ID)], max(days, 1), true
}

// plural is "1 ticket", "2 tickets".
func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// hiddenSection says overview section p is not drawn: RELEASES while no
// shown task has shipped (75mxf3), so a board with no release keeps its
// sections and rows as they were. Tab and the pane keys skip it too.
func (m model) hiddenSection(p int) bool {
	return m.view == "overview" && p == sectionReleases && len(m.rawPane(p)) == 0
}

// releaseLines says section sec draws RELEASES as its release lines alone:
// every row is a heading, so no heading waits for a task under it.
func (m model) releaseLines(sec int) bool {
	return m.view == "overview" && sec == sectionReleases && sec != m.pane
}
