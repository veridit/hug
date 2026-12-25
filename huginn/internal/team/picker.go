package team

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/veridit/hug/huginn/piginbox"
)

// briefs say in plain words what a built-in role does, at most BriefMax
// characters (ygjs8g). A project's own role shows its first sentence instead.
var briefs = map[string]string{
	"architect": "designs and rules, writes no code",
	"engineer":  "builds a task from its design note",
	"mechanic":  "bounded jobs: a test, a rebase, a script",
	Foreman:     "runs the board, reviews and lands",
}

// BriefMax is the longest brief a role line shows.
const BriefMax = 40

// Queued is the task hug task next --mine gives member name in folder dir:
// the same command the member runs first, read only (ygjs8g). hug sets it;
// id "" means nothing is queued. nil: the picker does not say.
var Queued func(name, dir string) (id, title string, err error)

// isTerminal says whether hug team run may ask a question: stdin and stdout
// are a terminal. Tests set it.
var isTerminal = func() bool {
	in, e1 := os.Stdin.Stat()
	out, e2 := os.Stdout.Stat()
	return e1 == nil && e2 == nil && in.Mode()&os.ModeCharDevice != 0 && out.Mode()&os.ModeCharDevice != 0
}

// runPicker shows the picker and returns the entry chosen, nil for Esc. Tests
// drive the model instead.
var runPicker = func(m picker, in io.Reader, out io.Writer) (*pickEntry, error) {
	fin, err := tea.NewProgram(m, tea.WithInput(in), tea.WithOutput(out)).Run()
	if err != nil {
		return nil, err
	}
	return fin.(picker).chosen, nil
}

type pickEntry struct {
	Arg   string // what hug team run takes: a role or a member's name
	Label string
	Brief string
	Note  string // a second line: the task it would take
	Off   bool   // cannot be chosen: Brief says why
}

type picker struct {
	running []string
	entries []pickEntry
	cur     int
	width   int
	chosen  *pickEntry
}

// foremanRunning is who runs the foreman now: the board's coordinator in any
// harness, or a live foreman member of this board; "" when none. The picker
// and hug team run foreman read it alike.
func (c Config) foremanRunning() (who, detail string) {
	if co, live := c.coordinatorLive(); len(live) > 0 {
		return co, strings.Join(live, "; ")
	}
	for _, l := range c.liveMembers() {
		if l.Role == Foreman && c.here(l.Board) {
			return l.Name, "hug team run"
		}
	}
	return "", ""
}

// foremanBusy is the foreman line's text: one wording for the picker.
func foremanBusy(who string) string { return who + " is running: end that session first" }

// runningLines is one line per member running on this board, then the
// coordinator when it runs in another harness.
func (c Config) runningLines() []string {
	var out []string
	listed := map[string]bool{}
	for _, l := range c.liveMembers() {
		if !c.here(l.Board) {
			continue
		}
		listed[l.Name] = true
		out = append(out, piginbox.Icon(l.Name)+" "+l.Name+"  "+l.Role+"  "+c.doingOf(l.Name))
	}
	if co, live := c.coordinatorLive(); len(live) > 0 && !listed[co] {
		out = append(out, piginbox.Icon(co)+" "+co+"  "+Foreman+"  "+strings.Join(live, "; "))
	}
	return out
}

// doingOf says what member name is on: its task with title and what the task
// waits on, from the same rows the liveness watcher reads.
func (c Config) doingOf(name string) string {
	if DoingRows == nil {
		return ""
	}
	b, err := DoingRows(name, c.Cwd)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		var r liveRow
		if json.Unmarshal([]byte(line), &r) != nil || r.ID == "" {
			continue
		}
		s := r.ID
		if r.Title != "" {
			s += " " + r.Title
		}
		if r.Stage == "waiting" {
			switch {
			case r.Waiting.Until != "":
				s += " · waits until " + r.Waiting.Until
			default:
				for _, w := range r.Waits {
					if !w.Met {
						s += " · waits on " + w.Text
						break
					}
				}
			}
		}
		return s
	}
	return "no task"
}

// briefOf is the role line's text: the built-in brief, or a project role's
// first sentence.
func (c Config) briefOf(role string) string {
	if b, ok := briefs[role]; ok {
		return b
	}
	for _, d := range c.teamDirs() {
		b, err := os.ReadFile(filepath.Join(d, role+".md"))
		if err != nil {
			continue
		}
		_, _, body := frontMatter(string(b))
		for _, l := range strings.Split(body, "\n") {
			l = strings.TrimSpace(l)
			if l == "" || strings.HasPrefix(l, "#") {
				continue
			}
			if i := strings.Index(l, ". "); i > 0 {
				l = l[:i+1]
			}
			return pickCut(l, BriefMax)
		}
	}
	return ""
}

// wouldTake says which task a new engineer or mechanic starts on, as the
// member itself finds it: --task, else what hug task next --mine gives its
// name, which a new name has none of.
func (c Config) wouldTake() string {
	switch {
	case c.Task != "":
		return "takes task " + c.Task
	case c.Name == "":
		return "no task queued: a new name has none (--task ID gives one)"
	case Queued == nil:
		return ""
	}
	id, title, err := Queued(c.Name, c.Cwd)
	switch {
	case err != nil:
		return ""
	case id == "":
		return "nothing is queued for " + c.Name
	}
	return "takes " + id + " " + title
}

// pickerModel is what hug team run with no role shows.
func (c Config) pickerModel(width int) picker {
	m := picker{running: c.runningLines(), width: width}
	who, _ := c.foremanRunning()
	ms, _ := c.members()
	for _, r := range c.roleNames() {
		e := pickEntry{Arg: r, Label: r, Brief: c.briefOf(r)}
		switch {
		case r == Foreman && who != "":
			e.Brief, e.Off = foremanBusy(who), true
		case r == "engineer" || r == "mechanic":
			e.Note = c.wouldTake()
		}
		m.entries = append(m.entries, e)
	}
	var names []string
	for n, mem := range ms {
		if mem.Harness == "" || strings.EqualFold(mem.Harness, "pig") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		e := pickEntry{Arg: n, Label: n, Brief: "member, " + ms[n].Role}
		if ms[n].Role == Foreman && who != "" {
			e.Brief, e.Off = foremanBusy(who), true
		}
		m.entries = append(m.entries, e)
	}
	for m.cur < len(m.entries) && m.entries[m.cur].Off {
		m.cur++
	}
	return m
}

// Pick asks which role to start and returns it; ok false when the person
// pressed Esc: nothing starts.
func (c Config) Pick(in io.Reader, out io.Writer) (arg string, ok bool, err error) {
	e, err := runPicker(c.pickerModel(80), in, out)
	if err != nil || e == nil {
		return "", false, err
	}
	return e.Arg, true, nil
}

func (m picker) Init() tea.Cmd { return nil }

func (m picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tea.KeyMsg:
		if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 && !msg.Paste {
			// Fast input arrives as one message: "jj" is two keys.
			for _, r := range msg.Runes {
				next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				m = next.(picker)
				if cmd != nil || m.chosen != nil {
					return m, cmd
				}
			}
			return m, nil
		}
		switch msg.String() {
		case "esc", "q", "ctrl+c":
			return m, tea.Quit
		case "j", "down":
			m.step(1)
		case "k", "up":
			m.step(-1)
		case "enter":
			if m.cur < len(m.entries) && !m.entries[m.cur].Off {
				e := m.entries[m.cur]
				m.chosen = &e
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

// step moves the cursor to the next entry that can be chosen.
func (m *picker) step(d int) {
	for i := m.cur + d; i >= 0 && i < len(m.entries); i += d {
		if !m.entries[i].Off {
			m.cur = i
			return
		}
	}
}

// pickCut shortens s to n characters, ending in … when it had to.
func pickCut(s string, n int) string {
	if cells(s) <= n {
		return s
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		if w+cells(string(r)) > n-1 {
			break
		}
		b.WriteRune(r)
		w += cells(string(r))
	}
	return strings.TrimRight(b.String(), " ") + "…"
}

// cells is the width of s in terminal cells: a symbol beyond the Latin and
// punctuation blocks (an icon) counts two.
func cells(s string) int {
	n := 0
	for _, r := range s {
		n++
		if r >= 0x2e80 || (r >= 0x1100 && r < 0x1200) {
			n++
		}
	}
	return n
}

func (m picker) View() string {
	w := m.width
	if w <= 0 {
		w = 80
	}
	var b strings.Builder
	line := func(s string) { fmt.Fprintln(&b, pickCut(s, w-1)) }
	line("Running now")
	if len(m.running) == 0 {
		line("  nobody")
	}
	for _, r := range m.running {
		line("  " + r)
	}
	line("")
	line("Start a new pig as")
	pad := 0
	for _, e := range m.entries {
		pad = max(pad, utf8.RuneCountInString(e.Label))
	}
	for i, e := range m.entries {
		mark := "  "
		if i == m.cur {
			mark = "> "
		}
		line(mark + e.Label + strings.Repeat(" ", pad-utf8.RuneCountInString(e.Label)) + "  " + e.Brief)
		if e.Note != "" {
			line("  " + strings.Repeat(" ", pad) + "  " + e.Note)
		}
	}
	line("")
	line("j/k or arrows move, Enter starts, Esc starts nothing")
	return b.String()
}
