package team

import (
	"strings"
	"testing"
)

// d4tcja: the engineer and the mechanic are told, in one phrase each, that a
// bug's review takes --siblings WORD.
func TestEngineerAndMechanicTextsNameTheSiblingsFlag(t *testing.T) {
	for _, role := range []string{"engineer", "mechanic"} {
		if !strings.Contains(defaultText(role), "--siblings WORD") {
			t.Errorf("%s.md does not name --siblings WORD for a bug's review", role)
		}
	}
}
