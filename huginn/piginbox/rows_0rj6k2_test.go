package piginbox

import (
	"os"
	"strings"
	"testing"
	"time"
)

func frameRows() []Row {
	return []Row{
		{Name: "sheep", Task: "r6ksdf", Done: 0, Total: 5, Slug: "enter-palette-runs-marked", Tags: []string{"tui"}, Wait: "waiting on a CI run", Check: "c"},
		{Name: "panda", Task: "m31gkd", Done: 1, Total: 4, Slug: "open-editor-does-not", Check: "c"},
	}
}

func rule(w int) string { return strings.Repeat("─", w) }

// 0rj6k2 check 6: the frame of the task's Details at 87 columns, with one
// and with two members: this session, a row per member in columns, a rule.
func TestPanelRowsFrameAt87WithOneAndTwoMembers(t *testing.T) {
	sheep := " " + Icon("sheep") + " sheep  r6ksdf 0/5  enter-palette-runs-marked  #tui  waits on a CI run"
	panda := " " + Icon("panda") + " panda  m31gkd 1/4  open-editor-does-not"
	crab := "▌" + Icon("crab") + " crab   foreman  runs the board" // j32bq9: the bar, the role, in the members' columns
	got := PanelRows(frameRows()[:1], "crab", "foreman", 87)
	if want := []string{crab, sheep, rule(87)}; strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("one member:\ngot  %q\nwant %q", got, want)
	}
	got = PanelRows(frameRows(), "crab", "foreman", 87)
	if want := []string{crab, sheep, panda, rule(87)}; strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("two members:\ngot  %q\nwant %q", got, want)
	}
}

// 0rj6k2 check 6: narrow, the tags go first, then the slug; a name, an id and
// a count never; no line is wider than the width, and a part is whole or gone.
func TestPanelRowsTagsThenSlugGiveWayNamesIdsCountsNever(t *testing.T) {
	got := PanelRows(frameRows(), "crab", "foreman", 64)
	all := strings.Join(got, "\n")
	if !strings.Contains(all, "enter-palette-runs-marked") || strings.Contains(all, "#tui") {
		t.Errorf("at 64 the tags go and the slug stays:\n%s", all)
	}
	for _, w := range []int{60, 45, 30, 20} {
		got := PanelRows(frameRows(), "crab", "foreman", w)
		all := strings.Join(got, "\n")
		if w == 60 && (strings.Contains(all, "#tui") || strings.Contains(all, "enter-palette")) {
			t.Errorf("at 60 the tags and the slug give way:\n%s", all)
		}
		for _, l := range got {
			if Cells(l) > w {
				t.Errorf("at %d a line is %d cells: %q", w, Cells(l), l)
			}
		}
		for _, must := range []string{"sheep", "r6ksdf 0/5", "panda", "m31gkd 1/4"} {
			if w >= 45 && !strings.Contains(all, must) {
				t.Errorf("at %d %q is gone:\n%s", w, must, all)
			}
		}
	}
}

// 0rj6k2 check 7: five members give three rows, "+2 more", then the rule;
// alone: the session's own row and the rule.
func TestPanelRowsFiveMembersThreeRowsAndMoreAloneOneRow(t *testing.T) {
	var rows []Row
	for _, n := range []string{"a1", "b2", "c3", "d4", "e5"} {
		rows = append(rows, Row{Name: n, Task: "t" + n, Total: 2, Slug: "slug-" + n})
	}
	got := PanelRows(rows, "crab", "foreman", 87)
	if len(got) != 6 || got[4] != "+2 more" || got[5] != rule(87) || !strings.Contains(got[3], "c3") {
		t.Errorf("five members:\n%q", got)
	}
	got = PanelRows(nil, "crab", "foreman", 87)
	if want := []string{"▌" + Icon("crab") + " crab  foreman  runs the board", rule(87)}; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("alone: got %q want %q", got, want)
	}
}

// More than two tags: the first two.
func TestPanelRowsShowTheFirstTwoTags(t *testing.T) {
	rows := []Row{{Name: "sheep", Task: "r6ksdf", Total: 1, Slug: "s", Tags: []string{"tui", "plan", "bug"}}}
	all := strings.Join(PanelRows(rows, "crab", "foreman", 87), "\n")
	if !strings.Contains(all, "#tui #plan") || strings.Contains(all, "#bug") {
		t.Errorf("tags:\n%s", all)
	}
}

// 0rj6k2 check 3: the member's own line and the open list show slug and
// tags and are never wider than the screen.
func TestOwnLineAndOpenListShowSlugAndTags(t *testing.T) {
	r := Row{Name: "sheep", Task: "r6ksdf", Done: 1, Total: 5, Slug: "enter-palette-runs-marked", Tags: []string{"tui", "plan"}, Check: "Test: the first open check of the task"}
	own := SelfLines(SelfInfo{Name: "sheep", Row: r, Now: time.Now()}, 100)
	if len(own) != 1 || !strings.Contains(own[0], "enter-palette-runs-marked") || !strings.Contains(own[0], "#tui #plan") {
		t.Errorf("own line at 100: %q", own)
	}
	list := PanelOpen([]Row{r}, "crab", "foreman", 100, 30, time.Now())
	if len(list) < 2 || !strings.Contains(list[1], "enter-palette-runs-marked") || !strings.Contains(list[1], "#tui #plan") {
		t.Errorf("open list at 100: %q", list)
	}
	for _, w := range []int{100, 80, 60, 40, 25} {
		for _, l := range append(SelfLines(SelfInfo{Name: "sheep", Row: r, Now: time.Now()}, w), PanelOpen([]Row{r}, "crab", "foreman", w, 30, time.Now())...) {
			if Cells(l) > w {
				t.Errorf("at %d a line is %d cells: %q", w, Cells(l), l)
			}
		}
	}
}

func TestBoardRowsReadSlugAndLabels(t *testing.T) {
	line := `{"id":"r6ksdf","slug":"enter-palette","labels":["tui","plan"],"title":"T","assignee":["sheep"],"stage":"active","acceptance":[{"state":"open","text":"c"}]}`
	row := BoardRows([]byte(line), time.Local)["sheep"]
	if row.Slug != "enter-palette" || len(row.Tags) != 2 || row.Tags[0] != "tui" {
		t.Errorf("row %+v", row)
	}
}

// F2 folds the rows to the one line and opens them again; a new state is at
// rest; the list (/team-panel) is separate.
func TestPanelStateF2FoldsTheRows(t *testing.T) {
	var p PanelState
	if p.Folded() {
		t.Fatal("a new panel shows its rows")
	}
	if !p.ToggleFold() || !p.Folded() {
		t.Fatal("F2 folds")
	}
	if p.ToggleFold() || p.Folded() {
		t.Fatal("F2 again opens the rows")
	}
}

// A member named twice (hug team ls showed "badger, badger" in a live run)
// is one row, in the rows and in the list.
func TestAMemberNamedTwiceIsOneRow(t *testing.T) {
	r := Row{Name: "badger", Task: "ayvw9p", Total: 2, Slug: "x"}
	got := PanelRows([]Row{r, r}, "crab", "foreman", 87)
	if len(got) != 3 {
		t.Errorf("rows: %q", got)
	}
	if got := PanelOpen([]Row{r, r}, "crab", "foreman", 87, 30, time.Now()); len(got) != 2 {
		t.Errorf("list: %q", got)
	}
}

// A new session shows the rows: Reset closes the list and unfolds F2's one
// row (crab's point 1 on 0rj6k2: session_start called Fold, which closes only
// the list, so rows folded with F2 stayed folded).
func TestResetShowsTheRowsAgain(t *testing.T) {
	var p PanelState
	p.ToggleFold()
	p.Reset()
	if p.Folded() || p.Open() {
		t.Fatalf("after Reset folded=%v open=%v", p.Folded(), p.Open())
	}
	p.Toggle()
	p.Reset()
	if p.Folded() || p.Open() {
		t.Fatalf("after Reset with the list open: folded=%v open=%v", p.Folded(), p.Open())
	}
}

// pig/hug cannot be built without pig's SDK, so what session_start calls is
// read from its source: Reset, not Fold.
func TestSessionStartResetsThePanelState(t *testing.T) {
	b, err := os.ReadFile("../../pig/hug/panel.go")
	if err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(string(b), `OnEvent("session_start"`)
	if !ok {
		t.Fatal("pig/hug/panel.go has no session_start handler")
	}
	handler, _, _ := strings.Cut(after, "\n\t})")
	if !strings.Contains(handler, "p.state.Reset()") || strings.Contains(handler, "p.state.Fold()") {
		t.Fatalf("session_start must call p.state.Reset() and not Fold():\n%s", handler)
	}
}

func longWaitRows() []Row {
	const wait = "waiting on two Antigravity conversations open in seid-lang at once, check 4"
	return []Row{
		{Name: "sheep", Task: "0rj6k2", Done: 6, Total: 7, Slug: "team-pig-one-line", Tags: []string{"team"}, Wait: wait},
		{Name: "badger", Task: "ayvw9p", Done: 0, Total: 9, Slug: "edit-task-draft-your", Tags: []string{"board"}},
	}
}

// crab's fault on 0rj6k2: one long wait took the slug, tags and wait from
// every row. The wait gets the room left on its own row, cut with "…"; the
// order of giving way is the wait, then the tags, then the slug, then the
// word "waits".
func TestALongWaitNeverPushesOutTheSlugOrTheTags(t *testing.T) {
	got := PanelRows(longWaitRows(), "crab", "foreman", 87)
	all := strings.Join(got, "\n")
	for _, must := range []string{"team-pig-one-line", "#team", "edit-task-draft-your", "#board", "waits on two Antigravity", "…"} {
		if !strings.Contains(all, must) {
			t.Errorf("at 87 %q is gone:\n%s", must, all)
		}
	}
	for _, l := range got {
		if Cells(l) > 87 {
			t.Errorf("a line is %d cells: %q", Cells(l), l)
		}
	}
	// at 60 the wait has under 12 cells beside the tags: they go first; both slugs stay
	got = PanelRows(longWaitRows(), "crab", "foreman", 60)
	all = strings.Join(got, "\n")
	for _, must := range []string{"team-pig-one-line", "edit-task-draft-your", "waits on", "…"} {
		if !strings.Contains(all, must) {
			t.Errorf("at 60 %q is gone:\n%s", must, all)
		}
	}
	if strings.Contains(all, "#team") || strings.Contains(all, "#board") {
		t.Errorf("at 60 the tags should have gone:\n%s", all)
	}
	for _, l := range got {
		if Cells(l) > 60 {
			t.Errorf("at 60 a line is %d cells: %q", Cells(l), l)
		}
	}
	// at 40 the slugs go, and the wait is the word when under 12 cells are left
	got = PanelRows(longWaitRows(), "crab", "foreman", 40)
	all = strings.Join(got, "\n")
	if strings.Contains(all, "team-pig") || !strings.Contains(all, "0rj6k2 6/7") || !strings.Contains(all, "ayvw9p 0/9") {
		t.Errorf("at 40:\n%s", all)
	}
	for _, l := range got {
		if Cells(l) > 40 {
			t.Errorf("at 40 a line is %d cells: %q", Cells(l), l)
		}
	}
}

// crab's line on 0rj6k2: the waits of two rows start in one column, also
// when one row has fewer tags or none.
func TestWaitsStartInOneColumn(t *testing.T) {
	rows := []Row{
		{Name: "badger", Task: "ayvw9p", Done: 0, Total: 9, Slug: "edit-task-draft-your", Tags: []string{"board"}, Wait: "waiting on crab"},
		{Name: "sheep", Task: "0rj6k2", Done: 6, Total: 7, Slug: "team-pig-one-line", Tags: []string{"team"}, Wait: "waiting on CI run 53189342299"},
		{Name: "wren", Task: "k1k1k1", Done: 1, Total: 2, Slug: "no-tags-here", Wait: "waiting on crab"},
	}
	for _, w := range []int{110, 87, 72} {
		var cols []int
		for _, l := range PanelRows(rows, "crab", "foreman", w)[1:4] {
			i := strings.Index(l, "waits")
			if i < 0 {
				t.Fatalf("at %d no wait in %q", w, l)
			}
			cols = append(cols, Cells(l[:i]))
		}
		if cols[0] != cols[1] || cols[1] != cols[2] {
			t.Errorf("at %d the waits start in columns %v:\n%s", w, cols, strings.Join(PanelRows(rows, "crab", "foreman", w), "\n"))
		}
	}
}
