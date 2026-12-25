package tui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// headerBoard is stageBoard with an epic (ep7aaa) and a child of it
// (kd7bbb), both open and asked nothing.
func headerBoard(t *testing.T) model {
	t.Helper()
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	write := func(id, title, extra string) {
		body := "---\nid: \"" + id + "\"\ntitle: \"" + title + "\"\nstate: \"todo\"\nstage: \"ready\"\n" + extra + "type: \"feature\"\npriority: \"high\"\nlabels: []\nassignee: []\ncreated: \"2026-11-01\"\nupdated: \"2026-11-01\"\n---\n\n## Goal\ng\n\n## Purpose\np\n\n## Principle\nq\n\n## Acceptance\n- [ ] a\n"
		if e := os.WriteFile(filepath.Join(m.store.Root, "0"+id[:1]+"."+id+".t.md"), []byte(body), 0o644); e != nil {
			t.Fatal(e)
		}
	}
	write("ep7aaa", "Bug run: the open bugs", "")
	write("kd7bbb", "TUI: add and remove tags on the focused tasks", "parent: \"ep7aaa\"\n")
	m.refresh("")
	return m
}

func openHeader(t *testing.T, m model, id string, w int) []string {
	t.Helper()
	m.width, m.height = w, 30
	m.resize()
	m = openTask(t, m, id)
	tk, _ := m.selected()
	var out []string
	for _, l := range m.detailHeader(tk) {
		out = append(out, ansi.Strip(l))
	}
	return out
}

// 2ps3d8 check 2: the task page's title rows start in column 1: the id has
// no gutter before it, with and without an epic, at every width.
func TestPageHeaderIdStartsAtColumnOne(t *testing.T) {
	m := headerBoard(t)
	var golden []string
	for _, w := range []int{60, 100, 180} {
		for _, id := range []string{"kd7bbb", "ffffff"} {
			lines := openHeader(t, m, id, w)
			golden = append(golden, "== "+id+" at "+strconv.Itoa(w))
			golden = append(golden, lines...)
			title := lines[len(lines)-1]
			if !strings.HasPrefix(title, id) {
				t.Fatalf("%s at %d: the title row does not start with the id: %q", id, w, title)
			}
			if id == "kd7bbb" {
				epic := lines[len(lines)-2]
				if !strings.HasPrefix(epic, "ep7aaa") {
					t.Fatalf("%s at %d: the epic row does not start with its id: %q", id, w, epic)
				}
			}
		}
	}
	goldenFile(t, "testdata/2ps3d8/header-ids.txt", strings.Join(golden, "\n")+"\n")
}

// 2ps3d8 check 3: focus stays visible without a gutter: ▸ right after the
// id (page focus on the title, Tab to the epic's id on the epic row), also
// with NO_COLOR; the board's rows keep their gutter.
func TestPageHeaderFocusMarkAfterTheId(t *testing.T) {
	m := headerBoard(t)
	m.width, m.height = 100, 30
	m.resize()
	m = openTask(t, m, "kd7bbb")
	tk, _ := m.selected()
	lines := func() []string {
		var out []string
		for _, l := range m.detailHeader(tk) {
			out = append(out, ansi.Strip(l))
		}
		return out
	}
	m.detailPane = focusPage
	l := lines()
	if !strings.HasPrefix(l[len(l)-1], "kd7bbb▸") || strings.Contains(l[len(l)-2], "▸") {
		t.Fatalf("page focus: title row %q, epic row %q", l[len(l)-1], l[len(l)-2])
	}
	m = press(m, "shift+tab") // the epic's id is the next stop (4bwcgp)
	l = lines()
	if !strings.HasPrefix(l[len(l)-2], "ep7aaa▸") || strings.Contains(l[len(l)-1], "▸") {
		t.Fatalf("epic stop: epic row %q, title row %q (pane %d)", l[len(l)-2], l[len(l)-1], m.detailPane)
	}
	// The board keeps its gutter: its rows start with the three cells.
	m.setView("overview")
	for _, line := range strings.Split(ansi.Strip(m.overviewText()), "\n") {
		if strings.Contains(line, " kd7bbb ") && !strings.HasPrefix(line, "   kd7bbb") && !strings.HasPrefix(line, ">  kd7bbb") {
			t.Fatalf("the board row lost its gutter: %q", line)
		}
	}
}

// 2ps3d8 check 4: an answer is in the header only for the viewer it is
// for; History keeps both.
func TestPageHeaderShowsOnlyAnswersForTheViewer(t *testing.T) {
	m := stageBoard(t)
	m.opts.User = "jhf"
	oldNow := task.Now
	task.Now = func() time.Time { return time.Date(2026, 11, 17, 9, 45, 0, 0, time.Local) }
	t.Cleanup(func() { task.Now = oldNow })
	if _, e := m.store.Design("eeeeee", "drop type from the rows?", "crab", "jhf"); e != nil {
		t.Fatal(e)
	}
	m.refresh("")
	m.width, m.height = 100, 30
	m.resize()
	m = openTask(t, m, "eeeeee")
	m = press(m, "a", "n", "o", "enter") // jhf answers; the answer is for crab
	m.store.Actor = m.me()
	header := func(user string) (string, string) {
		m := m
		m.opts.User = user
		tk, _ := m.selected()
		return ansi.Strip(strings.Join(m.detailHeader(tk), "\n")), ansi.Strip(m.detailText(tk))
	}
	asker, hist := header("crab")
	if !strings.Contains(asker, "✓ jhf answered design: no") || !strings.Contains(asker, "unread by crab") {
		t.Fatalf("the asker's header lacks the answer:\n%s", asker)
	}
	if !strings.Contains(hist, "answered design") {
		t.Fatalf("History lacks the answer for the asker:\n%s", hist)
	}
	other, hist := header("raven")
	if strings.Contains(other, "answered") || strings.Contains(other, "unread by") {
		t.Fatalf("an answer for crab is in raven's header:\n%s", other)
	}
	if !strings.Contains(hist, "answered design") {
		t.Fatalf("History lacks the answer for raven:\n%s", hist)
	}
}
