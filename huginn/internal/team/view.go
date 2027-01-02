package team

import (
	"os/exec"
	"time"
)

// Row is one live member as the TEAM page of hug tui shows it (evkbvm).
type Row struct {
	Name, Role, Icon string
	Task, Title      string
	State            string // "working", "waiting" or "idle"
	Reason           string // what a waiting member waits for
	Since            time.Time
	Openable         bool
	WhyNot           string // Enter's answer for a member that cannot be opened, with its fix: line
	Peekable         bool
}

// Rows is this project's live members, and the coordinator when it runs in another harness.
func (c Config) Rows() ([]Row, error) { return nil, nil }

// Peek is the last screen of the member's tmux pane, read once.
func (c Config) Peek(name string) (string, error) { return "", nil }

// OpenCmd is the command that opens member name on the terminal: hug team run NAME.
func (c Config) OpenCmd(name string) (*exec.Cmd, error) { return nil, nil }

// BackWords is the detach key as a person types it.
func (c Config) BackWords() string { return "" }
