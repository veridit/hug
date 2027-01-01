package tui

import (
	"fmt"
	"github.com/charmbracelet/lipgloss"
	"github.com/veridit/hug/internal/sharefile"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/glamour"
	gansi "github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/veridit/hug/huginn/internal/task"
)

var htmlComments = regexp.MustCompile(`(?s)<!--.*?(?:-->|$)`)

func cleanMarkdown(s string) string { return htmlComments.ReplaceAllString(safe(s), "") }

// literalAngles escapes every "<" that markdown would read as an HTML tag
// or autolink, so a note like "git worktree add --detach <dir> <rev>" shows
// as written instead of losing <dir> and <rev> as raw HTML (heype5). Code
// spans and fenced blocks are left alone: there "<" is already literal and
// a backslash would show.
func literalAngles(s string) string {
	var b strings.Builder
	fence := ""
	for i, line := range strings.Split(s, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		trimmed := strings.TrimLeft(line, " ")
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
			b.WriteString(line)
			continue
		}
		if len(line)-len(trimmed) < 4 && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")) {
			fence = trimmed[:3]
			b.WriteString(line)
			continue
		}
		for j := 0; j < len(line); j++ {
			c := line[j]
			switch {
			case c == '\\' && j+1 < len(line):
				b.WriteString(line[j : j+2]) // already escaped
				j++
			case c == '`':
				// A code span runs to the next run of as many backticks.
				run := j
				for run < len(line) && line[run] == '`' {
					run++
				}
				ticks := line[j:run]
				if end := strings.Index(line[run:], ticks); end >= 0 {
					stop := run + end + len(ticks)
					b.WriteString(line[j:stop])
					j = stop - 1
				} else {
					b.WriteString(ticks)
					j = run - 1
				}
			case c == '<' && j+1 < len(line) && tagStart(line[j+1]):
				b.WriteString(`\<`)
			default:
				b.WriteByte(c)
			}
		}
	}
	return b.String()
}

func tagStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '/' || c == '!' || c == '?'
}

// All inputs are values: file formatting can run off the UI thread without
// reading the model or sharing its mutable terminal renderer (tmz060).
func renderMarkdown(s string, width int, dark bool, profile termenv.Profile) string {
	s = cleanMarkdown(s)
	if strings.TrimSpace(s) == "" {
		return ""
	}
	style := styles.DarkStyleConfig
	accent := "#00bfff"
	codeFg, codeBg := "#c9d6e3", "#1a2630"
	if !dark {
		style = styles.LightStyleConfig
		accent = "#006c9c"
		codeFg, codeBg = "#2b3a48", "#e8eef3"
	}
	zero := uint(0)
	style.Document.Margin = &zero
	style.Document.BlockPrefix = ""
	style.Document.BlockSuffix = ""
	style.Heading.Color = &accent
	// Heading styles are copied, never mutate package defaults.
	style.H1.Prefix = ""
	style.H2.Prefix = ""
	style.H3.Prefix = ""
	style.H4.Prefix = ""
	style.H5.Prefix = ""
	style.H6.Prefix = ""
	style.H1.Color = &accent
	style.H2.Color = &accent
	style.H3.Color = &accent
	// Code reads as code without shouting (8bsx4y): a light blue-grey on a
	// faint background, no padding, no red (red is for blocked and lint),
	// and no syntax colours in blocks, which bring red back.
	style.Code.StylePrimitive = gansi.StylePrimitive{Color: &codeFg, BackgroundColor: &codeBg}
	style.CodeBlock.Chroma = nil
	style.CodeBlock.StylePrimitive = gansi.StylePrimitive{Color: &codeFg, BackgroundColor: &codeBg}
	style.CodeBlock.Margin = &zero
	renderer, err := glamour.NewTermRenderer(glamour.WithStyles(style), glamour.WithWordWrap(max(1, width-2)), glamour.WithColorProfile(profile))
	if err != nil {
		return wrap(s, width)
	}
	out, err := renderer.Render(literalAngles(s))
	if err != nil {
		return wrap(s, width)
	}
	// Without syntax colours glamour ends a code block with its reset on a
	// line of its own, which shows as an extra blank line: keep it on the
	// block's last line.
	out = strings.ReplaceAll(out, "\n\x1b[0m\n", "\x1b[0m\n")
	out = strings.TrimSuffix(out, "\n\x1b[0m")
	return strings.Trim(out, "\n")
}

// stageLineStyle is the colour of a task's stage line in its detail: the
// calm depends colour (zhvkmj check 6: not red), else dim; a wait on a
// thing is calm (zhvkmj, crab 02:52).
// What waits on you has no stage line: its question is in the details.
func (m model) stageLineStyle(t task.Task) lipgloss.Style {
	if m.stageOf(t) == "depends" {
		return m.styles.status["depends"]
	}
	return m.styles.dim
}

// detailTitle is the task's own row under the rule, drawn as the board
// draws a row (hhh5fp): its id in the id column, "└" before the title when
// the task is in an epic, the title bold. Page focus shows as a ▸ in the
// gutter, so it reads without colour too.
func (m model) detailTitle(t task.Task) string {
	title := oneLine(t.Title)
	w := m.marked(t)(stopTitle, 0)
	tree := ""
	if oneLine(t.Parent) != "" {
		tree = "└"
	}
	room := m.width - idCell - ansi.StringWidth(tree) - 1
	text := m.styleMarked(fit(markPlain(title, w, false), max(0, room)), w, m.styles.normal.Bold(true))
	return m.pageTitleRow(oneLine(t.ID), m.styles.idCell, m.detailPane == focusPage, tree, text, m.width)
}

// pageTitleRow is idTitleRow for the task page (2ps3d8, Jørgen 2026-12-24):
// the id starts in column 1, no gutter. Focus is a ▸ in the cell after the
// id, so it reads without colour too.
func (m model) pageTitleRow(id string, idStyle lipgloss.Style, focus bool, tree, title string, width int) string {
	// Trimmed before it is styled: colour codes would hide the padding and
	// push the ▸ away from the id.
	row := idStyle.Render(strings.TrimRight(fit(strings.TrimSpace(id), idCell-1), " "))
	if focus {
		row += m.styles.focus.Render("▸")
	}
	row += strings.Repeat(" ", max(1, idCell-lipgloss.Width(row)))
	if tree != "" {
		row += m.styles.dim.Render(tree + " ")
	}
	return fit(row+title, width)
}

// idTitleRow is the row the board draws for a task or an epic (s7yrr1,
// hhh5fp): the gutter (rowHead cells), the id in its idCell cells, the tree
// mark and a space when there is one, then the title, width cells wide.
// Every part arrives styled; the board's epic line and the task page's
// title block both draw it here.
func (m model) idTitleRow(gutter, id, tree, title string, width int) string {
	row := gutter + strings.Repeat(" ", max(0, rowHead-lipgloss.Width(gutter)))
	row += id + strings.Repeat(" ", max(1, idCell-lipgloss.Width(id)))
	if tree != "" {
		row += m.styles.dim.Render(tree + " ")
	}
	return fit(row+title, width)
}

// epicRow is the epic's row over the task's own (hhh5fp), dim as the
// board's epic line is: "" for a task in no epic. Its id is the stop one
// Tab away from the title (4bwcgp), marked ▸ in the gutter where it stands.
func (m model) epicRow(t task.Task) string {
	p := oneLine(t.Parent)
	if p == "" {
		return ""
	}
	idStyle, focus := m.styles.dim, false
	if marked, ok := m.markedStop(t); ok && marked.where == stopParent {
		idStyle, focus = m.styles.selected, true
	}
	title := ""
	if e, ok := m.taskByID(p); ok {
		title = m.styles.dim.Render(fit(oneLine(e.Title), max(0, m.width-idCell)))
	}
	return m.pageTitleRow(p, idStyle, focus, "", title, m.width)
}

func (m model) detailHeader(t task.Task) []string {
	title := m.tintFindTitle(m.detailTitle(t))
	badges := []string{m.styles.status[m.boardState(t)].Bold(true).Render("[" + oneLine(task.StageLabel(m.boardState(t))) + "]")}
	if _, mine := m.askedOf(t); mine {
		// One word, no question text: the question shows once, in the
		// details (0gztsy, crab 01:06).
		badges = append(badges, m.styles.forYou.Bold(true).Render("["+oneLine(m.taskStage(t))+"]"))
	}
	// An unset type or priority shows no badge, not "[]" (2026-11-16, user).
	if v := oneLine(t.Type); v != "" {
		badges = append(badges, m.styles.kind[t.Type].Render("["+v+"]"))
	}
	if v := oneLine(t.Priority); v != "" {
		badges = append(badges, m.styles.priority[t.Priority].Render("["+v+"]"))
	}
	owner := "assigned:" + strings.Join(t.Assignee, ", ")
	switch {
	case len(t.Assignee) == 0 && t.Model == "":
		owner = "unassigned"
	case len(t.Assignee) == 0 || len(t.Assignee) == 1 && t.Assignee[0] == t.Model:
		// Taken without a name: the model is the assignee, shown once,
		// with the effort it runs at (jr55s8).
		owner = "assigned:" + t.ModelLabel()
	case t.Model != "":
		owner += " · " + t.ModelLabel()
	}
	// Where the work happens (x1t1t1): the branch it was taken on.
	if b := oneLine(t.Branch); b != "" && owner != "unassigned" {
		owner += " · " + b
	}
	badges = append(badges, m.styles.accent.Render(oneLine(owner)))
	// A finished task no separate review counted (33yvtg), said here and in
	// hug task ls; done was not refused for it.
	if task.NotReviewed(t) {
		badges = append(badges, m.styles.dim.Render("not reviewed"))
	}
	mark := m.marked(t)
	// context: the badges, the dates, the stage and any finding; then the
	// subject, right above the rule that opens the details
	// (header-spec.md bands, Jørgen 00:03).
	var lines []string
	lines = append(lines, strings.Split(wrap(strings.Join(badges, "  "), m.width), "\n")...)
	lines = append(lines, m.styles.dim.Render("created "+oneLine(t.Created)+" · updated "+oneLine(t.Updated)+" · "+oneLine(t.Slug)+m.tagSuffix(t)))
	if warning, fix, ok := m.headFinding(t); ok {
		// Broken is a problem (red); advice only is dim (zhvkmj).
		style := m.styles.dim
		if m.headProblems(t)[0].Severity() == task.Broken {
			style = m.styles.problem
		}
		for i, l := range []string{warning, fix} {
			w := mark(stopFinding, i)
			lines = append(lines, m.styleMarked(fit(markPlain(l, w, false), m.width), w, style))
		}
	}
	lines = append(lines, m.questionLines(t)...)
	// A dim rule above the subject too, so it stands out (Jørgen 00:04):
	// breadcrumb, context, rule, subject, rule, details.
	lines = append(lines, m.styles.dim.Render(strings.Repeat("─", m.width)))
	if epic := m.epicRow(t); epic != "" {
		lines = append(lines, epic)
	}
	lines = append(lines, title)
	// What it waits on, the board's second line under the title (zpywwm,
	// Jørgen 2026-12-24: reverses the question shown once, 0gztsy), with
	// the words the board uses and since at the right.
	if line := m.pageNote(t); line != "" {
		lines = append(lines, line)
	}
	return lines
}

// pageNote is the board's note line for t under the page's title, hung
// from the title as the board hangs it: "" for a task with none.
func (m model) pageNote(t task.Task) string {
	marked := ""
	if stop, ok := m.markedStop(t); ok && stop.where == stopStage {
		marked = stop.shown // the id the cursor is on: the one change to the line
	}
	return m.noteLine(t, m.width, m.pageNoteLead(t), marked)
}

// pageNoteLead is what stands before the status line's └ on the page.
func (m model) pageNoteLead(t task.Task) string {
	lead := strings.Repeat(" ", idCell)
	if oneLine(t.Parent) != "" {
		lead += "  "
	}
	return lead
}

// tagSuffix is the task's tags on the created line: " · #docs #ui", the
// words the board writes (vszsg6); "" for a task with none.
func (m model) tagSuffix(t task.Task) string {
	if tags := m.tagText(t, nil); tags != "" {
		return " · " + tags
	}
	return ""
}

// headProblems are the findings the header shows for t: what the last
// edit broke first, then the rest in line order.
func (m model) headProblems(t task.Task) []task.Finding {
	var problems []task.Finding
	seen := map[string]bool{}
	var fresh []task.Finding
	if nt, fs, ok := m.noticeTask(); ok && nt.Path == t.Path {
		fresh = fs
	}
	for _, f := range append(fresh, m.findings...) {
		if f.Path == t.Path && !seen[f.Problem] {
			seen[f.Problem] = true
			problems = append(problems, f)
		}
	}
	return problems
}

// headFinding is the header's finding: what is wrong, on which line,
// then the fix on its own line so a long problem never cuts it off
// (rx74bp). ok is false when t has none.
func (m model) headFinding(t task.Task) (warning, fix string, ok bool) {
	problems := m.headProblems(t)
	if len(problems) == 0 {
		return "", "", false
	}
	f := problems[0]
	warning = "⚠ "
	if f.Line > 0 {
		warning += fmt.Sprintf("line %d: ", f.Line)
	}
	warning += oneLine(f.Problem)
	if len(problems) > 1 {
		warning += fmt.Sprintf(" (+%d more findings)", len(problems)-1)
	}
	return warning, "  fix: " + oneLine(f.FixLine()), true
}

// asked is the question t asks the viewer: what it asks, who asked,
// when, and the check it is about (0 for none). ok is false when t asks
// the viewer nothing.
type asked struct {
	stage, what, by, at string
	check               int
	// n is the question's number on the task (q2adr8), 0 for a stage
	// question with none (design, review, an ask written before q2adr8).
	n int
	// several: the task asks the viewer more than one, so each says its
	// number.
	several bool
	// file is the task file the question asks you to look at (--show,
	// else one its text names), "" for none. It is a link line under the
	// question; Enter shows it in the file frame (qcq3tm).
	file string
	// slot is the place the question holds in the order shown to the
	// person (s789h7): oldest first until an agent orders them.
	slot task.Slot
}

// askedOf is the first question t asks the viewer, the oldest.
func (m model) askedOf(t task.Task) (asked, bool) {
	all := m.askedAll(t)
	if len(all) == 0 {
		return asked{}, false
	}
	return all[0], true
}

// askedAll is every open question t asks the viewer, in the order shown
// (q2adr8: an agent asks one question per ask; each has its own answer).
func (m model) askedAll(t task.Task) []asked {
	if !m.forYou(t) {
		return nil
	}
	if g := m.taskStage(t); (g == "asked" || t.State == "todo") && len(t.Questions) > 0 {
		if g != "asked" {
			g = "asked" // a plain ask (yphbra): the block shows no stage word
		}
		var out []asked
		for _, q := range task.OpenQuestions(t) {
			if !m.isMe(q.To) {
				continue
			}
			a := asked{stage: g, what: q.Text, by: q.By, at: q.At, n: q.N, slot: task.SlotOf(t.ID, q), file: m.questionPictureOf(t, q.Show, q.Text)}
			if n := q.Check; n >= 1 && n <= len(t.Acceptance) && !t.Acceptance[n-1].Checked {
				a.check = n
			}
			out = append(out, a)
		}
		sort.SliceStable(out, func(i, j int) bool { return out[i].slot.Before(out[j].slot) })
		for i := range out {
			out[i].several = len(out) > 1
		}
		return out
	}
	q, _ := m.stageQuestion(t)
	q.slot = task.SlotFrom(t.ID, q.at, "", q.n)
	return []asked{q}
}

// blockQuestions are the questions t asks the viewer that name no check:
// each a block at the top of the details, a stop of its own.
func (m model) blockQuestions(t task.Task) []asked {
	var out []asked
	for _, q := range m.askedAll(t) {
		if q.check == 0 {
			out = append(out, q)
		}
	}
	return out
}

// checkQuestion is the question t asks the viewer about check n (1-based).
func (m model) checkQuestion(t task.Task, n int) (asked, bool) {
	for _, q := range m.askedAll(t) {
		if q.check == n {
			return q, true
		}
	}
	return asked{}, false
}

// stageQuestion is the one question the stage's fields ask.
func (m model) stageQuestion(t task.Task) (asked, bool) {
	q := asked{stage: m.taskStage(t)}
	switch q.stage {
	case "design":
		q.what, q.by, q.at = t.Fields["design_question"], t.Fields["design_asked_by"], t.Fields["design_since"]
	case "waiting":
		_, q.what = m.waitingFor(t)
		q.by, q.at = t.Fields["waiting_asked_by"], t.Fields["waiting_since"]
	case "asked":
		q.what, q.by, q.at = t.Fields["asked_what"], t.Fields["asked_by"], t.Fields["asked_since"]
		if n, err := strconv.Atoi(strings.TrimSpace(t.Fields["asked_check"])); err == nil && n >= 1 && n <= len(t.Acceptance) && !t.Acceptance[n-1].Checked {
			// A ticked check carries no question (qsqhpe: a tick is the
			// answer); one asked before the tick shows as its own block.
			q.check = n
		}
	case "review":
		q.what, q.by, q.at = "review it: approve, or say what to change", strings.Join(t.Assignee, ", "), t.Fields["review_since"]
	}
	if q.stage == "review" {
		q.file = m.questionPicture(t, q.stage, "")
	} else {
		q.file = m.questionPicture(t, q.stage, q.what)
	}
	return q, true
}

// questionLines are the header's line for an answer its asker has not
// read yet. The question itself is in the details, once (0gztsy).
func (m model) questionLines(t task.Task) []string {
	var out []string
	if a := t.Answer; a != nil && m.isMe(a.For) {
		// Every line of the answer, verbatim (41hhgn check 8): the first
		// after who answered, the rest under it. An id in it is marked
		// where it stands (0ga6m0).
		w := m.marked(t)(stopAnswer, 0)
		lines := strings.Split(strings.TrimRight(safe(a.Text), "\n"), "\n")
		for i, l := range lines {
			if marked := markPlain(l, w, false); marked != l {
				lines[i] = marked // the first only
				break
			}
		}
		out = append(out, m.styleMarked(fit(fmt.Sprintf("✓ %s answered %s: %s", oneLine(a.By), answeredWhat(*a), lines[0]), m.width), w, m.styles.accent))
		for _, l := range lines[1:] {
			out = append(out, m.styleMarked(fit("  "+l, m.width), w, m.styles.accent))
		}
		out = append(out, m.styles.dim.Render(fit("  unread by "+oneLine(a.For), m.width)))
	}
	return out
}

// fileLink is the dim line under a question that names its file
// (qcq3tm, Jørgen: "the file as a link"): never the file drawn on the
// page; Enter on the question shows it in the file frame.
func (m model) fileLink(q asked, indent string) []string {
	if q.file == "" {
		return nil
	}
	return []string{m.styles.dim.Render(fit(indent+"→ "+oneLine(q.file)+" · Enter shows", m.width))}
}

// askedBy is the dim line under a question: who asked, how long ago, and
// a to answer, or the open answer box. indent hangs it under the text.
func (m model) askedBy(q asked, indent string) []string {
	var by []string
	if q.several {
		by = append(by, "question "+strconv.Itoa(q.n))
	}
	if q.by != "" {
		by = append(by, oneLine(q.by))
	}
	if s := strings.TrimPrefix(since(q.at), " · "); s != "" {
		by = append(by, s+" ago")
	}
	if m.prompt == answerPrompt && q.n == m.answerN {
		// Typed right under the question (Jørgen 11:45), not in the footer;
		// under the one it answers when there are several (q2adr8).
		out := []string{}
		if len(by) > 0 {
			out = append(out, m.styles.dim.Render(fit(indent+"└ "+strings.Join(by, " · "), m.width)))
		}
		for _, l := range m.answerLines() {
			out = append(out, indent+strings.TrimPrefix(l, answerIndent))
		}
		return out
	}
	line := indent + "└ "
	if len(by) > 0 {
		line += strings.Join(by, " · ") + " · "
	}
	return []string{fit(m.renderMarks(line+mk("a")+"nswer", m.styles.dim), m.width)}
}

// questionBlock is the questions that name no check, at the top of the
// details, each drawn as a check row is (0gztsy, crab 01:06): "? " and the
// question whole, wrapped, never cut; who asked under it. The focused one
// carries the > and the highlight a focused check has. Several questions
// (q2adr8) are several blocks, each its own stop and its own answer.
func (m model) questionBlock(t task.Task) []string {
	var out []string
	for k, q := range m.blockQuestions(t) {
		if k > 0 {
			out = append(out, "")
		}
		focused := m.detailPane == focusQuestion && m.question == k
		pointer := gutterHold
		if focused {
			pointer = ">"
		}
		prefix := pointer + " ? "
		indent := strings.Repeat(" ", lipgloss.Width(prefix))
		w := m.marked(t)(stopQuestion, k)
		// Drawn as Markdown (88zt0k): bold, code and lists show as such. The
		// text is rendered after the room the prefix takes is left, and the
		// ids marked in the rendered text, as the Goal's are.
		room := m
		room.width = max(10, m.width-len(indent)+2) // glamour wraps two short of it
		rendered := strings.Trim(m.markStyled(room.questionMarkdown(questionText(q)), w, false), "\n")
		var lines []string
		for i, l := range strings.Split(rendered, "\n") {
			l = strings.TrimRight(l, " ")
			if i == 0 {
				lines = append(lines, prefix+l)
			} else {
				lines = append(lines, indent+l)
			}
		}
		label := strings.Join(lines, "\n")
		// Calm (kg07bt): the text in the normal colour, the ? alone amber,
		// the > alone drawn as the cursor (hhh5fp check 8).
		label = m.styleAsking(label, "", m.styles.normal, focused)
		out = append(append(append(out, label), m.fileLink(q, indent)...), m.askedBy(q, indent)...)
	}
	return out
}

// withoutMarkdownMarks is s without the marks that only make sense drawn:
// the stars of bold and the backticks of code, the words kept (3jnpdq).
func withoutMarkdownMarks(s string) string {
	return strings.NewReplacer("**", "", "`", "").Replace(s)
}

// repeatsCheck says question q is its check's text again (k954pk): the
// check row already shows it, so only the asker line goes under it. The
// compare is exact, after trimming; a different text still shows.
func repeatsCheck(q asked, a task.Acceptance) bool {
	what := strings.TrimSpace(q.what)
	return what != "" && (what == strings.TrimSpace(a.Text) || what == checkText(a))
}

// questionText is a question's text as its block shows it: the stage
// first unless it is a plain ask.
func questionText(q asked) string {
	text := strings.TrimSpace(q.what)
	if q.stage != "asked" {
		text = q.stage + ": " + text
	}
	return text
}

// checkText is a check's text as its row shows it: one line, and a
// struck check's decision after it (sfa8w4).
func checkText(a task.Acceptance) string {
	text := oneLine(cleanMarkdown(a.Text))
	if a.Struck {
		why := "not relevant: " + oneLine(a.Reason)
		if a.StruckBy != "" {
			why += ", " + oneLine(a.StruckBy)
		}
		if a.StruckOn != "" {
			why += ", " + oneLine(a.StruckOn)
		}
		text += " (" + why + ")"
	}
	return text
}

// sectionText is the text of every section called name, as the detail
// draws it. A file with both "## Details" and the old "## Relevant
// details" (hxqqdp) shows both, the Details text first, as hug task show.
func sectionText(sections []detailSection, name string) string {
	var out []string
	for _, old := range []bool{false, true} {
		for _, s := range sections {
			if s.name == name && s.old == old && strings.TrimSpace(s.text) != "" {
				out = append(out, s.text)
			}
		}
	}
	return strings.Join(out, "\n")
}

// otherSection: a section the detail draws as written, in file order,
// after the Files, not in a place of its own.
func otherSection(name string) bool {
	for _, n := range task.DescriptionSections {
		if strings.ToLower(n) == name {
			return false
		}
	}
	return !contains([]string{"description", "acceptance", "dependencies", "notes", "history", "requests", "questions", "sessions", "reviews"}, name)
}

type detailSection struct {
	name, text string
	old        bool // headed by the name before 8a0ybb ("Relevant details")
}

// doc is t's parsed file: from the last reload, or read now and kept until
// the next one (with Options.Lint a reload parses no file, 44w1ev).
func (m model) doc(t task.Task) *task.Document {
	if d := m.docs[t.Path]; d != nil || m.docs == nil {
		return d
	}
	b, e := sharefile.ReadFile(filepath.Join(m.store.Root, filepath.FromSlash(t.Path)))
	if e != nil {
		return nil
	}
	d := task.Parse(t.Path, b)
	m.docs[t.Path] = d
	return d
}

// sections are t's file split into its sections, as the page draws them
// (worked out once per file: pageMemo).
func (m model) sections(t task.Task) []detailSection { return m.facts(t).sections }

func parseSections(t task.Task, d *task.Document) []detailSection {
	if d == nil {
		return []detailSection{{name: "description", text: cleanMarkdown(t.Goal)}}
	}
	raw := strings.Split(strings.ReplaceAll(cleanMarkdown(string(d.Bytes())), "\r\n", "\n"), "\n")
	start := 0
	if len(raw) > 0 && raw[0] == "---" {
		for i := 1; i < len(raw); i++ {
			if raw[i] == "---" {
				start = i + 1
				break
			}
		}
	}
	out := []detailSection{{name: "description"}}
	fence := ""
	for _, line := range raw[start:] {
		trimmed := strings.TrimLeft(line, " ")
		if len(line)-len(trimmed) <= 3 && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")) {
			if fence == "" {
				n := 0
				for n < len(trimmed) && trimmed[n] == trimmed[0] {
					n++
				}
				fence = trimmed[:n]
			} else if strings.HasPrefix(trimmed, fence) && strings.TrimSpace(strings.TrimPrefix(trimmed, fence)) == "" {
				fence = ""
			}
		}
		if fence == "" && strings.HasPrefix(line, "## ") {
			name, old := strings.ToLower(strings.TrimSpace(line[3:])), false
			switch name {
			case "goal":
				name = "description"
			case "relevant details":
				// The name before 8a0ybb: the same section (task.OldDetails).
				name, old = "details", true
			case "depends on":
				name = "dependencies"
			case "acceptance criteria":
				name = "acceptance"
			}
			out = append(out, detailSection{name: name, old: old})
			continue
		}
		out[len(out)-1].text += line + "\n"
	}
	return out
}

// Detail focus: the page scrolls, or one list (acceptance checks or
// dependencies) has a selection that j/k step through. Exactly one place
// shows focus: the task id in the tab bar for the page, else the focused
// section's heading (2026-11-16, user).
const (
	focusPage = iota
	focusAcceptance
	focusDeps
	focusLinks // the task:ID references in the text (xxvm6t)
	focusFiles // the files in the task's folder (zgr01t)
	focusIDs   // a task id marked in the header, Children or Notes (4bwcgp)
	// focusQuestion: the question a task asks you that names no check, at
	// the top of the details (0gztsy). One that names a check is focused
	// on that check.
	focusQuestion
	// focusFold: a long section's heading, folded to one line until Enter
	// opens it (8a0ybb).
	focusFold
)

// startFocus is the focus a freshly opened task gets: the question it
// asks you, on its check or its own block, whatever file it names
// (qcq3tm); else its checks when it has any, otherwise the page.
func (m *model) startFocus() {
	m.acceptance, m.dependency, m.link, m.file, m.idAt, m.fold = 0, 0, 0, 0, 0, 0
	m.entered = false                                 // a page opens with no list entered: j/k scroll (zq6pwa)
	m.unfolded, m.jumped, m.jump = nil, nil, jumpAt{} // a new page opens with its tall sections folded (8a0ybb, qs6xxh)
	m.glance, m.glanceHead, m.glanceBody = false, "", ""
	m.glanceReturn = nil
	m.glanceRepo, m.glanceSection, m.inline = "", "", nil
	m.find = findState{} // a find is the page's: a new page starts without (4s3g5q)
	m.detailPane = focusPage
	t, ok := m.selected()
	if !ok {
		return
	}
	// Where the reader's answer goes (0gztsy): the check the question is
	// about, or the question itself.
	// The section that holds the opening focus stays open, however tall
	// (qs6xxh): the reader lands on it.
	defer func() {
		if m.detailPane == focusAcceptance {
			if m.unfolded == nil {
				m.unfolded = map[string]bool{}
			}
			m.unfolded["acceptance"] = true
		}
	}()
	if q, mine := m.askedOf(t); mine {
		m.focusOn(t, q)
		return
	}
	if len(t.Acceptance) > 0 {
		m.detailPane = focusAcceptance
	}
}

// focusOn puts the focus on question q: on the check it is about, else
// on its own block.
func (m *model) focusOn(t task.Task, q asked) {
	if q.check > 0 {
		m.detailPane, m.acceptance = focusAcceptance, q.check-1
		return
	}
	m.detailPane, m.question = focusQuestion, 0
	for k, b := range m.blockQuestions(t) {
		if b.n == q.n {
			m.question = k
		}
	}
}

// myQuestions are the open questions t asks the viewer in page order: the
// blocks at the top, then those on a check, by check (hhh5fp check 7).
func (m model) myQuestions(t task.Task) []asked {
	out := m.blockQuestions(t)
	var onCheck []asked
	for _, q := range m.askedAll(t) {
		if q.check > 0 {
			onCheck = append(onCheck, q)
		}
	}
	sort.SliceStable(onCheck, func(i, j int) bool { return onCheck[i].check < onCheck[j].check })
	return append(out, onCheck...)
}

// jumpQuestion is Q: the focus goes to the question after the focused one
// (the first when none is focused), in page order, around the end, and the
// page scrolls to show the question with its answer action (hhh5fp check
// 7). No section needs opening: a list that asks something is never
// folded by size (workTall).
func (m *model) jumpQuestion() {
	t, ok := m.selected()
	if !ok || m.glance {
		return // a shown file has no questions to go to
	}
	qs := m.myQuestions(t)
	if len(qs) == 0 {
		m.message = "no open question for you on this task"
		return
	}
	next := 0
	if cur, ok := m.focusedQuestion(t); ok {
		for i, q := range qs {
			if q.n == cur.n && q.check == cur.check && q.what == cur.what {
				next = (i + 1) % len(qs)
				// A focused question out of view is shown first, not passed.
				// A block taller than the view counts as shown once its first
				// line is: Q must not stay on it.
				if s, _, ok := m.markedBlock(); ok && (s < m.viewport.YOffset || s >= m.viewport.YOffset+m.viewport.Height) {
					next = i
				}
			}
		}
	}
	q := qs[next]
	m.focusOn(t, q)
	m.entered = false
	m.syncDetail()
	m.showMarked()
}

// focusedQuestion is the question asked of you where the focus is: the
// focused block, or the focused check's question.
func (m model) focusedQuestion(t task.Task) (asked, bool) {
	switch m.detailPane {
	case focusQuestion:
		if bs := m.blockQuestions(t); m.question >= 0 && m.question < len(bs) {
			return bs[m.question], true
		}
	case focusAcceptance:
		return m.checkQuestion(t, m.acceptance+1)
	}
	return asked{}, false
}

// focusStop is one place the detail's focus ring stops: a pane, and for
// a list of ids (dependencies, links, ids in the header, Children or
// Notes) which one.
type focusStop struct{ pane, index int }

// focusRing is every place h/l and Tab/Shift-Tab stop in t's detail, in
// reading order (e3sevr, Jørgen 23:28: Tab = l, Shift-Tab = h, one ring):
// the ids in the header, the page, the ids in the title and the
// description, the checks and the ids in them, each dependency, each
// child, each link, the files, and the ids in the text below (0ga6m0).
// Enter opens a stop that is an id.
func (m model) focusRing(t task.Task) []focusStop {
	stops := m.idStops(t)
	var ring []focusStop
	ids := func(where ...string) {
		for k, s := range stops {
			if contains(where, s.where) {
				ring = append(ring, focusStop{focusIDs, k})
			}
		}
	}
	// The header, then the title (the page stop), the details top down;
	// an id stands where idStops found it (0ga6m0).
	ids(stopParent, stopFinding, stopAnswer)
	ring = append(ring, focusStop{focusPage, 0})
	ids(stopTitle, stopStage)
	// A section folded by size is a heading stop in place of its items
	// (qs6xxh); its items are none while folded.
	folds := m.folds(t)
	shut := func(key string) bool { return m.sectionShut(t, key) }
	head := func(key string) bool {
		if k := foldIndex(folds, key); k >= 0 && folds[k].generic {
			ring = append(ring, focusStop{focusFold, k})
			return true
		}
		return false
	}
	for k := range m.blockQuestions(t) {
		ring = append(ring, focusStop{focusQuestion, k})
	}
	ids(stopQuestion, stopText)
	// Details after the Principle (hya1st): short, its ids; long, its
	// heading, then its ids while open.
	if len(folds) > 0 && folds[0].key == "details" {
		ring = append(ring, focusStop{focusFold, 0})
	}
	ids(stopDetails)
	head("acceptance")
	if len(t.Acceptance) > 0 && !shut("acceptance") {
		ring = append(ring, focusStop{focusAcceptance, 0})
	}
	if !shut("acceptance") {
		ids(stopCheck, stopAsked)
	}
	head("dependencies")
	for i := range t.Dependencies {
		if shut("dependencies") {
			break
		}
		ring = append(ring, focusStop{focusDeps, i})
		for k, s := range stops {
			if s.where == stopDepNote && s.index == i {
				ring = append(ring, focusStop{focusIDs, k})
			}
		}
	}
	if !shut("dependencies") {
		ids(stopWait, stopDependents)
	}
	head("children")
	if !shut("children") {
		ids(stopChildren)
	}
	head("links")
	for i, l := range m.links(t) {
		if shut("links") {
			break
		}
		if !l.Missing { // an id that is no task is not a stop
			ring = append(ring, focusStop{focusLinks, i})
		}
	}
	head("files")
	if len(m.filesOf(t)) > 0 && !shut("files") {
		ring = append(ring, focusStop{focusFiles, 0})
	}
	for i, s := range m.sections(t) {
		if key := "section:" + s.name; otherSection(s.name) && (!head(key) || !shut(key)) {
			for k, st := range stops {
				if st.where == stopSection && st.index == i {
					ring = append(ring, focusStop{focusIDs, k})
				}
			}
		}
	}
	head("requests")
	if !shut("requests") {
		ids(stopRequest, stopResolved)
	}
	// The long sections, folded (8a0ybb): each heading a stop, and the
	// ids in one only while it is open (idStops scans no folded text).
	for k, f := range folds {
		if f.key == "details" || f.generic {
			continue // after the Principle, above; a generic one stands in its place
		}
		ring = append(ring, focusStop{focusFold, k})
		ids(f.stop)
	}
	return ring
}

// ringAt is where the focus is in ring, or -1.
func (m model) ringAt(ring []focusStop) int {
	for k, s := range ring {
		if s.pane != m.detailPane {
			continue
		}
		switch s.pane {
		case focusDeps:
			if s.index == m.dependency {
				return k
			}
		case focusLinks:
			if s.index == m.link {
				return k
			}
		case focusIDs:
			if s.index == m.idAt {
				return k
			}
		case focusQuestion:
			if s.index == m.question {
				return k
			}
		case focusFold:
			if s.index == m.fold {
				return k
			}
		default:
			return k
		}
	}
	return -1
}

// cycleFocus moves focus one stop along the ring: l and Tab forward (step
// 1), h and Shift-Tab back (-1), around the end.
func (m *model) cycleFocus(step int) {
	t, ok := m.selected()
	if !ok {
		return
	}
	ring := m.focusRing(t)
	if len(ring) == 1 {
		m.message = "nothing to focus: this task has no checks, task ids, links or files"
		return
	}
	at := m.ringAt(ring)
	switch {
	case at < 0 && step > 0:
		at = 0
	case at < 0:
		at = len(ring) - 1
	default:
		at = (at + step + len(ring)) % len(ring)
	}
	m.setStop(ring[at])
}

// setStop puts the focus on s.
func (m *model) setStop(s focusStop) {
	m.inline = nil // a file shown in line belongs to the link it was shown from (zbdbtm)
	m.detailPane = s.pane
	switch s.pane {
	case focusDeps:
		m.dependency = s.index
	case focusLinks:
		m.link = s.index
	case focusIDs:
		m.idAt = s.index
	case focusQuestion:
		m.question = s.index
	case focusFold:
		m.fold = s.index
	}
}

// focusPlace is one thing that can take the focus: its stop, for a check
// which one (else -1), and the page lines it occupies.
type focusPlace struct {
	stop     focusStop
	check    int
	from, to int
}

// focusPlaces is what can take focus on t's page, in page order, each with
// its lines: the focus ring, a list of checks as one place per check. Only
// what the page draws is a place (an id inside a folded section is not).
// h and l pick from it once the view has scrolled (focusFromView); the
// gutter signs and the headline jumps are meant to read it too (zq6pwa,
// qs6xxh).
func (m model) focusPlaces(t task.Task) []focusPlace {
	var all []focusPlace
	try := func(st focusStop, check int) {
		c := m
		c.setStop(st)
		if check >= 0 {
			c.acceptance = check
		}
		if s, e, ok := c.markedBlock(); ok {
			all = append(all, focusPlace{st, check, s, e})
		}
	}
	for _, st := range m.focusRing(t) {
		if st.pane == focusAcceptance {
			for i := range t.Acceptance {
				try(st, i)
			}
			continue
		}
		try(st, -1)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].from < all[j].from })
	return all
}

// listPane says the focus is on an item of a list that j/k can step
// through once entered: the checks, dependencies, links or files.
func (m model) listPane() bool {
	switch m.detailPane {
	case focusAcceptance, focusDeps, focusLinks, focusFiles:
		return true
	}
	return false
}

// listEntered says j/k step through the focused list, rather than scroll.
func (m model) listEntered() bool { return m.entered && m.listPane() }

// leaveOffScreen leaves an entered list whose focused item has scrolled
// wholly off screen: j/k scroll on, and h/l pick from what is in view. A
// shown file covers the page: the list under it stays entered (yd8wd1).
func (m *model) leaveOffScreen() {
	if !m.entered || m.glance {
		return
	}
	if s, e, ok := m.markedBlock(); ok && (e < m.viewport.YOffset || s >= m.viewport.YOffset+m.viewport.Height) {
		m.entered = false
	}
}

// focusFromView is h and l once the reader has scrolled the focus off
// screen (zq6pwa, Jørgen 2026-11-20, 2026-12-19: "I jump back to where I
// was before I scrolled"): l focuses the first focusable thing in view, h
// the last, each check of a list on its own; with none in view, the first
// below the view (l) or the last above it (h). It reports false, leaving
// the ring to step as before, while the focus is in view, on a header id
// (always on screen), or on the page: the title stands above the scroll,
// so it is always in view, and from it Tab walks the ring in order
// (TestTmuxTryItHereLinksOpen tabs from the page to a folded heading above
// the view).
func (m *model) focusFromView(step int) bool {
	t, ok := m.selected()
	if !ok {
		return false
	}
	y, h := m.viewport.YOffset, m.viewport.Height
	// In view means its first line is: a check scrolled half away, its >
	// row gone, reads as left behind (p87ngv, zq6pwa tmux test).
	s, _, ok := m.markedBlock()
	if !ok || s >= y && s < y+h {
		return false
	}
	all := m.focusPlaces(t)
	inView := func(p focusPlace) bool { return p.from >= y && p.from < y+h }
	pick := -1
	if step > 0 {
		for i, p := range all {
			if inView(p) || p.from >= y+h {
				pick = i
				break
			}
		}
	} else {
		for i := len(all) - 1; i >= 0; i-- {
			if inView(all[i]) || all[i].to < y {
				pick = i
				break
			}
		}
	}
	if pick < 0 {
		return false
	}
	m.setStop(all[pick].stop)
	if all[pick].check >= 0 {
		m.acceptance = all[pick].check
	}
	return true
}

// sectionHeading is a section's name in capitals. The focused section gets
// the highlight, a ▸ that shows without colour, and the keys that work in it;
// keys are never upper-cased, since J and K are other keys.
func (m model) sectionHeading(title, hint string, focused bool) string {
	return m.sectionHeadingCell(title, "", hint, focused)
}

// sectionHeadingCell is sectionHeading with the section's row cell right
// of the name, as the row draws it (apqx10): '▸ ACCEPTANCE ◑ 2/3 · j/k …',
// so you see where the row's mark lands. cell is drawn already; "" for none.
func (m model) sectionHeadingCell(title, cell, hint string, focused bool) string {
	head := strings.ToUpper(title)
	if cell != "" {
		cell = " " + cell
	}
	if !focused {
		return m.styles.accent.Render(head) + cell
	}
	// Focused: the heading as every other one, a ▸ before it and its keys
	// dim after, no fill (kg07bt: the block competed with the question).
	out := m.styles.accent.Render("▸ "+head) + cell
	if hint != "" {
		out += m.styles.dim.Render(fit(" · "+hint, max(0, m.width-len([]rune(head))-2-ansi.StringWidth(cell))))
	}
	return out
}
func (m model) detailText(t task.Task) string {
	page, _ := m.detailPage(t)
	return page
}

func (m model) detailPage(t task.Task) (string, []pageHeading) {
	t = m.grabbedView(t) // a check grabbed with m is drawn where it is now (sz4vk6)
	sections := m.sections(t)
	var b strings.Builder
	// The questions that name no check open the details. A file a
	// question asks you to look at is a link line under it, never drawn
	// on the page (qcq3tm: drawn above the page it hid the question).
	if block := m.questionBlock(t); len(block) > 0 && m.detail {
		b.WriteString(strings.Join(block, "\n") + "\n\n")
	}
	tall := m.tallSections(t)
	folds := m.folds(t)
	section := func(key, heading, body, empty string) {
		if strings.TrimSpace(body) == "" {
			if empty != "" {
				b.WriteString(m.styles.dim.Render(empty) + "\n\n")
			}
			return
		}
		if lines, ok := tall[key]; ok {
			// A section taller than the page area folds (qs6xxh): its
			// heading, with what it counts, until Enter or a jump opens it.
			k := foldIndex(folds, key)
			open := m.unfolded[key]
			b.WriteString(fmt.Sprintf("%s%s|%d\n", headMark, key, k) + m.sectionFoldLine(heading, k, open, lines) + "\n")
			if open {
				b.WriteString(body + "\n")
			}
			b.WriteString("\n")
			return
		}
		b.WriteString(headMark + key + "|-1\n" + heading + "\n" + body + "\n\n")
	}
	plain := func(title string) string { return m.sectionHeading(title, "", false) }
	text := func(name string) string { return sectionText(sections, name) }
	// Every id the page shows is marked where it stands when Tab is on it
	// (0ga6m0): rendered text is marked after rendering, plain text before
	// it is wrapped, so the mark's column is counted.
	markAt := m.marked(t)
	markdown := func(where string, index int, s string) string {
		return m.markStyled(m.markdown(s), markAt(where, index), true)
	}
	// The page reads small to large (hya1st, Jørgen 2026-11-24 18:23Z:
	// "Goal, Purpose, Principles, Details"; 18:24Z "What, Why, How,
	// Notes"): the Goal (what), Purpose (why), Principle (how), then
	// Details (the notes that explain them), open when short, else folded
	// in this place; then the checks, the short sections, and last the
	// long ones folded.
	section("goal", plain("Goal"), markdown(stopText, 0, text("description")), "no goal yet")
	section("purpose", plain("Purpose"), markdown(stopText, 1, text("purpose")), "")
	section("principle", plain("Principle"), markdown(stopText, 2, text("principle")), "")
	foldAt := func(k int) {
		f := folds[k]
		open := m.foldOpen(t, f.key)
		b.WriteString(fmt.Sprintf("%s%s|%d\n", headMark, f.key, k) + m.foldLine(f, k, open) + "\n")
		if !open {
			b.WriteString("\n")
			return
		}
		b.WriteString(m.foldBody(t, f.key, sections, markAt) + "\n\n")
	}
	if len(folds) > 0 && folds[0].key == "details" {
		foldAt(0)
	}
	var checks []string
	for i, a := range t.Acceptance {
		q, mine := m.checkQuestion(t, i+1)
		box, pointer := "☐", gutterHold
		if a.Checked {
			box = "☑"
		}
		if a.Struck {
			box = "☒"
			pointer = "·" // the row is dim already
		}
		if m.detailPane == focusAcceptance && i == m.acceptance {
			pointer = ">"
		}
		// Wrap to the room left after the prefix and hang continuation lines
		// under the text, so each item reads as one block (2026-11-15).
		mark := ""
		if mine && q.check == i+1 {
			// The check the question is about carries it (0gztsy): the
			// same box, number and text as the list, ? before them.
			mark = "? "
		}
		prefix := fmt.Sprintf("%s %s%s %d. ", pointer, mark, box, i+1)
		indent := strings.Repeat(" ", lipgloss.Width(prefix))
		w := markAt(stopCheck, i)
		body := wrap(markPlain(checkText(a), w, true), max(10, m.width-len(indent)))
		lines := strings.Split(body, "\n")
		for j := range lines {
			if j == 0 {
				lines[j] = prefix + lines[j]
			} else {
				lines[j] = indent + lines[j]
			}
		}
		label := strings.Join(lines, "\n")
		if m.detailPane == focusAcceptance && i == m.acceptance && mark != "" {
			// The check asked of you, focused (kg07bt, Jørgen 14:58: "too
			// much visual noise"): a normal row, the > the one cursor.
			checks = append(checks, m.styleAsking(label, w, m.checkStyle(a.Checked), true))
		} else if mark != "" && !a.Struck {
			checks = append(checks, m.styleAsking(label, w, m.checkStyle(a.Checked), false))
		} else if mark != "" {
			checks = append(checks, m.styleAsking(label, w, m.styles.dim.Strikethrough(true), false))
		} else if m.detailPane == focusAcceptance && i == m.acceptance {
			checks = append(checks, m.focusRow(label))
		} else if a.Struck {
			// Struck out with a reason (sfa8w4): the text crossed through
			// and dim, the decision after it.
			checks = append(checks, m.styleMarked(label, w, m.styles.dim.Strikethrough(true)))
		} else {
			checks = append(checks, m.styleMarked(label, w, m.checkStyle(a.Checked)))
		}
		if mark != "" {
			// The question once, under its check: what it asks, then who.
			asked := markAt(stopAsked, i)
			if what := strings.TrimSpace(q.what); what != "" && !repeatsCheck(q, a) {
				// As Markdown (88zt0k), like a question with no check.
				room := m
				room.width = max(10, m.width-len(indent)+2)
				rendered := strings.Trim(m.markStyled(room.questionMarkdown(what), asked, false), "\n")
				for _, l := range strings.Split(rendered, "\n") {
					checks = append(checks, indent+strings.TrimRight(l, " "))
				}
			}
			checks = append(append(checks, m.fileLink(q, indent)...), m.askedBy(q, indent)...)
		}
	}
	section("acceptance", m.sectionHeadingCell("Acceptance", m.progressMark(t), m.checkWords(), m.detailPane == focusAcceptance), strings.Join(checks, "\n"), "no acceptance items yet: + adds one")
	var dependencies []string
	deps := task.DependencyDetails(t, m.all)
	for i, d := range deps {
		state := d.State
		if d.Missing {
			state = "depends"
		}
		pointer := gutterHold
		if m.detailPane == focusDeps && i == m.dependency {
			pointer = ">"
		}
		flag := ""
		if d.Blocking {
			flag = " open"
		}
		if d.OpenChildren > 0 {
			flag += fmt.Sprintf(" (epic: %d open)", d.OpenChildren)
		}
		shown := task.StageLabel(state)
		if d.WaitsOn != "" { // met but open (p40av1): never hidden
			shown += ", waits on " + d.WaitsOn
		}
		line := m.hangRow(pointer+" "+treeMark(i, len(deps))+" ", fmt.Sprintf("%s [%s] %s%s %s", oneLine(d.Title), oneLine(shown), m.styles.status[state].Render(oneLine(d.ID)), flag, m.markStyled(oneLine(d.Note), markAt(stopDepNote, i), false)))
		if pointer == ">" {
			line = m.focusRow(ansi.Strip(line))
		}
		dependencies = append(dependencies, line)
	}
	// Conditions (16dxsr), after the task dependencies: what it waits for
	// and what hug saw when it checked. Not focusable: there is nothing to
	// follow.
	for i, w := range task.Waits(t, m.all) {
		flag, style := " WAITING", m.styles.status["blocked"]
		if w.Met {
			flag, style = " met", m.styles.status["done"]
		}
		line := fmt.Sprintf("when %s%s · %s", m.markStyled(oneLine(w.Text), markAt(stopWait, i), false), style.Render(flag), m.styles.dim.Render(oneLine(w.Seen)))
		if w.Wakes != "" {
			line += m.styles.dim.Render(" · wakes " + oneLine(w.Wakes))
		}
		dependencies = append(dependencies, m.hangRow("  ⧗ ", line))
	}
	// Dependents (f8gk0k): the tasks waiting on this one, each an id stop
	// (h/l, Enter), so the edge is visible from both ends.
	var neededBy []string
	needers := task.Dependents(t, m.all)
	for i, d := range needers {
		pointer := gutterHold
		if marked, ok := m.markedStop(t); ok && marked.where == stopDependents && marked.index == i {
			pointer = ">"
		}
		line := m.hangRow(pointer+" "+treeMark(i, len(needers))+" ", fmt.Sprintf("%s [%s] %s", oneLine(d.Title), oneLine(d.State), m.styles.status[d.State].Render(oneLine(d.ID))))
		if pointer == ">" {
			line = m.focusRow(ansi.Strip(line))
		}
		neededBy = append(neededBy, line)
	}
	// Two headings (kmrp2g): NEEDS and NEEDED BY, each left out when it has
	// no task; both are one stop list, so the first one shown takes the
	// focus mark and the keys.
	depHead, depBody := m.sectionHeading("Needs", m.stepHeading()+" · Enter follows", m.detailPane == focusDeps), strings.Join(dependencies, "\n")
	switch {
	case len(dependencies) == 0 && len(neededBy) > 0:
		depHead = m.sectionHeading("Needed by", m.stepHeading()+" · Enter follows", m.detailPane == focusDeps)
		depBody = strings.Join(neededBy, "\n")
	case len(neededBy) > 0:
		depBody += "\n\n" + m.sectionHeading("Needed by", "", false) + "\n" + strings.Join(neededBy, "\n")
	}
	section("dependencies", depHead, depBody, "needs no task and is needed by none")
	// Children: an epic's tasks, each one Tab away (4bwcgp).
	var children []string
	kids := m.children(t)
	for i, c := range kids {
		pointer := gutterHold
		marked, ok := m.markedStop(t)
		if ok && marked.where == stopChildren && marked.index == i {
			pointer = ">"
		}
		line := m.hangRow(pointer+" "+treeMark(i, len(kids))+" ", fmt.Sprintf("%s %s [%s]", m.styles.status[m.place(c)].Render(oneLine(c.ID)), oneLine(c.Title), oneLine(m.place(c))))
		if pointer == ">" {
			line = m.focusRow(ansi.Strip(line))
		}
		children = append(children, line)
	}
	section("children", plain(fmt.Sprintf("Children (%d)", len(children))), strings.Join(children, "\n"), "")
	// Links: every task:ID the text names, to follow with Enter (xxvm6t).
	var links []string
	found := m.links(t)
	for i, l := range found {
		pointer := gutterHold
		if l.Missing {
			pointer = " " // an id that is no task takes no focus
		}
		if m.detailPane == focusLinks && i == m.link {
			pointer = ">"
		}
		state, title := l.State, l.Title
		if l.Missing {
			state, title = "depends", "no task has this id"
		}
		line := m.hangRow(pointer+" "+treeMark(i, len(found))+" ", fmt.Sprintf("%s %s [%s]", m.styles.status[state].Render(oneLine(l.ID)), oneLine(title), oneLine(state)))
		if l.Missing {
			line = m.hangRow(pointer+" "+treeMark(i, len(found))+" ", fmt.Sprintf("%s %s", m.styles.status[state].Render(oneLine(l.ID)), title))
		}
		if pointer == ">" {
			line = m.focusRow(ansi.Strip(line))
		}
		links = append(links, line)
	}
	section("links", m.sectionHeading("Links", m.stepHeading()+" · Enter follows", m.detailPane == focusLinks), strings.Join(links, "\n"), "")
	// Files: the task's folder, each opening in the editor (zgr01t).
	section("files", m.sectionHeadingCell("Files", m.fileMark(t), m.stepWords()+" · Space shows · - removes · Enter edits · E folder", m.detailPane == focusFiles), strings.Join(m.filesLines(t), "\n"), "")
	// Any other section, in file order, then Notes and History last.
	for i, s := range sections {
		if otherSection(s.name) {
			section("section:"+s.name, plain(s.name), markdown(stopSection, i, s.text), "")
		}
	}
	// Requests (hbgybn): each verbatim, with its account once resolved;
	// the box r opens sits at its end.
	if reqs := m.requestLines(t, markAt); len(reqs) > 0 {
		heading := plain("Requests")
		if m.prompt == requestPrompt {
			heading = m.sectionHeading("Requests", "Enter sends · Alt-Enter a new line · Esc cancels", true)
		}
		section("requests", heading, strings.Join(reqs, "\n"), "")
	}
	// The long sections last, each folded to its heading line until Enter
	// opens it (8a0ybb): the Questions record (q2adr8: each with its
	// answer; one open and asked of you is at the top or under its check,
	// not here), Notes, History. A long Details folded above, after the
	// Principle (hya1st).
	for k, f := range folds {
		if f.key != "details" && !f.generic {
			foldAt(k)
		}
	}
	// A file Space shows in line, under the line naming it (zbdbtm).
	page := m.withInline(t, m.wrapPage(strings.TrimRight(b.String(), "\n"), m.width))
	// The marker lines out, the heading each stood over noted (qs6xxh).
	var heads []pageHeading
	lines := strings.Split(page, "\n")
	out := lines[:0]
	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], headMark) {
			h := pageHeading{line: len(out), fold: -1}
			key, n, _ := strings.Cut(strings.TrimPrefix(lines[i], headMark), "|")
			h.key = key
			if n, err := strconv.Atoi(n); err == nil {
				h.fold = n
			}
			heads = append(heads, h)
			continue
		}
		out = append(out, lines[i])
	}
	return strings.ReplaceAll(strings.Join(out, "\n"), gutterHold, gutterSign), heads
}

// headMark starts a line of its own that stands over each heading while
// the page is built: "-" for a plain section, the fold's number for a fold.
const headMark = "\ue001"

// pageHeading is one heading the page draws: its page line, and with a
// fold the fold's place among folds, else -1 (qs6xxh).
type pageHeading struct {
	line, fold int
	key        string
}

// pageHeadings are t's headings in page order, each with its line: the
// one list H and L walk.
func (m model) pageHeadings(t task.Task) []pageHeading {
	_, h := m.detailPage(t)
	return h
}

// gutterHold stands in a row's pointer column, where the row can take the
// focus and does not have it, until the page is drawn: wrapping and styling
// then count it as one cell. gutterSign replaces it: a dim · (faint on and
// off, so the row's colour goes on after it) in the gutter column the
// cursor > uses, so the text never moves with the focus (zq6pwa).
const (
	gutterHold = "\ue000"
	gutterSign = "\x1b[2m·\x1b[22m"
)

// hangRow is a Dependencies, Children, Links or Files row: prefix (the
// pointer and its sign, 4 columns) then text, wrapped to the page and
// hung under the text (cd63d1), so a long note never starts a line at
// column 0.
func (m model) hangRow(prefix, text string) string {
	return strings.Join(hang(prefix, text, lipgloss.Width(prefix), m.width), "\n")
}

// foldBody is a long section's text as the page draws it open.
func (m model) foldBody(t task.Task, key string, sections []detailSection, markAt func(string, int) string) string {
	text := func(name string) string { return sectionText(sections, name) }
	switch key {
	case "details":
		return m.markStyled(m.markdown(text("details")), markAt(stopDetails, 0), true)
	case "questions":
		return strings.Join(m.questionRecord(t, markAt), "\n")
	case "notes":
		// One entry a paragraph, as the heading counts them: written
		// one a line, markdown would run them together.
		return m.markStyled(m.markdown(entryParagraphs(text("notes"))), markAt(stopNotes, 0), true)
	case "sessions", "reviews":
		return m.markdown(text(key))
	case "history":
		// History has no Links (links), so a task:ID there is marked too.
		return m.markStyled(m.markdown(text("history")), markAt(stopHistory, 0), false)
	}
	return ""
}

// foldText is a long section's text as drawn open, wrapped to the page,
// for a find to look in (openFoldsHolding).
func (m model) foldText(t task.Task, key string) string {
	return wrap(m.foldBody(t, key, m.sections(t), func(string, int) string { return "" }), m.width)
}

// foldTall says fold key's text, drawn open and wrapped at the page's
// width, is taller than the page area: it starts folded (qs6xxh, Jørgen
// 2026-11-25: "if it is bigger than the whole screen ... compacted").
func (m model) foldTall(t task.Task, key string) bool {
	h := m.viewport.Height
	if h <= 0 {
		return false
	}
	// Far more text than the page area holds at any width is tall without
	// drawing it: a 700 KB Notes is not wrapped on every key.
	f := m.facts(t)
	n := map[string]int{"details": len(f.details), "notes": len(f.notes), "history": len(f.history)}[key]
	if n > 8*m.width*h {
		return true
	}
	text := strings.TrimRight(m.foldText(t, key), "\n ")
	return len(strings.Split(text, "\n")) > h
}

// foldOpen says fold key shows its text: what the reader or a jump chose,
// else open unless taller than the page area.
func (m model) foldOpen(t task.Task, key string) bool {
	if v, ok := m.unfolded[key]; ok {
		return v
	}
	if recordKey(key) {
		return false // shut until Enter or a jump opens it, however short (3jnpdq)
	}
	if genericKey(key) {
		_, tall := m.tallSections(t)[key]
		return !tall
	}
	return !m.foldTall(t, key)
}

// fold is one of a page's long sections (8a0ybb): Details when it is over
// detailsOpenLines (hya1st), the Questions record, Notes and History,
// whenever they have text; no other section folds. key names it in
// m.unfolded, heading is what its line says, count how many entries it
// holds, stop where its ids stand.
type fold struct {
	key, heading, stop string
	count              int
	generic            bool // a section folded by size besides the four: no text of its own here
}

// folds are t's long sections with text, in page order.
func (m model) folds(t task.Task) []fold {
	f := m.facts(t) // the texts and their counts, once per file (pageMemo)
	var out []fold
	if f.details != "" {
		out = append(out, fold{key: "details", heading: "Details", stop: stopDetails, count: f.detailsParagraphs})
	}
	if n := m.recordCount(t); n > 0 {
		out = append(out, fold{key: "questions", heading: "Questions", stop: stopRecord, count: n})
	}
	if f.notes != "" {
		out = append(out, fold{key: "notes", heading: "Notes", stop: stopNotes, count: f.notesEntries})
	}
	if f.history != "" {
		out = append(out, fold{key: "history", heading: "History", stop: stopHistory, count: f.historyEntries})
	}
	if f.reviews != "" {
		out = append(out, fold{key: "reviews", heading: "Reviews", count: f.reviewsEntries})
	}
	if f.sessions != "" {
		out = append(out, fold{key: "sessions", heading: "Sessions", count: f.sessionsEntries})
	}
	// Any other section taller than the page folds the same way (qs6xxh),
	// in page order after these.
	if tall := m.tallSections(t); len(tall) > 0 {
		keys := []string{"acceptance", "dependencies", "children", "links", "files"}
		for _, s := range m.sections(t) {
			if otherSection(s.name) {
				keys = append(keys, "section:"+s.name)
			}
		}
		for _, key := range append(keys, "requests") {
			if n, ok := tall[key]; ok {
				out = append(out, fold{key: key, heading: key, count: n, generic: true})
			}
		}
	}
	return out
}

// paragraphs counts s's paragraphs: runs of lines between blank ones.
func paragraphs(s string) int {
	n, in := 0, false
	for _, l := range strings.Split(s, "\n") {
		if blank := strings.TrimSpace(l) == ""; !blank && !in {
			n++
			in = true
		} else if blank {
			in = false
		}
	}
	return n
}

// entries counts a Notes or History text's entries: each line that does
// not hang under the one before (an indented or blank line continues it).
func entries(s string) int {
	n := 0
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" && !strings.HasPrefix(l, " ") && !strings.HasPrefix(l, "\t") {
			n++
		}
	}
	return n
}

// entryParagraphs puts a blank line before each entry of a Notes text
// (a line entries counts), outside fenced code, so each reads as its own
// paragraph.
func entryParagraphs(s string) string {
	var out []string
	fence := false
	for i, l := range strings.Split(s, "\n") {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence = !fence
		}
		if i > 0 && !fence && trimmed != "" && !strings.HasPrefix(l, " ") && !strings.HasPrefix(l, "\t") && out[len(out)-1] != "" {
			out = append(out, "")
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// foldLine is a long section's heading with its count, NOTES (11): ›
// before it folded, ⌄ open; focused, the ▸ every focused heading has and
// what Enter does, dim.
func (m model) foldLine(f fold, k int, open bool) string {
	head := fmt.Sprintf("%s (%d)", strings.ToUpper(f.heading), f.count)
	if m.detailPane == focusFold && m.fold == k {
		hint := "Enter opens"
		if open {
			hint = "Enter folds"
		}
		return m.sectionHeading(head, hint, true)
	}
	sign := "› "
	if open {
		sign = "⌄ "
	}
	return m.styles.accent.Render(sign + head)
}

// toggleSection opens the focused long section, or folds it again; opened,
// the page shows it from its heading (8a0ybb).
func (m *model) toggleSection() {
	t, ok := m.selected()
	if !ok {
		return
	}
	fs := m.folds(t)
	if m.fold < 0 || m.fold >= len(fs) {
		return
	}
	if m.unfolded == nil {
		m.unfolded = map[string]bool{}
	}
	key := fs[m.fold].key
	m.unfolded[key] = !m.foldOpen(t, key)
	delete(m.jumped, key) // Enter's own open stays open (qs6xxh)
	m.syncDetail()
	if s, _, ok := m.markedBlock(); ok {
		if m.unfolded[key] {
			m.viewport.SetYOffset(s)
		} else {
			m.showMarked()
		}
	}
}

// openTop shows a just-opened task from the top, scrolled only as far as
// needed to keep the focus in view: the question it asks you, wherever it
// sits (qcq3tm), or the focused check. The header can grow (a finding
// and its fix take two lines, rx74bp) and must not hide the focus.
func (m *model) openTop() {
	m.viewport.GotoTop()
	// The whole focused check, its question and all (ykta5g check 4),
	// scrolled no further than that: the header can grow (a finding and
	// its fix take two lines, rx74bp) and must not hide the focus.
	m.showMarked()
}
func (m *model) revealAcceptance() {
	s, e, ok := m.markedBlock()
	if !ok || s >= m.viewport.YOffset && e < m.viewport.YOffset+m.viewport.Height {
		return
	}
	// Centred when it fits; a block taller than the view from its
	// first line (ykta5g check 4).
	m.viewport.SetYOffset(max(0, min(s, s-(m.viewport.Height-(e-s+1))/2)))
}

// showMarked scrolls the page only as far as the marked block needs to
// be in view whole (ykta5g check 4, Jørgen 19:37: the check with its
// question, not only its first line); a block taller than the view shows
// from its first line.
func (m *model) showMarked() {
	s, e, ok := m.markedBlock()
	if !ok {
		return
	}
	y := m.viewport.YOffset
	if e >= y+m.viewport.Height {
		y = e - m.viewport.Height + 1
	}
	if s < y {
		y = s
	}
	m.viewport.SetYOffset(max(0, y))
}

// markedBlock is the first and last page line of what the focus marks:
// a list item with the lines that hang under it (a check's wrapped text,
// the question asked on it and who asked), or the line of an id marked
// ▸ in the text.
func (m model) markedBlock() (int, int, bool) {
	if m.detailPane == focusPage {
		return 0, 0, false // nothing is marked; the page keeps its scroll
	}
	t, ok := m.selected()
	if !ok {
		return 0, 0, false
	}
	if m.detailPane == focusFold {
		// The focused long section's heading line (8a0ybb), as the
		// list of headings has it (qs6xxh).
		for _, h := range m.pageHeadings(t) {
			if h.fold == m.fold {
				return h.line, h.line, true
			}
		}
		return 0, 0, false
	}
	// An id is marked ▸ where it stands, in the text (0ga6m0); in the
	// header it is always on screen.
	marker := func(line string) bool { return strings.HasPrefix(line, "> ") }
	id := false
	if s, ok := m.markedStop(t); ok {
		marker = func(line string) bool { i, _ := markedRun(line, s.shown); return i >= 0 }
		id = true
	}
	lines := m.pageLines(t)
	// The > is looked for under the focused section's ▸ heading: text
	// above it with its own "> " rows is not the focus (zhvkmj check 5:
	// Files had the focus, the page scrolled to a capture's rows, and
	// Files was never in sight).
	from := 0
	if heading := m.focusedHeading(); heading != "" {
		for i, line := range lines {
			if strings.HasPrefix(line, "▸ "+heading) {
				from = i
				break
			}
		}
	}
	for i := from; i < len(lines); i++ {
		if !marker(lines[i]) {
			continue
		}
		end := i
		if id && m.inline != nil {
			// A file shown in line under its link (zbdbtm) is part of
			// the marked block: its box from ┌ to └, so the page shows it
			// whole. A link the page wrapped has its box a line lower.
			for j := i + 1; j < len(lines) && j <= i+2+inlineMax*4; j++ {
				t := strings.TrimSpace(lines[j])
				if strings.HasPrefix(t, "┌ ") || strings.HasPrefix(t, "│") {
					continue
				}
				if strings.HasPrefix(t, "└ ") {
					end = j
					break
				}
				if j > i+1 {
					break
				}
			}
		} // What hangs under an item is indented past the next item's
		// pointer column (2): wrapped text, the question (its blank
		// lines between paragraphs are indented too), └ who asked.
		for j := i + 1; !id && j < len(lines) && strings.HasPrefix(lines[j], "    "); j++ {
			if strings.TrimSpace(lines[j]) != "" {
				end = j
			}
		}
		return i, end, true
	}
	return 0, 0, false
}

// focusedHeading is the capitalised heading of the section that has the
// focus, as sectionHeading draws it after "▸ ", or "" when the focus has
// no section of its own (the page, an id, the question at the top).
func (m model) focusedHeading() string {
	switch m.detailPane {
	case focusAcceptance:
		return "ACCEPTANCE"
	case focusDeps:
		return "DEPENDENCIES"
	case focusLinks:
		return "LINKS"
	case focusFiles:
		return "FILES"
	}
	return ""
}
func (m *model) followDependency() {
	t, ok := m.selected()
	if !ok {
		return
	}
	deps := task.DependencyDetails(t, m.all)
	if len(deps) == 0 {
		m.message = "it needs no task"
		return
	}
	d := deps[min(m.dependency, len(deps)-1)]
	if d.Missing {
		m.message = "task not found: " + d.ID
		return
	}
	target, err := task.Resolve(m.all, d.ID)
	if err != nil {
		m.message = err.Error()
		return
	}
	m.detailStack = append(m.detailStack, m.placeOf(t.Path))
	m.detailPath = target.Path
	m.startFocus()
	m.syncDetail()
	m.openTop()
}

// cursorMark draws a focused row calm (kg07bt): its text in style, as it
// reads unfocused, and its leading > the focus sign, no underline (an
// underline reads as a key, q3sh69). The sign is drawn on; it pulses
// (pulsePage) until a opens the box, whose cursor then blinks alone.
func (m model) cursorMark(label string, style lipgloss.Style) string {
	lines := strings.Split(label, "\n")
	for i, l := range lines {
		if i == 0 && strings.HasPrefix(l, ">") {
			lines[i] = m.signIn(">", false) + style.Render(l[1:])
		} else {
			lines[i] = style.Render(l)
		}
	}
	return strings.Join(lines, "\n")
}

// styleAsking styles a row that begins "<pointer> ? ": the ? alone in the
// amber of overview ASKED, the rest in style (hhh5fp check 8). cursor draws
// a leading > as the cursor, as cursorMark does; otherwise the ids marked
// ▸ in w show as in styleMarked. A row with no "? " is styled whole.
func (m model) styleAsking(label, w string, style lipgloss.Style, cursor bool) string {
	lines := strings.Split(label, "\n")
	whole := func(l string) string {
		if cursor {
			return style.Render(l)
		}
		return m.styleMarked(l, w, style)
	}
	i := strings.Index(lines[0], "? ")
	if i < 0 {
		if cursor {
			return m.cursorMark(label, style)
		}
		return m.styleMarked(label, w, style)
	}
	head, tail := lines[0][:i], lines[0][i+1:]
	h := renderSome(style, head)
	if cursor && strings.HasPrefix(head, ">") {
		h = m.signIn(">", false) + renderSome(style, head[1:])
	}
	lines[0] = h + m.styles.forYou.Render("?") + whole(tail)
	for k := 1; k < len(lines); k++ {
		lines[k] = whole(lines[k])
	}
	return strings.Join(lines, "\n")
}

// checkStyle colours an acceptance check: ticked ones green, open ones in the
// plain text colour, so they do not read as headings, which are blue
// (2026-11-16, user).
func (m model) checkStyle(checked bool) lipgloss.Style {
	if checked {
		return m.styles.status["done"]
	}
	return m.styles.normal
}

// recordCount is how many questions the Questions record holds: every
// one but those open and asked of the viewer (questionRecord).
func (m model) recordCount(t task.Task) int { return len(m.recordQuestions(t)) }

// recordQuestions are the questions the Questions record shows, in order.
func (m model) recordQuestions(t task.Task) []task.AskedQuestion {
	mine := map[int]bool{}
	for _, q := range m.askedAll(t) {
		mine[q.n] = q.n > 0
	}
	var out []task.AskedQuestion
	for _, q := range t.Questions {
		if !mine[q.N] {
			out = append(out, q)
		}
	}
	return out
}

// questionRecord is the Questions section's lines: every question but
// those open and asked of the viewer, each with its answer, or withdrawn.
func (m model) questionRecord(t task.Task, markAt func(string, int) string) []string {
	var out []string
	for k, q := range m.recordQuestions(t) {
		head := fmt.Sprintf("%d. %s → %s", q.N, oneLine(q.By), oneLine(m.name(q.To)))
		if q.Check > 0 {
			head += fmt.Sprintf(" · check %d", q.Check)
		}
		if s := strings.TrimPrefix(since(q.At), " · "); s != "" {
			head += " · " + s + " ago"
		}
		switch {
		case q.Answer != nil:
			head += " · answered"
		case q.Withdrawn != nil:
			// nanvnt: withdrawn, when; its text dim too, so it never
			// reads as a question still waiting.
			head += " · withdrawn " + strings.Replace(q.Withdrawn.At, "T", " ", 1)
		default:
			head += " · open"
		}
		out = append(out, m.styles.dim.Render(head))
		// Each block hangs under its indent as a request's does (cd63d1).
		style := m.styles.normal
		if q.Answer == nil && q.Withdrawn != nil {
			style = m.styles.dim
		}
		// A file it names is a stop (zbdbtm), marked where it stands.
		w := markAt(stopRecord, 2*k)
		if q.Answer == nil && q.Withdrawn != nil {
			out = append(out, m.hangStyled("   ", markPlain(safe(strings.TrimRight(q.Text, "\n")), w, false), 3, w, style)...) // withdrawn: dim, as typed
		} else {
			out = append(out, m.hangMarkdown("   ", q.Text, 3, w, style)...)
		}
		if a := q.Answer; a != nil {
			w := markAt(stopRecord, 2*k+1)
			out = append(out, m.hangMarkdown("   └ "+oneLine(a.By)+": ", a.Text, 5, w, m.styles.status["done"])...)
		}
	}
	return out
}

// answeredWhat is what an answer answered: "question N" when the task
// asked several (q2adr8), else its stage.
func answeredWhat(a task.Answer) string {
	if a.QuestionN > 0 {
		return "question " + strconv.Itoa(a.QuestionN)
	}
	return a.Stage
}

// treeMark is the mark of item i of n hanging under a heading (2xz3cp):
// ├ while more follow, └ for the last. One mark for "hangs under", as in
// the lists' trees.
func treeMark(i, n int) string {
	if i == n-1 {
		return "└"
	}
	return "├"
}

// stepHeading is the focused list's heading hint for j/k: they step once
// the list is entered, else they scroll and [ ] step (zq6pwa).
func (m model) stepHeading() string {
	if m.listEntered() {
		return "j/k or [ ] step"
	}
	return "j/k scroll · [ ] step"
}

// stepWords is stepHeading, without its "[ ] step" on a page of 80 columns or
// less, where the room goes to the keys of the section (7s8f61; ? names it).
func (m model) stepWords() string {
	if m.width > 80 {
		return m.stepHeading()
	}
	if m.listEntered() {
		return "j/k step"
	}
	return "j/k scroll"
}

// jumpAt is where an H or L jump left the view: the heading's line and
// the offset the view took, which says the view has not moved since.
type jumpAt struct {
	line, y int
	ok      bool
}

// jumpHeading is H (step -1) and L (1) on a task's page: the view goes to
// the previous or next heading, which comes to the top of the page area
// (as high as the end of the page allows) and, a fold, takes the focus
// and opens if folded. A section only a jump opened folds again at the
// next jump. From inside a section H goes to its own heading first. At
// either end nothing moves (qs6xxh).
func (m *model) jumpHeading(step int) {
	t, ok := m.selected()
	if !ok {
		return
	}
	hs := m.pageHeadings(t)
	// The reference line: the view's top, or the heading the last jump
	// went to while the view is where it left it (the end of the page
	// stops the view below the heading).
	ref := m.viewport.YOffset
	if m.jump.ok && m.jump.y == ref {
		ref = m.jump.line
	}
	pick := -1
	if step > 0 {
		for i, h := range hs {
			if h.line > ref {
				pick = i
				break
			}
		}
	} else {
		for i := len(hs) - 1; i >= 0; i-- {
			if hs[i].line < ref {
				pick = i
				break
			}
		}
	}
	if pick < 0 {
		return
	}
	fs := m.folds(t)
	// Fold again what only a jump opened; the headings' lines move.
	for key := range m.jumped {
		delete(m.unfolded, key)
	}
	m.jumped = nil
	if f := hs[pick].fold; f >= 0 && f < len(fs) && !m.foldOpen(t, fs[f].key) {
		if m.unfolded == nil {
			m.unfolded = map[string]bool{}
		}
		m.unfolded[fs[f].key] = true
		m.jumped = map[string]bool{fs[f].key: true}
	}
	m.syncDetail()
	hs = m.pageHeadings(t)
	m.viewport.SetYOffset(hs[pick].line)
	m.jump = jumpAt{line: hs[pick].line, y: m.viewport.YOffset, ok: true}
	if f := hs[pick].fold; f >= 0 {
		m.setStop(focusStop{focusFold, f})
	}
	m.entered = false
	m.syncDetail()
}

// foldIndex is the place of the fold named key among folds, or -1.
func foldIndex(folds []fold, key string) int {
	for k, f := range folds {
		if f.key == key {
			return k
		}
	}
	return -1
}

// tallSections are the sections of t's page whose body, drawn open, is
// taller than the page area: each folds to its heading until opened
// (qs6xxh, Jørgen 2026-11-25: "for each heading if it is bigger than the
// whole screen"), whatever its name. Goal, Purpose and Principle keep
// their text, as the Details, Questions, Notes and History folds have their
// own rule (foldTall). Acceptance with a check that carries a question to a
// person never folds. The value is the lines the body takes.
func (m model) tallSections(t task.Task) map[string]int {
	out := m.tallMeasured(t)
	if _, folded := out["requests"]; folded && m.prompt == requestPrompt {
		// The open box sits in REQUESTS: the section is open while it is,
		// and folds again when the box closes (gjkmzc).
		open := make(map[string]int, len(out))
		for k, v := range out {
			if k != "requests" {
				open[k] = v
			}
		}
		return open
	}
	return out
}

// tallMeasured is tallSections by size alone, memoised.
func (m model) tallMeasured(t task.Task) map[string]int {
	if m.noTall || m.viewport.Height <= 0 {
		return nil
	}
	var key tallKey
	memo := m.page != nil
	if memo {
		key = tallKey{t.ID, m.opts.User, m.doc(t), m.width, m.viewport.Height, m.board}
		m.page.mu.Lock()
		if m.page.tall.ok && m.page.tall.key == key {
			v := m.page.tall.v
			m.page.mu.Unlock()
			return v
		}
		m.page.mu.Unlock()
	}
	worked("tall", 1)
	out := m.workTall(t)
	if memo {
		m.page.mu.Lock()
		m.page.tall.key, m.page.tall.v, m.page.tall.ok = key, out, true
		m.page.mu.Unlock()
	}
	return out
}

// workTall draws t's page open and measures each section.
func (m model) workTall(t task.Task) map[string]int {
	o := m
	o.noTall = true
	o.inline = nil // a file shown in line is no part of its section's size
	// The four long folds drawn shut: their size is none of this
	// measure, and a megabyte of Notes is not drawn for it.
	o.unfolded = map[string]bool{"details": false, "questions": false, "notes": false, "history": false, "sessions": false, "reviews": false}
	text, heads := o.detailPage(t)
	page := strings.Count(text, "\n") + 1
	var out map[string]int
	for i, h := range heads {
		if h.fold >= 0 && h.key != "" && !strings.Contains(h.key, ":") && !genericKey(h.key) {
			continue // the four long folds have their own rule
		}
		if !genericKey(h.key) {
			continue
		}
		end := page
		if i+1 < len(heads) {
			end = heads[i+1].line
		}
		lines := end - h.line - 2 // the heading and the blank line after the body
		if lines <= m.viewport.Height {
			continue
		}
		if h.key == "acceptance" && m.anyCheckAsked(t) {
			continue
		}
		if out == nil {
			out = map[string]int{}
		}
		out[h.key] = lines
	}
	return out
}

// recordKey says key names a record hug keeps for itself: it stands folded
// with its count, however short, and opens like History (3jnpdq).
func recordKey(key string) bool { return key == "sessions" || key == "reviews" }

// genericKey says key names a section the size rule folds besides the four.
func genericKey(key string) bool {
	switch key {
	case "acceptance", "dependencies", "children", "links", "files", "requests":
		return true
	}
	return strings.HasPrefix(key, "section:")
}

// anyCheckAsked says a check of t carries a question asked of a person.
func (m model) anyCheckAsked(t task.Task) bool {
	for i := range t.Acceptance {
		if _, ok := m.checkQuestion(t, i+1); ok {
			return true
		}
	}
	return false
}

// sectionShut says section key is folded by size and not opened: its items
// are no stops.
func (m model) sectionShut(t task.Task, key string) bool {
	if m.unfolded[key] {
		return false
	}
	_, ok := m.tallSections(t)[key]
	return ok
}

// sectionFoldLine is a tall section's heading as a fold: › folded, ⌄ open,
// its title and cell kept, the lines it takes counted.
func (m model) sectionFoldLine(heading string, k int, open bool, lines int) string {
	title := strings.TrimPrefix(ansi.Strip(heading), "▸ ")
	title, _, _ = strings.Cut(title, " · ")
	title = strings.TrimSpace(title) + fmt.Sprintf(" (%d lines)", lines)
	if m.detailPane == focusFold && m.fold == k {
		hint := "Enter opens"
		if open {
			hint = "Enter folds"
		}
		return m.sectionHeading(title, hint, true)
	}
	sign := "› "
	if open {
		sign = "⌄ "
	}
	return m.styles.accent.Render(sign + title)
}

// pinReaderSection keeps the section the view's top line is in open
// through a resize that would make it taller than the page area: the
// reader is in it (qs6xxh).
func (m *model) pinReaderSection() {
	if !m.detail || m.glance {
		return
	}
	t, ok := m.selected()
	if !ok {
		return
	}
	hs := m.pageHeadings(t)
	y := m.viewport.YOffset
	for i, h := range hs {
		if y < h.line || i+1 < len(hs) && y >= hs[i+1].line {
			continue
		}
		if _, set := m.unfolded[h.key]; set || h.key == "" {
			return
		}
		open := true
		if !genericKey(h.key) {
			open = m.foldOpen(t, h.key)
		}
		if m.unfolded == nil {
			m.unfolded = map[string]bool{}
		}
		m.unfolded[h.key] = open
		return
	}
}

// checkWords are the keys the ACCEPTANCE heading names: step, tick, strike,
// add and move; while a check is grabbed, the keys of the grab (sz4vk6).
func (m model) checkWords() string {
	if m.cgrab.active {
		return "moving: j/k · Enter drops · Esc cancels"
	}
	return m.stepWords() + " · Space ticks · - strikes out · + adds · m moves"
}
