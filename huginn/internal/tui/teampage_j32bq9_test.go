package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// j32bq9 check 2: the TEAM page says each member's role, right after the
// name, as the pig panel does; the roles line up; narrow, the role stays.
func TestTheTeamPageShowsEachMembersRoleAfterItsName(t *testing.T) {
	for _, w := range []int{100, 70, 60} {
		f := threeMembers()
		m := teamModel(t, f)
		m.width = w
		m.resize()
		m = teamStep(t, m, "v", "t")
		col := -1
		for _, c := range []struct{ name, role, state string }{{"sheep", "engineer", "working"}, {"badger", "engineer", "idle"}, {"crab", "foreman", "waiting"}} {
			row := teamRow(t, m, c.name)
			in, ir, is := strings.Index(row, c.name), strings.Index(row, c.role), strings.Index(row, c.state)
			if in < 0 || ir < in || is < ir {
				t.Errorf("at %d %s: want name, role %q, state in that order: %q", w, c.name, c.role, row)
				continue
			}
			if at := ansi.StringWidth(row[:ir]); col >= 0 && at != col {
				t.Errorf("at %d the roles start in different columns (%d, %d): %q", w, col, at, row)
			} else {
				col = at
			}
			if ansi.StringWidth(row) > w {
				t.Errorf("at %d %s: %d wide: %q", w, c.name, ansi.StringWidth(row), row)
			}
		}
	}
}
