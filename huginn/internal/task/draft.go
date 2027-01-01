package task

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// A draft is the text of a task, for any editing tool (ayvw9p): the title,
// Goal, Purpose, Principle, Details and the open checks, nothing else. What
// is not text (ticks, answers, notes, state) goes through its own command,
// so an editor never holds the board's file.

// DraftMark opens every line the collision markers of a draft start with.
const DraftMark = ">>> "

const (
	markBoard = DraftMark + "the board now says:"
	markMine  = DraftMark + "your text:"
	markEnd   = DraftMark + "end"
)

// draftFields are the draft's text sections, in the order it shows them.
var draftFields = []string{"Goal", "Purpose", "Principle", "Details"}

// DraftCheck is one line of "## Open checks": N the check's number, 0 for a
// new one ("+ text"). Raw is a line that holds collision markers: Text is
// then the whole block, written as it is.
type DraftCheck struct {
	N    int
	Text string
	Raw  bool
	Line int // the line in the draft text, from ParseDraft
}

// Draft is the text of one task.
type Draft struct {
	ID        string
	Title     string
	Text      map[string]string // Goal, Purpose, Principle, Details
	Checks    []DraftCheck      // the open checks, then the new ones
	Lines     map[string]int    // the line of each heading, from ParseDraft
	everyText []string          // the text of every check, ticked or not (DraftFrom)
}

// DraftProblem is a line of a draft that cannot be saved: the line, what is
// wrong and the command that does what the line tries to do.
type DraftProblem struct {
	Line    int
	Text    string
	Problem string
	Fix     string
}

func (p DraftProblem) String() string {
	if p.Line == 0 {
		if p.Text == "" {
			return p.Problem
		}
		return p.Text + ": " + p.Problem
	}
	return fmt.Sprintf("line %d: %s: %s", p.Line, p.Text, p.Problem)
}

// DraftFrom is the draft of the task file raw.
func DraftFrom(path string, raw []byte) (*Draft, error) {
	d := Parse(path, raw)
	if d == nil || d.Task.ID == "" {
		return nil, fmt.Errorf("%s is not a task hug can read", path)
	}
	dr := &Draft{ID: d.Task.ID, Title: d.Task.Title, Text: map[string]string{}}
	for _, f := range draftFields {
		dr.Text[f] = d.SectionText(f)
	}
	for i, a := range d.Task.Acceptance {
		dr.everyText = append(dr.everyText, a.Text)
		if !a.Checked && !a.Struck {
			dr.Checks = append(dr.Checks, DraftCheck{N: i + 1, Text: a.Text})
		}
	}
	return dr, nil
}

// Render is the text of the draft as a file.
func (dr *Draft) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "<!-- Draft of task %s. Edit the text; then hug task edit %s --save (or --discard).\n", dr.ID, dr.ID)
	fmt.Fprintf(&b, "     Ticks, answers, notes and state are not edited here: hug task check, answer, note, set.\n")
	fmt.Fprintf(&b, "     Under Open checks, a line \"+ text\" adds a check; hug task strike removes one. -->\n\n")
	fmt.Fprintf(&b, "## Title\n%s\n\n", dr.Title)
	for _, f := range draftFields {
		fmt.Fprintf(&b, "## %s\n%s\n\n", f, dr.Text[f])
	}
	b.WriteString("## Open checks\n")
	for _, c := range dr.Checks {
		switch {
		case c.Raw:
			b.WriteString(c.Text + "\n")
		case c.N == 0:
			b.WriteString("+ " + c.Text + "\n")
		default:
			fmt.Fprintf(&b, "%d. %s\n", c.N, c.Text)
		}
	}
	return b.String()
}

var (
	checkLine = regexp.MustCompile(`^(\d+)\. ?(.*)$`)
	tickedRe  = regexp.MustCompile(`^\[[xX]\]`)
)

// sectionFixes are the commands for what a draft does not hold.
func sectionFix(id, name string) (problem, fix string) {
	switch strings.ToLower(name) {
	case "notes":
		return "notes are not part of a draft", "hug task note " + id + ` "text"`
	case "questions", "answers":
		return "questions and answers are not part of a draft", "hug task answer " + id + ` "text"`
	case "history":
		return "History is written by hug, not edited", "hug task show " + id
	case "acceptance":
		return "the checks are under Open checks", "hug task edit " + id
	case "depends on":
		return "dependencies are not part of a draft", "hug task dep " + id + " --add ID"
	}
	return "not a section of a draft (Title, Goal, Purpose, Principle, Details, Open checks)", "hug task edit " + id
}

// ParseDraft reads a draft's text. A line that cannot be saved is a problem
// with its line and the command that does it; the draft read is what could be.
func ParseDraft(id, text string) (*Draft, []DraftProblem) {
	dr := &Draft{ID: id, Text: map[string]string{}, Lines: map[string]int{}}
	var problems []DraftProblem
	bad := func(n int, line, problem, fix string) {
		problems = append(problems, DraftProblem{Line: n, Text: strings.TrimSpace(line), Problem: problem, Fix: fix})
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	section, known, inComment := "", false, false
	body := map[string][]string{}
	for i, line := range lines {
		n := i + 1
		trim := strings.TrimSpace(line)
		if section == "" && (inComment || strings.HasPrefix(trim, "<!--")) {
			inComment = !strings.Contains(trim, "-->")
			continue
		}
		if strings.HasPrefix(line, DraftMark) {
			bad(n, line, "a marked line is left: keep the text you want, delete the >>> lines", "hug task edit "+id)
			continue
		}
		if strings.HasPrefix(line, "## ") {
			name := strings.TrimSpace(strings.TrimPrefix(line, "## "))
			known = name == "Title" || name == "Open checks"
			for _, f := range draftFields {
				known = known || name == f
			}
			if !known {
				p, fix := sectionFix(id, name)
				bad(n, line, p, fix)
			} else if _, twice := dr.Lines[name]; twice {
				bad(n, line, "this section is there twice", "hug task edit "+id)
			}
			section = name
			dr.Lines[name] = n
			continue
		}
		if section == "" {
			switch {
			case trim == "":
			case strings.HasPrefix(trim, "state:"):
				bad(n, line, "the state is not part of a draft", "hug task set "+id+" --state STATE")
			default:
				bad(n, line, "text above the first section is not saved", "hug task edit "+id)
			}
			continue
		}
		if !known {
			continue // the whole unknown section is refused by its heading
		}
		if section != "Open checks" {
			body[section] = append(body[section], line)
			continue
		}
		switch m := checkLine.FindStringSubmatch(line); {
		case trim == "":
		case m != nil && tickedRe.MatchString(m[2]):
			bad(n, line, "a tick is not part of a draft", "hug task check "+id+" "+m[1]+` "evidence"`)
		case m != nil:
			num, _ := strconv.Atoi(m[1])
			dr.Checks = append(dr.Checks, DraftCheck{N: num, Text: strings.TrimSpace(m[2]), Line: n})
		case strings.HasPrefix(line, "+ ") || line == "+":
			dr.Checks = append(dr.Checks, DraftCheck{Text: strings.TrimSpace(strings.TrimPrefix(line, "+")), Line: n})
		case tickedRe.MatchString(strings.TrimPrefix(trim, "- ")):
			bad(n, line, "a tick is not part of a draft", "hug task check "+id+` N "evidence"`)
		default:
			bad(n, line, `not a check: write "N. text" to change check N, "+ text" to add one`, "hug task edit "+id)
		}
	}
	for _, f := range draftFields {
		dr.Text[f] = strings.TrimSpace(strings.Join(body[f], "\n"))
	}
	title := strings.TrimSpace(strings.Join(body["Title"], " "))
	if nonblank(body["Title"]) > 1 {
		bad(dr.Lines["Title"], "## Title", "the title is one line", "hug task edit "+id)
	}
	dr.Title = title
	return dr, problems
}

func nonblank(ls []string) int {
	n := 0
	for _, l := range ls {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}
	return n
}

// SameText reports whether two drafts say the same.
func (dr *Draft) SameText(o *Draft) bool {
	if dr.Title != o.Title || len(dr.Checks) != len(o.Checks) {
		return false
	}
	for _, f := range draftFields {
		if strings.TrimSpace(dr.Text[f]) != strings.TrimSpace(o.Text[f]) {
			return false
		}
	}
	for i, c := range dr.Checks {
		if c.N != o.Checks[i].N || c.Text != o.Checks[i].Text {
			return false
		}
	}
	return true
}

// ApplyDraft puts what the draft changed from base onto base: the fields and
// checks that differ from the task as base has them, nothing else. A line
// that cannot be applied is a problem.
func ApplyDraft(path string, base []byte, dr *Draft) ([]byte, []DraftProblem, error) {
	was, err := DraftFrom(path, base)
	if err != nil {
		return nil, nil, err
	}
	doc := Parse(path, base)
	var problems []DraftProblem
	badFix := func(n int, text, problem, fix string) {
		problems = append(problems, DraftProblem{Line: n, Text: text, Problem: problem, Fix: fix})
	}
	bad := func(n int, text, problem string) { badFix(n, text, problem, "hug task edit "+dr.ID) }
	if dr.Title != was.Title {
		if dr.Title == "" {
			bad(dr.Lines["Title"], "## Title", "the title is empty")
		} else if e := doc.SetField("title", dr.Title); e != nil {
			return nil, nil, e
		}
	}
	for _, f := range draftFields {
		now, before := strings.TrimSpace(dr.Text[f]), strings.TrimSpace(was.Text[f])
		if now == before {
			continue
		}
		if now == "" {
			cmd := "hug task set " + dr.ID + " --" + strings.ToLower(f) + ` "text"`
			badFix(dr.Lines[f], "## "+f, "the section is empty (or its heading is gone); it is set with "+cmd, cmd)
			continue
		}
		if f == "Goal" {
			if p, long := GoalProblem(now); long {
				bad(dr.Lines[f], "## Goal", p.Text)
				continue
			}
		}
		doc.SetSection(f, now)
	}
	open := map[int]string{}
	for _, c := range was.Checks {
		open[c.N] = c.Text
	}
	var add []string
	kept := map[int]bool{}
	for _, c := range dr.Checks {
		kept[c.N] = true
		if c.N == 0 {
			if c.Text == "" {
				bad(c.Line, "+", "a new check has no text")
				continue
			}
			add = append(add, c.Text)
			continue
		}
		text, ok := open[c.N]
		switch {
		case !ok:
			bad(c.Line, fmt.Sprintf("%d. %s", c.N, c.Text), fmt.Sprintf("check %d is not open: it is ticked, struck out or not there", c.N))
		case c.Text == "":
			bad(c.Line, fmt.Sprintf("%d.", c.N), "the check has no text; hug task strike "+dr.ID+fmt.Sprintf(" %d --reason \"why\" removes it", c.N))
		case c.Text != text:
			if e := doc.SetItemText(c.N, c.Text); e != nil {
				return nil, nil, e
			}
		}
	}
	for _, c := range was.Checks { // a line deleted is not a check removed
		if !kept[c.N] {
			cmd := fmt.Sprintf("hug task strike %s %d --reason \"why\"", dr.ID, c.N)
			badFix(0, fmt.Sprintf("check %d", c.N), "its line is gone from Open checks; nothing is removed by deleting a line, a check is struck out with "+cmd, cmd)
		}
	}
	if len(add) > 0 {
		doc.AddAcceptance(add)
	}
	return doc.Bytes(), problems, nil
}

// Settle is the draft after the board moved on: the board's text, with the
// draft's own changes from base kept; where both changed the same part
// (collided: "title", "## Goal", "check 2") the board's text and the
// draft's stand together between marked lines. Fields it does not know
// come back in unknown.
func Settle(board, base, mine *Draft, collided []string) (out *Draft, unknown []string) {
	hit := map[string]bool{}
	for _, c := range collided {
		hit[c] = true
	}
	out = &Draft{ID: board.ID, Title: board.Title, Text: map[string]string{}, everyText: board.everyText}
	for k, v := range board.Text {
		out.Text[k] = v
	}
	marked := func(board, mine string) string {
		return markBoard + "\n" + board + "\n" + markMine + "\n" + mine + "\n" + markEnd
	}
	used := map[string]bool{}
	if mine.Title != base.Title {
		if hit["title"] && mine.Title != board.Title {
			out.Title = marked(board.Title, mine.Title)
			used["title"] = true
		} else {
			out.Title = mine.Title
		}
	}
	for _, f := range draftFields {
		if strings.TrimSpace(mine.Text[f]) == strings.TrimSpace(base.Text[f]) {
			continue
		}
		if hit["## "+f] && strings.TrimSpace(mine.Text[f]) != strings.TrimSpace(board.Text[f]) {
			out.Text[f] = marked(board.Text[f], mine.Text[f])
			used["## "+f] = true
		} else {
			out.Text[f] = mine.Text[f]
		}
	}
	baseText := map[int]string{}
	for _, c := range base.Checks {
		baseText[c.N] = c.Text
	}
	boardOpen := map[int]string{}
	for _, c := range board.Checks {
		boardOpen[c.N] = c.Text
	}
	mineByN := map[int]DraftCheck{}
	var added []DraftCheck
	for _, c := range mine.Checks {
		if c.N == 0 {
			added = append(added, DraftCheck{Text: c.Text})
		} else {
			mineByN[c.N] = c
		}
	}
	for n := 1; n <= len(board.everyText); n++ {
		text, open := boardOpen[n]
		c, edited := mineByN[n]
		changed := edited && c.Text != baseText[n]
		key := fmt.Sprintf("check %d", n)
		switch {
		case changed && hit[key] && c.Text != board.everyText[n-1]:
			shown := fmt.Sprintf("%d. %s", n, board.everyText[n-1])
			if !open {
				shown += " (ticked or struck out on the board)"
			}
			block := markBoard + "\n" + shown + "\n" + markMine + "\n" + fmt.Sprintf("%d. %s", n, c.Text) + "\n" + markEnd
			out.Checks = append(out.Checks, DraftCheck{N: n, Text: block, Raw: true})
			used[key] = true
		case changed && open:
			out.Checks = append(out.Checks, DraftCheck{N: n, Text: c.Text})
		case open:
			out.Checks = append(out.Checks, DraftCheck{N: n, Text: text})
		}
	}
	out.Checks = append(out.Checks, added...)
	for _, c := range collided {
		if !used[c] {
			unknown = append(unknown, c)
		}
	}
	return out, unknown
}
