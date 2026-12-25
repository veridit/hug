package team

import (
	"strings"
	"testing"
)

// z64afg check 3 has no data because nothing asks a member for an estimate:
// the engineer and mechanic texts say to take a task with --estimate, and how
// to guess it (the median of done tasks, about 1.07 dollars).
func TestEngineerAndMechanicTextsAskForAnEstimate(t *testing.T) {
	for _, role := range []string{"engineer", "mechanic"} {
		text := defaultText(role)
		if !strings.Contains(text, "--estimate") {
			t.Errorf("%s.md does not say to take a task with --estimate", role)
		}
		if !strings.Contains(text, "1.07") {
			t.Errorf("%s.md does not say how to guess it (the median of done tasks, 1.07 dollars)", role)
		}
	}
	// The engineer's take line is the one that carries the flag, in one line.
	for _, l := range strings.Split(defaultText("engineer"), "\n") {
		if strings.Contains(l, "hug task take ID") && !strings.Contains(l, "--estimate USD") {
			t.Errorf("the engineer's take line has no --estimate USD: %q", l)
		}
	}
}
