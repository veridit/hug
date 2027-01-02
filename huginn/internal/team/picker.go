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
	"github.com/charmbracelet/x/term"

	"github.com/veridit/hug/huginn/internal/task"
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
var isTerminal = defaultIsTerminal

// defaultIsTerminal asks term.IsTerminal, as all of hug does: /dev/null is a
// character device too (kbtgaf).
func defaultIsTerminal() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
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
	Model string // the model line shown while the cursor is on it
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
// harness, or a live foreman member of this board; "" when none. sessions say
// where. The picker and hug team run foreman read it alike.
func (c Config) foremanRunning() (who string, sessions []string) {
	if co, live := c.coordinatorLive(); len(live) > 0 {
		return co, live
	}
	for _, l := range c.liveMembers() {
		if l.Role == Foreman && c.here(l.Board) {
			return l.Name, []string{"hug team run foreman, name " + l.Name + " (pig)"}
		}
	}
	return "", nil
}

// harnessOf is the harness a session line ends with, "(jcode)", "" when it
// names none.
func harnessOf(session string) string {
	if !strings.HasSuffix(session, ")") {
		return ""
	}
	i := strings.LastIndex(session, "(")
	if i < 0 {
		return ""
	}
	return session[i+1 : len(session)-1]
}

// foremanBusy says who runs the foreman, where, and what to do: the one
// wording of the picker's foreman line and of hug team run foreman's refusal.
func foremanBusy(who string, sessions []string) string {
	s := who + " is running"
	if len(sessions) > 0 {
		if h := harnessOf(sessions[0]); h != "" {
			s += " in " + h
		}
	}
	return s + ": end that session first"
}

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
		in := "running"
		if h := harnessOf(live[0]); h != "" {
			in = "in " + h
		}
		out = append(out, piginbox.Icon(co)+" "+co+"  "+Foreman+"  "+in)
	}
	return out
}

// doingOf says what member name is on, read as the team heading reads it
// (piginbox.BoardRows): the task it works on, its title and its wait.
func (c Config) doingOf(name string) string {
	if DoingRows == nil {
		return ""
	}
	b, err := DoingRows(name, c.Cwd)
	if err != nil {
		return ""
	}
	row, ok := piginbox.BoardRows(b, task.Zone())[name]
	if !ok {
		return "no task"
	}
	s := row.Task
	if row.Title != "" {
		s += " " + row.Title
	}
	if row.Wait != "" {
		s += " · " + row.Wait
	}
	return s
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
		return "hug could not look for a task for " + c.Name + ": " + err.Error()
	case id == "":
		return "nothing is queued for " + c.Name
	}
	return "takes " + id + " " + title
}

// pickerModel is what hug team run with no role shows.
func (c Config) pickerModel(width int) picker {
	m := picker{running: c.runningLines(), width: width}
	who, sessions := c.foremanRunning()
	ms, _ := c.members()
	for _, r := range c.roleNames() {
		e := pickEntry{Arg: r, Label: r, Brief: c.briefOf(r), Model: c.modelLine(r)}
		switch {
		case r == Foreman && who != "":
			e.Brief, e.Off = foremanBusy(who, sessions), true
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
		e := pickEntry{Arg: n, Label: n, Brief: "member, " + ms[n].Role, Model: c.modelLine(n)}
		if ms[n].Role == Foreman && who != "" {
			e.Brief, e.Off = foremanBusy(who, sessions), true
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
	if m.cur < len(m.entries) && m.entries[m.cur].Model != "" {
		line(m.entries[m.cur].Model)
	}
	line("j/k or arrows move, Enter starts, Esc starts nothing")
	return b.String()
}

// pigDefault is the model pig starts on when none is given, as provider/model
// from pig's settings.json; "" when it cannot be read.
func (c Config) pigDefault() string {
	agent := envValue(c.Env, "PIG_CODING_AGENT_DIR")
	if agent == "" {
		home := envValue(c.Env, "HOME")
		if home == "" {
			var err error
			if home, err = os.UserHomeDir(); err != nil {
				return ""
			}
		}
		agent = filepath.Join(home, ".pig", "agent")
	}
	b, err := os.ReadFile(filepath.Join(agent, "settings.json"))
	if err != nil {
		return ""
	}
	var st struct {
		Provider string `json:"defaultProvider"`
		Model    string `json:"defaultModel"`
	}
	if json.Unmarshal(b, &st) != nil || st.Model == "" {
		return ""
	}
	if st.Provider != "" && !strings.Contains(st.Model, "/") {
		return st.Provider + "/" + st.Model
	}
	return st.Model
}

// modelLine says which model starting arg would use: --model, else the role's
// or member's own, else pig's default.
func (c Config) modelLine(arg string) string {
	given := c.Model
	rc, _, err := c.resolve(arg)
	switch {
	case err != nil:
		return ""
	case given != "":
		return "model: " + given + " (--model)"
	case rc.Model != "":
		return "model: " + rc.Model + " (the role's own; --model NAME changes it)"
	}
	if d := c.pigDefault(); d != "" {
		return "model: " + d + " (pig's default; --model NAME changes it)"
	}
	return "model: pig's default"
}
