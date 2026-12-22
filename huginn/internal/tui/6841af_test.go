package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// 6841af check 1: the overview and the list name N in the palette at
// 100x30 (the footer holds only the common keys, chevj1), and ? help shows N new task on its first screen at 80x24.
func TestOverviewAndListNameNewTask(t *testing.T) {
	t.Parallel()
	for _, view := range []string{"overview", "list"} {
		for _, size := range [][2]int{{100, 30}, {80, 24}} {
			m := manyModel(t)
			m.view = view
			m.width, m.height = size[0], size[1]
			m.resize()
			screen := ansi.Strip(m.View())
			lines := strings.Split(strings.TrimRight(screen, "\n"), "\n")
			if row, ok := paletteRow(m, "new"); !ok || row.key != "N" { // off the bar (chevj1)
				t.Errorf("%s %dx%d: the palette has no 'new' row showing N: %v %q", view, size[0], size[1], ok, row.key)
			}
			if foot := lines[len(lines)-1]; !strings.Contains(foot, "? help") {
				t.Errorf("%s %dx%d: the footer lost ? help:\n%s", view, size[0], size[1], foot)
			}
			help := ansi.Strip(press(m, "?").View())
			if !strings.Contains(help, "new task") {
				t.Errorf("%s %dx%d: the first help screen lacks N new task:\n%s", view, size[0], size[1], help)
			}
		}
	}
}
