package team

import (
	"strings"
	"testing"
)

// z64afg check 3 has no data because nothing asks a member for an estimate:
// the engineer and mechanic texts say to take a task with --estimate, and how
// to find the number to start from (hug task ls --state done --cost), with no
// dollar figure of this project: hug ships to other projects.
func TestEngineerAndMechanicTextsAskForAnEstimate(t *testing.T) {
	for _, role := range []string{"engineer", "mechanic"} {
		text := defaultText(role)
		if !strings.Contains(text, "--estimate") {
			t.Errorf("%s.md does not say to take a task with --estimate", role)
		}
		if !strings.Contains(text, "hug task ls --state done --cost") {
			t.Errorf("%s.md does not name the command that shows what done tasks cost", role)
		}
		if strings.Contains(text, "1.07") {
			t.Errorf("%s.md carries a dollar figure that is true only in one project", role)
		}
	}
	// The engineer's take line is the one that carries the flag, in one line.
	for _, l := range strings.Split(defaultText("engineer"), "\n") {
		if strings.Contains(l, "hug task take ID") && !strings.Contains(l, "--estimate USD") {
			t.Errorf("the engineer's take line has no --estimate USD: %q", l)
		}
	}
}
