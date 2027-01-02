package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// TeamMember is one row of the TEAM page (evkbvm): a live member of this
// project, as hug team run knows it.
type TeamMember struct {
	Name, Role string
	Icon       string // the face: piginbox.Icon(Name)
	Task       string // the task it holds, "" for none
	Title      string
	State      string // "working", "waiting" or "idle"
	Reason     string // what a waiting member waits for
	Since      time.Time
	Openable   bool
	// WhyNot is what Enter says of a member that cannot be opened, with its
	// fix: line.
	WhyNot   string
	Peekable bool
}

// TeamCost is the spending on one member's task: "$2.01", and with a limit
// set "$2.01 of $16" when the column has room.
type TeamCost struct{ Task, Spent, Of string }

// TeamSource is where the TEAM page gets its rows and does what its keys ask.
// Every method but Open and Back may be slow: the page calls them from
// commands, never from the UI thread. Open only builds the command.
type TeamSource interface {
	Members() ([]TeamMember, error)
	// Costs is what each member has spent on the task in its row, and that
	// task's limit; it reads the PiG logs, so the page asks at most once a
	// minute. rows are the members as last read.
	Costs(rows []TeamMember) (map[string]TeamCost, error)
	// Open is the command that gives member name the whole terminal until
	// its detach key.
	Open(name string) (tea.ExecCommand, error)
	Peek(name string) (string, error)
	Send(name, text string) error
	Stop(name string) error
	// Back is the detach key as a person types it ("Ctrl+Q").
	Back() string
}

// teamAfter is the page's clock: f's message arrives after d. Tests replace it.
var teamAfter = func(d time.Duration, f func() tea.Msg) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return f() })
}

const (
	teamRowsEvery  = 10 * time.Second // the rows, while the page is shown
	teamPeekEvery  = 2 * time.Second  // an open peek
	teamCostsEvery = 5 * time.Minute  // the PiG logs are costly to read (srnb1s)
	teamPeekLines  = 6
)

// Modes of the page's own input.
const (
	teamIdle = iota
	teamTyping
	teamAsking
)

// teamState is the page. on says the page was shown at the last step: it
// is the only thing that starts reading, and gen ends every wait of an
// earlier showing, so a page that is not shown reads nothing.
type teamState struct {
	on       bool
	gen      int
	rows     []TeamMember
	loaded   bool
	err      string
	costs    map[string]TeamCost
	costsDue bool // the first read of the costs waits for the first rows: they name the tasks
	costsAt  time.Time
	costFor  map[string]string // the task of each row when the costs were last asked for
	sel      string            // the name under the cursor
	peekOpen bool
	peekName string
	peekText string
	peekErr  string
	peekSeq  int
	peekAt   time.Time
	mode     int
	target   string // the member a message or a stop is for
	asking   string // the stop question
}

type teamRowsMsg struct {
	gen  int
	rows []TeamMember
	err  error
}
type teamCostsMsg struct {
	gen   int
	costs map[string]TeamCost
	err   error
}
type teamPeekMsg struct {
	gen, seq int
	name     string
	text     string
	err      error
}
type teamTickMsg struct {
	gen, seq int
	peek     bool
}
type teamOpenedMsg struct {
	name string
	err  error
}
type teamDoneMsg struct {
	text string
	err  error
}

// teamShown says the page is on screen: its view, with nothing over it.
func (m model) teamShown() bool { return m.view == "team" && m.opts.Team != nil }

func (m model) teamVisible() bool { return m.teamShown() && !m.help && !m.detail }

// teamSync starts and ends the page's showing after every step: the one
// place that begins reading, so any way into the view (v t, the palette)
// reads the list, and leaving it ends every wait.
func (m model) teamSync(cmd tea.Cmd) (model, tea.Cmd) {
	switch {
	case m.teamShown() && !m.team.on:
		m.team.on = true
		m.team.gen++
		m.team.loaded = false
		m.team.costsDue = true
		cmd = tea.Batch(cmd, m.teamRead(), m.teamTick())
	case !m.teamShown() && m.team.on:
		m.team.on = false
		m.team.peekOpen = false
		m.team.mode = teamIdle
	}
	return m, cmd
}

func (m model) teamTick() tea.Cmd {
	gen := m.team.gen
	return teamAfter(teamRowsEvery, func() tea.Msg { return teamTickMsg{gen: gen} })
}

func (m model) teamRead() tea.Cmd {
	src, gen := m.opts.Team, m.team.gen
	return func() tea.Msg {
		rows, err := src.Members()
		return teamRowsMsg{gen: gen, rows: rows, err: err}
	}
}

func (m model) teamCostsCmd() tea.Cmd {
	src, gen, rows := m.opts.Team, m.team.gen, append([]TeamMember(nil), m.team.rows...)
	return func() tea.Msg {
		costs, err := src.Costs(rows)
		return teamCostsMsg{gen: gen, costs: costs, err: err}
	}
}

// teamPeekArm reads the peek now and arms its next read: one chain per seq.
func (m model) teamPeekArm() tea.Cmd {
	gen, seq := m.team.gen, m.team.peekSeq
	return tea.Batch(m.teamPeekCmd(), teamAfter(teamPeekEvery, func() tea.Msg { return teamTickMsg{gen: gen, seq: seq, peek: true} }))
}

func (m model) teamPeekCmd() tea.Cmd {
	src, gen, seq, name := m.opts.Team, m.team.gen, m.team.peekSeq, m.team.peekName
	return func() tea.Msg {
		text, err := src.Peek(name)
		return teamPeekMsg{gen: gen, seq: seq, name: name, text: text, err: err}
	}
}

// teamStep answers the page's own messages. ok false: not its message.
func (m model) teamStep(msg tea.Msg) (model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case teamRowsMsg:
		if msg.gen != m.team.gen {
			return m, nil, true
		}
		if msg.err != nil {
			m.team.err = oneLine(msg.err.Error())
			return m, nil, true
		}
		m.team.err, m.team.rows, m.team.loaded = "", msg.rows, true
		m.teamKeepCursor()
		if m.team.peekOpen {
			// The member under the peek went away, or has no pane now: the reading ends.
			open := false
			for _, r := range m.team.rows {
				open = open || r.Name == m.team.peekName && r.Peekable
			}
			m.team.peekOpen = open
		}
		// The costs are read when the page opens, when a row's task is not the
		// one they were asked for, on r, and else every 5 minutes (tick).
		if m.team.costsDue || m.teamTaskChanged() {
			return m, m.teamAskCosts(), true
		}
		return m, nil, true
	case teamCostsMsg:
		if msg.gen == m.team.gen && msg.err == nil {
			m.team.costs = msg.costs
		}
		return m, nil, true
	case teamPeekMsg:
		if msg.gen != m.team.gen || msg.seq != m.team.peekSeq || !m.team.peekOpen {
			return m, nil, true
		}
		m.team.peekText, m.team.peekErr, m.team.peekAt = msg.text, "", now()
		if msg.err != nil {
			m.team.peekErr = oneLine(msg.err.Error())
		}
		return m, nil, true
	case teamTickMsg:
		if msg.gen != m.team.gen || !m.teamShown() {
			return m, nil, true // an earlier showing's wait: nothing is read or armed
		}
		if msg.peek {
			if msg.seq != m.team.peekSeq || !m.team.peekOpen {
				return m, nil, true
			}
			gen, seq := m.team.gen, m.team.peekSeq
			again := teamAfter(teamPeekEvery, func() tea.Msg { return teamTickMsg{gen: gen, seq: seq, peek: true} })
			if !m.teamVisible() {
				return m, again, true
			}
			return m, tea.Batch(m.teamPeekCmd(), again), true
		}
		if !m.teamVisible() {
			return m, m.teamTick(), true
		}
		cmd := tea.Batch(m.teamRead(), m.teamTick())
		if now().Sub(m.team.costsAt) >= teamCostsEvery {
			cmd = tea.Batch(cmd, m.teamAskCosts())
		}
		return m, cmd, true
	case teamOpenedMsg:
		if msg.err != nil {
			m.message = teamSay(msg.err.Error())
		}
		if m.teamShown() {
			m.team.sel = msg.name
			return m, m.teamRead(), true
		}
		return m, nil, true
	case teamDoneMsg:
		if msg.err != nil {
			m.message = teamSay(msg.err.Error())
		} else {
			m.message = msg.text
		}
		if m.teamShown() {
			return m, m.teamRead(), true
		}
		return m, nil, true
	}
	return m, nil, false
}

// teamAskCosts reads the costs now and notes which task each row had.
func (m *model) teamAskCosts() tea.Cmd {
	m.team.costsDue, m.team.costsAt = false, now()
	m.team.costFor = map[string]string{}
	for _, r := range m.team.rows {
		m.team.costFor[r.Name] = r.Task
	}
	return m.teamCostsCmd()
}

// teamTaskChanged: a row's task is not the one the costs were asked for.
func (m model) teamTaskChanged() bool {
	for _, r := range m.team.rows {
		if t, ok := m.team.costFor[r.Name]; r.Task != "" && r.Role != "foreman" && (!ok || t != r.Task) {
			return true
		}
	}
	return false
}

// teamSay is an error as the message line takes it: the first line, and the
// fix: line under it.
func teamSay(s string) string { return strings.TrimSpace(s) }

// teamKeepCursor keeps the cursor on the same name when the list changes,
// else on the nearest row.
func (m *model) teamKeepCursor() {
	for _, r := range m.team.rows {
		if r.Name == m.team.sel {
			return
		}
	}
	m.team.sel = ""
	if len(m.team.rows) > 0 {
		m.team.sel = m.team.rows[0].Name
	}
}

func (m model) teamAt() (int, bool) {
	for i, r := range m.team.rows {
		if r.Name == m.team.sel {
			return i, true
		}
	}
	if len(m.team.rows) > 0 {
		return 0, true
	}
	return 0, false
}

// teamPassKeys are the keys the page leaves to the screen's own: quit, the
// view prefix, the palette, find, jump, capture, paste, reload.
var teamPassKeys = map[string]bool{"q": true, "v": true, ":": true, "/": true, "#": true, "S": true, "V": true, "R": true, "esc": true}

// teamKey is a key on the page. ok false: the screen's own key (quit, v,
// the palette, Esc from the page). Every other key the page does not know is
// swallowed, so no task key acts on a task the page does not show.
func (m model) teamKey(msg tea.KeyMsg) (model, tea.Cmd, bool) {
	k := msg.String()
	switch m.team.mode {
	case teamTyping:
		switch k {
		case "esc":
			m.team.mode = teamIdle
			m.input.Blur()
			m.message = ""
			return m, nil, true
		case "enter":
			text, name := strings.TrimSpace(m.input.Value()), m.team.target
			m.team.mode = teamIdle
			m.input.Blur()
			if text == "" {
				m.message = "nothing to send; nothing sent"
				return m, nil, true
			}
			src := m.opts.Team
			return m, func() tea.Msg {
				if err := src.Send(name, text); err != nil {
					return teamDoneMsg{err: err}
				}
				return teamDoneMsg{text: "sent to " + name}
			}, true
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd, true
	case teamAsking:
		name := m.team.target
		m.team.mode, m.team.asking = teamIdle, ""
		if k != "enter" {
			m.message = "not stopped"
			return m, nil, true
		}
		src := m.opts.Team
		return m, func() tea.Msg {
			if err := src.Stop(name); err != nil {
				return teamDoneMsg{err: err}
			}
			return teamDoneMsg{text: "stopped " + name}
		}, true
	}
	if k == "esc" && m.team.peekOpen {
		m.team.peekOpen = false
		return m, nil, true
	}
	if teamPassKeys[k] {
		return m, nil, false
	}
	i, any := m.teamAt()
	switch k {
	case "j", "down", "k", "up":
		if any {
			step := 1
			if k == "k" || k == "up" {
				step = -1
			}
			i = max(0, min(len(m.team.rows)-1, i+step))
			m.team.sel = m.team.rows[i].Name
			if m.team.peekOpen {
				// The peek follows the cursor; the old chain ends with its seq,
				// and a member with no pane ends the reading.
				m.team.peekSeq++
				if r := m.team.rows[i]; !r.Peekable {
					m.team.peekOpen = false
					m.message = "no screen to show: " + r.Name + " is not in a tmux pane"
					return m, nil, true
				}
				m.team.peekName, m.team.peekText = m.team.sel, ""
				return m, m.teamPeekArm(), true
			}
		}
		return m, nil, true
	case "r":
		m.message = ""
		return m, tea.Batch(m.teamRead(), m.teamAskCosts()), true
	case "enter", "m", " ", "s":
		if !any {
			m.message = "nobody runs: nothing to " + map[string]string{"enter": "open", "m": "message", " ": "peek at", "s": "stop"}[k]
			return m, nil, true
		}
	default:
		return m, nil, true
	}
	r := m.team.rows[i]
	switch k {
	case "enter":
		if !r.Openable {
			m.message = r.WhyNot
			return m, nil, true
		}
		ex, err := m.opts.Team.Open(r.Name)
		if err != nil {
			m.message = teamSay(err.Error())
			return m, nil, true
		}
		name := r.Name
		return m, tea.Exec(ex, func(err error) tea.Msg { return teamOpenedMsg{name: name, err: err} }), true
	case "m":
		m.team.mode, m.team.target = teamTyping, r.Name
		m.message = ""
		m.input.Prompt = "message to " + r.Name + ": "
		m.input.SetValue("")
		return m, m.input.Focus(), true
	case "s":
		m.team.mode, m.team.target = teamAsking, r.Name
		m.message = ""
		q := "stop " + r.Name
		switch {
		case r.Role == "foreman":
			q += ", the foreman"
		case r.Task != "":
			q += ", at work on " + r.Task
		}
		m.team.asking = q + "? Enter stops it · any other key cancels"
		return m, nil, true
	case " ":
		if m.team.peekOpen && m.team.peekName == r.Name {
			m.team.peekOpen = false
			return m, nil, true
		}
		if !r.Peekable {
			m.message = "no screen to show: " + r.Name + " is not in a tmux pane"
			return m, nil, true
		}
		m.team.peekOpen, m.team.peekName, m.team.peekText, m.team.peekErr = true, r.Name, "", ""
		m.team.peekSeq++
		return m, m.teamPeekArm(), true
	}
	return m, nil, true
}

// teamMinutes is how long, as the page says it.
func teamMinutes(since time.Time) string {
	if since.IsZero() {
		return ""
	}
	d := now().Sub(since)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d/time.Minute))
	}
	return fmt.Sprintf("%d h %02d min", int(d/time.Hour), int(d%time.Hour/time.Minute))
}

func padTo(s string, n int) string {
	if w := ansi.StringWidth(s); w < n {
		return s + strings.Repeat(" ", n-w)
	}
	return s
}

func padLeft(s string, n int) string {
	if w := ansi.StringWidth(s); w < n {
		return strings.Repeat(" ", n-w) + s
	}
	return s
}

// teamText is the page: a heading, a row per member and, under the row
// the cursor is on, its peek or the input of m.
func (m model) teamText() string {
	w := m.width
	if m.opts.Team == nil {
		return m.styles.accent.Render("TEAM · not available here")
	}
	rows := m.team.rows
	head := "TEAM · reading …"
	switch {
	case m.team.err != "" && !m.team.loaded:
		head = "TEAM · cannot read the team: " + m.team.err
	case m.team.loaded && len(rows) == 0:
		head = "TEAM · nobody runs"
	case m.team.loaded:
		head = fmt.Sprintf("TEAM · %d live · this project", len(rows))
	}
	out := []string{m.styles.accent.Bold(true).Render(fit(head, w))}
	if m.team.loaded && len(rows) == 0 {
		out = append(out, "  No member runs in this project.",
			"  Start one:  hug team run engineer   ("+m.opts.Team.Back()+" brings you back here)")
		return strings.Join(out, "\n")
	}
	nameW, costW := 0, len("this task")
	for _, r := range rows {
		nameW = max(nameW, ansi.StringWidth(r.Name))
	}
	const stateW, minsW = 8, 9
	fixed := 2 + 3 + nameW + 1 + stateW + 1
	// "$2.01 of $16" when a limit is set and the text keeps room; else "$2.01".
	wide := costW
	for _, r := range rows {
		wide = max(wide, ansi.StringWidth(m.teamCostText(r, true)))
	}
	withLimit := wide > costW && w-fixed-(1+minsW+2+wide) >= 30
	if withLimit {
		costW = wide
	}
	right := 1 + minsW + 2 + costW
	room := max(w-fixed-right, 1)
	out = append(out, m.styles.dim.Render(fit(strings.Repeat(" ", fixed)+padTo("", room)+" "+padLeft("quiet for", minsW)+"  "+padLeft("this task", costW), w)))
	for _, r := range rows {
		cur := "  "
		if r.Name == m.team.sel || (m.team.sel == "" && r == rows[0]) {
			cur = "> "
		}
		var text string
		switch {
		case r.Role == "foreman":
			text = "runs the board" // it holds several tasks: none is its row
		case r.State == "waiting" && r.Reason != "" && r.Task != "":
			// The task first, as in the other rows; its title where there is room.
			text = r.Task + " " + r.Reason
			if left := room - ansi.StringWidth(text) - 3; r.Title != "" && left >= 12 {
				text += " · " + ansi.Truncate(r.Title, left, "…")
			}
		case r.State == "waiting" && r.Reason != "":
			text = r.Reason
		case r.Task == "":
			text = "(no task)"
		case r.Title == "":
			text = r.Task
		default:
			text = r.Task + " " + ansi.Truncate(r.Title, max(room-ansi.StringWidth(r.Task)-1, 0), "…")
		}
		text = ansi.Truncate(text, room, "…")
		line := cur + padTo(r.Icon, 2) + " " + padTo(r.Name, nameW) + " " + padTo(r.State, stateW) + " " +
			padTo(text, room) + " " + padLeft(teamMinutes(r.Since), minsW) + "  " + padLeft(m.teamCostText(r, withLimit), costW)
		if cur == "> " {
			line = m.styles.accent.Render(fit(line, w))
		}
		out = append(out, fit(line, w))
		if m.team.peekOpen && m.team.peekName == r.Name {
			out = append(out, m.teamPeekLines(r.Name, max(teamPeekLines, m.bodyHeight()-(2+len(rows)+1)))...)
		}
	}
	switch {
	case m.team.mode == teamTyping:
		out = append(out, "", "  "+m.input.View())
	case m.team.mode == teamAsking:
		out = append(out, "", "  "+m.team.asking)
	}
	return strings.Join(out, "\n")
}

// teamCostText is what member name has spent on the task in its row, with
// the task's limit when asked: "" until the costs are read, and for no task.
func (m model) teamCostText(r TeamMember, limit bool) string {
	c := m.team.costs[r.Name]
	if c.Spent == "" || r.Task == "" || c.Task != r.Task || r.Role == "foreman" {
		return "" // read for another task, or the foreman's: nothing beside this row
	}
	if limit && c.Of != "" {
		return c.Spent + " of " + c.Of
	}
	return c.Spent
}

func (m model) teamPeekLines(name string, n int) []string {
	w := m.width
	title := fmt.Sprintf("  ── %s · its screen, as of %s ", name, m.team.peekAt.Format("15:04:05"))
	if m.team.peekAt.IsZero() {
		title = fmt.Sprintf("  ── %s · its screen ", name)
	}
	rule := title + strings.Repeat("─", max(w-ansi.StringWidth(title), 0))
	out := []string{m.styles.dim.Render(fit(rule, w))}
	if m.team.peekErr != "" {
		return append(out, "  "+m.team.peekErr)
	}
	lines := strings.Split(strings.TrimRight(ansi.Strip(m.team.peekText), "\n "), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for _, l := range lines {
		out = append(out, "  "+fit(strings.TrimRight(l, " "), max(w-2, 1)))
	}
	return out
}

// teamHelp is the ? screen on the page: its own keys first.
func (m model) teamHelp() helpSection {
	back := "Ctrl+Q"
	if m.opts.Team != nil {
		back = m.opts.Team.Back()
	}
	return helpSection{"TEAM · the members of this project", []helpRow{
		row("j/k ↑/↓", "move between members", "j", "k", "up", "down"),
		row("Enter", "open the member's own screen, the whole terminal; "+back+" brings you back to this row and it runs on", "enter"),
		row(back, "in a member's screen: back to this page (the member keeps running)"),
		row("m", "message the member (hug msg send); Enter sends, Esc cancels", "m"),
		row("Space", "peek: what its screen shows now, read every 2 s; Space or Esc closes", " "),
		row("s", "stop that member (asks first; Enter stops it)", "s"),
		row("r", "read the list again (it also reads every 10 s while shown)", "r"),
	}}
}
