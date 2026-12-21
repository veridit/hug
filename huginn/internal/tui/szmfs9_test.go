package tui

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// szmfs9: a row's ⎘N is its own dim column after the progress, before the
// type: title, progress, files, type; progress and files read tight
// ('◕3/4 ⎘1'), one space between the groups, and a space only ever
// separates groups.

// rowText is the plain screen line of task id in view at width w.
func rowText(t *testing.T, m model, view string, w int, id string) string {
	t.Helper()
	for _, line := range strings.Split(ansi.Strip(viewAt(m, view, w)), "\n") {
		if strings.Contains(line, id) {
			return line
		}
	}
	t.Fatalf("no row for %s in %s at %d", id, view, w)
	return ""
}

// cellAt is the display column where sub starts in line.
func colOf(line, sub string) int {
	i := strings.Index(line, sub)
	if i < 0 {
		return -1
	}
	return utf8.RuneCountInString(line[:i])
}

// check 4 and 6: 000001 (two files, ○2 checks) reads '○2 ⎘2 feature' (the
// progress column is as wide as '◑1/2' on every row): the
// count right of the progress, before the type, tight cells; the title is
// no longer prefixed by it.
func TestFilesColumnFollowsProgress(t *testing.T) {
	t.Parallel()
	m, _ := filesModel(t)
	for _, view := range []string{"list", "overview"} {
		with := rowText(t, m, view, 140, "000001")
		if !regexp.MustCompile(`○2 +⎘2 feature`).MatchString(with) {
			t.Fatalf("%s: want '○2 ⎘2 feature' (progress, files, type; the progress column pads to '◑1/2'):\n%s", view, with)
		}
		if strings.Contains(with, "⎘2 Feature") || strings.Contains(with, "· ⎘") {
			t.Fatalf("%s: the count still leads the title:\n%s", view, with)
		}
		if view == "overview" {
			continue // 000009 is below the fold there; the list shows the blank cell
		}
		without := rowText(t, m, view, 140, "000009")
		if !regexp.MustCompile(`○2 +spike`).MatchString(without) || strings.Contains(without, "⎘") {
			t.Fatalf("%s: a row without files leaves the cell blank, type in the same column:\n%s", view, without)
		}
		if colOf(with, "feature") != colOf(without, "spike") {
			t.Fatalf("%s: type starts at %d with files, %d without", view, colOf(with, "feature"), colOf(without, "spike"))
		}
	}
}

// check 4: rows with and without files start their titles in the same
// column, and cut them at the same one.
func TestTitlesStartInOneColumn(t *testing.T) {
	t.Parallel()
	m, _ := filesModel(t)
	with := rowText(t, m, "list", 140, "000001")
	without := rowText(t, m, "list", 140, "000002")
	if a, b := colOf(with, "compiler · "), colOf(without, "compiler · "); a < 0 || a != b {
		t.Fatalf("titles start at %d with files, %d without:\n%s\n%s", a, b, with, without)
	}
	if a, b := colOf(with, "Feature task 01"), colOf(without, "Bug task 02"); a != b {
		t.Fatalf("text starts at %d with files, %d without:\n%s\n%s", a, b, with, without)
	}
	if a, b := colOf(with, "ready"), colOf(without, "active"); a != b {
		t.Fatalf("stage at %d with files, %d without", a, b)
	}
}

// check 6: no space inside a cell: '◑1/2', never '◑ 1/2'; a closed task's
// '●3' and an untouched '○3' likewise.
func TestProgressReadsTight(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		done, total int
		want        string
	}{{0, 3, "○3"}, {1, 2, "◑1/2"}, {3, 4, "◕3/4"}} {
		if got := progressText(withChecks(c.done, c.total)); got != c.want {
			t.Errorf("progressText(%d/%d) = %q, want %q", c.done, c.total, got, c.want)
		}
	}
	m, _ := filesModel(t)
	if row := rowText(t, m, "list", 140, "000002"); !strings.Contains(row, "◑1/2 ") || strings.Contains(row, "◑ 1/2") {
		t.Fatalf("progress not tight:\n%s", row)
	}
}

// check 4: the count is dim, like the other quiet cells.
func TestFilesColumnIsDim(t *testing.T) {
	m, _ := filesModel(t)
	m.styles = newTheme()
	m.styles.renderer.SetColorProfile(termenv.TrueColor)
	m.styles.renderer.SetHasDarkBackground(true)
	m.width, m.height = 140, 30
	m.resize()
	m.setView("list")
	var row string
	for _, line := range strings.Split(m.View(), "\n") {
		if strings.Contains(line, "000001") {
			row = line
		}
	}
	if !strings.Contains(row, m.styles.dim.Render("⎘2")) {
		t.Fatalf("⎘2 is not dim: %q", row)
	}
}

// check 2: the files column goes before anything else gives way: while it
// is drawn the title keeps titleMin, and any width that dropped the
// owner's cut, a column or the title's cells has dropped it already.
func TestFilesColumnDropsFirst(t *testing.T) {
	t.Parallel()
	m, _ := filesModel(t)
	if m.filesWidth() == 0 {
		t.Fatal("the board has files and filesWidth is 0")
	}
	names := len("an-agent-with-a-very-long-name-indeed")
	shown := 0
	for w := 30; w <= 200; w++ {
		for _, owner := range []int{0, 30} {
			c := m.rowLayout(w, false, owner, names)
			if c.files > 0 {
				shown++
				if c.title < titleMin {
					t.Errorf("w=%d owner=%d: files drawn, title %d < %d", w, owner, c.title, titleMin)
				}
			}
			if c.files == 0 && c.status && c.kind && c.priority && c.title > titleMin+m.filesWidth() && owner == 0 {
				t.Errorf("w=%d: files dropped with %d cells to spare: %+v", w, c.title, c)
			}
			if c.files > 0 && (!c.status || !c.kind || !c.priority) {
				t.Errorf("w=%d owner=%d: a column dropped before files: %+v", w, owner, c)
			}
		}
	}
	if shown == 0 {
		t.Fatal("the files column is never drawn")
	}
}

// check 2 (golden): at 60 columns the count column is gone and the title
// is no shorter for it; at 100 it stands between the progress and type.
func TestFilesColumnGolden(t *testing.T) {
	t.Parallel()
	m, _ := filesModel(t)
	var out []string
	for _, w := range []int{60, 100} {
		for _, view := range []string{"list", "board"} {
			out = append(out, "== "+view+" at "+strconv.Itoa(w), ansi.Strip(viewAt(m, view, w)))
		}
	}
	golden(t, filepath.Join("testdata", "szmfs9", "files-column.txt"), "TestFilesColumnGolden", regexp.MustCompile(`(?m) +$`).ReplaceAllString(strings.Join(out, "\n"), "")+"\n")
}

// No task has checks, one has files: the files still show (the cell is
// the ✓ cell's neighbour, not part of it being there).
func TestFilesShowWithoutChecks(t *testing.T) {
	t.Parallel()
	m, _ := filesModel(t)
	for i := range m.all {
		m.all[i].Acceptance = nil
	}
	m.progressCols = 0
	m.width, m.height = 140, 30
	m.resize()
	m.setView("list")
	if c := m.columnLayout(); !gridColumns[3].shown(c) {
		t.Fatalf("the cursor skips the ✓ cell that holds the files: %+v", c)
	}
	row := rowText(t, m, "list", 140, "000001")
	if !strings.Contains(row, "⎘2 feature") || strings.Contains(row, "○") {
		t.Fatalf("files not before type without checks:\n%s", row)
	}
}
