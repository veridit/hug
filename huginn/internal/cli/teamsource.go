package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/veridit/hug/huginn/internal/team"
	"github.com/veridit/hug/huginn/internal/tui"
	"github.com/veridit/hug/huginn/piglog"
	"github.com/veridit/hug/internal/shellquote"
)

// TeamSend delivers text from a person to member to (hug msg send); hug sets
// it (huginn/run). nil: the page says it cannot.
var TeamSend func(from, dir, to, text string) error

// teamSource is the TEAM page of hug tui (evkbvm): hug team's own code
// behind the page's five verbs.
type teamSource struct {
	a    *App
	s    *session
	c    team.Config
	user string
}

func (a *App) teamSource(s *session, user string) tui.TeamSource {
	return &teamSource{a: a, s: s, c: team.ForDir(a.Cwd), user: user}
}

func (t *teamSource) Members() ([]tui.TeamMember, error) {
	rows, err := t.c.Rows()
	if err != nil {
		return nil, err
	}
	out := make([]tui.TeamMember, 0, len(rows))
	for _, r := range rows {
		out = append(out, tui.TeamMember{Name: r.Name, Role: r.Role, Icon: r.Icon, Task: r.Task, Title: r.Title,
			State: r.State, Reason: r.Reason, Since: r.Since, Openable: r.Openable, WhyNot: r.WhyNot, Peekable: r.Peekable})
	}
	return out, nil
}

// Costs is what each member has spent on the task in its row, and the task's
// limit: one read of the PiG logs for all rows.
func (t *teamSource) Costs(rows []tui.TeamMember) (map[string]tui.TeamCost, error) {
	want := false
	for _, r := range rows {
		want = want || r.Task != "" && r.Role != "foreman"
	}
	out := map[string]tui.TeamCost{}
	if !want {
		return out, nil
	}
	spends := t.a.spends(t.s)
	limits := map[string]string{}
	for _, tk := range t.s.c.Listed() {
		if b, err := strconv.ParseFloat(tk.Budget, 64); err == nil && b > 0 {
			limits[tk.ID] = limitMoney(b)
		}
	}
	for _, r := range rows {
		if r.Task == "" || r.Role == "foreman" {
			continue // the foreman holds several tasks: no one is its row's
		}
		var mine []piglog.Spend
		for _, s := range piglog.Of(spends, r.Task) {
			if s.Member == r.Name {
				mine = append(mine, s)
			}
		}
		if len(mine) == 0 {
			continue
		}
		_, sum := piglog.Sum(mine)
		out[r.Name] = tui.TeamCost{Task: r.Task, Spent: money(sum.Cost), Of: limits[r.Task]}
	}
	return out, nil
}

// limitMoney is a limit as people write it: $16, $2.50.
func limitMoney(n float64) string {
	if n == float64(int64(n)) {
		return "$" + strconv.FormatInt(int64(n), 10)
	}
	return money(n)
}

func (t *teamSource) Open(name string) (tea.ExecCommand, error) {
	cmd, err := t.c.OpenCmd(name)
	if err != nil {
		return nil, teamError(err)
	}
	return &terminalExec{cmd: cmd, name: name}, nil
}

func (t *teamSource) Peek(name string) (string, error) {
	text, err := t.c.Peek(name)
	return text, teamError(err)
}

func (t *teamSource) Send(name, text string) error {
	if TeamSend == nil {
		return fmt.Errorf("hug cannot send a message from here\nfix: hug msg send %s %s", name, shellquote.Quote(shellquote.Current(), text))
	}
	from := t.user
	if from == "" {
		from = "tui"
	}
	return TeamSend(from, t.a.Cwd, name, text)
}

func (t *teamSource) Stop(name string) error {
	var out bytes.Buffer
	c := t.c
	c.Out = &out
	return teamError(c.Stop(name))
}

func (t *teamSource) Back() string { return t.c.BackWords() }

// teamError is a team error as the page shows it: the problem, then its fix: line.
func teamError(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*team.Error); ok && e.Fix != "" {
		return fmt.Errorf("%s\nfix: %s", e.Problem, e.Fix)
	}
	return err
}

// terminalExec runs cmd on the real terminal, as the editor runs: the
// program reads the terminal itself, so what bubbletea hands over (a pipe
// it fills) is not used. Its last line on stderr says why a run failed.
type terminalExec struct {
	cmd  *exec.Cmd
	name string
}

func (e *terminalExec) SetStdin(io.Reader)  {}
func (e *terminalExec) SetStdout(io.Writer) {}
func (e *terminalExec) SetStderr(io.Writer) {}

func (e *terminalExec) Run() error {
	var tail bytes.Buffer
	e.cmd.Stdin, e.cmd.Stdout = os.Stdin, os.Stdout
	e.cmd.Stderr = io.MultiWriter(os.Stderr, &tail)
	err := e.cmd.Run()
	if err == nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(tail.String()), "\n")
	last := lines[len(lines)-1]
	if len(lines) > 1 && strings.HasPrefix(last, "fix:") {
		last = lines[len(lines)-2] + "\n" + last
	}
	if strings.TrimSpace(last) == "" {
		return fmt.Errorf("hug team run %s failed: %v\nfix: hug team ls", e.name, err)
	}
	return fmt.Errorf("%s", last)
}
