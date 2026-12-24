package tui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// statusBoard is stageBoard with jhf as the viewer and a question to him on
// aaaaaa's open check.
func statusBoard(t *testing.T) model {
	t.Helper()
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	m.opts.User = "jhf"
	if err := os.WriteFile(filepath.Join(m.store.Root, "hug.toml"), []byte("[people.jhf]\nname = \"Jørgen H. Fjeld\"\nemail = [\"jorgen@veridit.no\"]\n\n[board]\ncoordinator = \"crab\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.Ask("aaaaaa", task.Question{What: "Jørgen confirms the header after release", For: "jhf", Check: 2}, "crab"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	return m
}

// zpywwm check 2: a task asked of the viewer shows the board's sub-line
// under its title: "└ asked: check N · text · who", since at the right.
func TestPageHeaderShowsTheAskedLine(t *testing.T) {
	m := statusBoard(t)
	var golden []string
	for _, w := range []int{80, 100} {
		lines := openHeader(t, m, "aaaaaa", w)
		last := lines[len(lines)-1]
		if !strings.HasPrefix(strings.TrimSpace(last), "└ asked: check 2 · Jørgen confirms the header") || !strings.Contains(last, "since ") {
			t.Fatalf("at %d: the last header line is not the asked line: %q", w, last)
		}
		golden = append(golden, "== aaaaaa asked of jhf at "+strconv.Itoa(w))
		golden = append(golden, lines...)
	}
	goldenFile(t, "testdata/zpywwm/asked.txt", strings.Join(golden, "\n")+"\n")
}

// zpywwm check 3: waiting, review and depends show their line in the same
// place, under the title; the "└─" line above it is gone.
func TestPageHeaderShowsTheStageLineUnderTheTitle(t *testing.T) {
	m := statusBoard(t)
	var golden []string
	for _, c := range []struct{ id, head string }{{"cccccc", "└ waiting on"}, {"bbbbbb", "└ in review"}, {"dddddd", "└ depends on"}} {
		lines := openHeader(t, m, c.id, 100)
		if last := strings.TrimSpace(lines[len(lines)-1]); !strings.HasPrefix(last, c.head) {
			t.Fatalf("%s: last header line %q does not start with %q", c.id, last, c.head)
		}
		for _, l := range lines {
			if strings.Contains(l, "└─") {
				t.Fatalf("%s: the old └─ line is still in the header: %q", c.id, l)
			}
		}
		golden = append(golden, "== "+c.id+" at 100")
		golden = append(golden, lines...)
	}
	goldenFile(t, "testdata/zpywwm/stages.txt", strings.Join(golden, "\n")+"\n")
}

// zpywwm check 4: the board row's second line and the page's say the same
// words for the same task; an active task has none.
func TestPageHeaderLineIsTheBoardLine(t *testing.T) {
	m := statusBoard(t)
	m.width, m.height = 100, 30
	m.resize()
	for _, id := range []string{"aaaaaa", "bbbbbb", "cccccc", "dddddd", "eeeeee"} {
		tk, ok := m.taskByID(id)
		if !ok {
			t.Fatalf("no %s", id)
		}
		words := func(s string) string { return strings.Join(strings.Fields(ansi.Strip(s)), " ") }
		board := words(m.noteRow(tk, 100, m.rowLayout(100, false, 0, 0), false))
		lines := openHeader(t, m, id, 100)
		if board == "" {
			t.Fatalf("%s has no board line", id)
		}
		if page := words(lines[len(lines)-1]); page != board {
			t.Fatalf("%s: page line %q, board line %q", id, page, board)
		}
	}
	// An active task: no line, the title is the last row.
	calm := stageBoard(t)
	lines := openHeader(t, calm, "aaaaaa", 100)
	if last := lines[len(lines)-1]; !strings.HasPrefix(last, "aaaaaa") {
		t.Fatalf("an active task has a line under its title: %q", last)
	}
}
