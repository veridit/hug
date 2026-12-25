package cli

import (
	"strings"
	"testing"
)

// fy8hh9: help examples name an invented person, never one of hug's board.
func TestHelpNamesNoRealPerson(t *testing.T) {
	t.Parallel()
	for _, n := range []string{"Jørgen", "jhf", "Fjeld", "jorgen"} {
		for _, cmd := range []string{"wait", "ask", "deduce", "review", "set", "new", "take", "done"} {
			if strings.Contains(commandHelp(cmd), n) {
				t.Errorf("hug task %s --help names %q: use an invented person (Mia Holt, mia)", cmd, n)
			}
		}
	}
}
