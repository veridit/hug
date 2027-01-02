package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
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

// TeamSource is where the TEAM page gets its rows and does what its keys ask.
// Every method may be slow: the page calls them from commands, never from the
// UI thread.
type TeamSource interface {
	Members() ([]TeamMember, error)
	// Costs is each member's spending today as shown ("$1.20"); it reads the
	// PiG logs, so the page asks at most once a minute.
	Costs() (map[string]string, error)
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

// Messages of the page.
type teamOpenedMsg struct {
	name string
	err  error
}
type teamCostsMsg struct{}
