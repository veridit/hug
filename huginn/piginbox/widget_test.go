package piginbox

import (
	"strings"
	"testing"
	"time"
)

var fixtureNow = time.Date(2026, 12, 23, 18, 30, 0, 0, time.Local)

const doingFixture = `{"id":"r7pveh","title":"widget","stage":"active","assignee":["shark"],"acceptance":[{"state":"ticked","text":"one"},{"state":"open","text":"A PiG session shows the widget with name, role, model and current task"},{"state":"open","text":"three"},{"state":"struck","text":"old"}]}
{"id":"2qbtmw","title":"marks","stage":"asked","assignee":["crab"],"acceptance":[{"state":"ticked","text":"a"},{"state":"ticked","text":"b"},{"state":"open","text":"Jørgen sees every tree mark hang from an epic line"}],"asked":{"by":"crab","for":"jhf","since":"2026-12-23T18:17","what":"which frame"}}
{"id":"5479y5","title":"cost","stage":"waiting","assignee":["phoenix"],"acceptance":[{"state":"open","text":"The note lists the costliest projects"}],"waiting":{"on":"a CI run","since":"2026-12-23T18:02"}}
{"id":"zz91kq","title":"long","stage":"active","assignee":["butterfly"],"acceptance":[{"state":"ticked","text":"x"},{"state":"ticked","text":"x"},{"state":"ticked","text":"x"},{"state":"ticked","text":"x"},{"state":"ticked","text":"x"},{"state":"open","text":"Every creature name in hug's name list has one Unicode icon shown wherever the name is, tested for uniqueness"},{"state":"open","text":"y"},{"state":"open","text":"z"}]}
{"id":"hnax43","title":"done","stage":"active","assignee":["griffin"],"acceptance":[{"state":"ticked","text":"x"}]}
`

func TestBoardRows(t *testing.T) {
	rows := BoardRows([]byte(doingFixture), time.Local)
	got := rows["shark"]
	if got.Task != "r7pveh" || got.Done != 1 || got.Total != 3 || !strings.HasPrefix(got.Check, "A PiG session") || got.Wait != "" {
		t.Errorf("shark: %+v (struck checks do not count, the check is the first open one)", got)
	}
	if c := rows["crab"]; c.Wait != "asked jhf: which frame" || !c.Since.Equal(time.Date(2026, 12, 23, 18, 17, 0, 0, time.Local)) {
		t.Errorf("crab: %+v (asked.since, to the minute, not wait_since)", c)
	}
	if p := rows["phoenix"]; p.Wait != "waiting on a CI run" || p.Since.IsZero() {
		t.Errorf("phoenix: %+v", p)
	}
	if g := rows["griffin"]; g.Check != "" || g.Done != 1 || g.Total != 1 {
		t.Errorf("griffin: %+v (all checks ticked: no current check)", g)
	}
	if len(BoardRows([]byte("not json\n"), time.Local)) != 0 {
		t.Errorf("a line that is not json makes a row")
	}
}

func TestElapsed(t *testing.T) {
	for _, c := range []struct {
		d    time.Duration
		want string
	}{{0, "0m"}, {59 * time.Second, "0m"}, {13*time.Minute + 27*time.Second, "13m"}, {2*time.Hour + 5*time.Minute, "2h 5m"}, {26 * time.Hour, "1d 2h"}} {
		if got := Elapsed(c.d); got != c.want {
			t.Errorf("Elapsed(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestCellsAndTruncate(t *testing.T) {
	if Cells("ab") != 2 || Cells("🦈") != 2 || Cells("·") != 1 || Cells("Jørgen") != 6 || Cells("●○") != 2 {
		t.Errorf("cells: ab=%d shark=%d dot=%d Jørgen=%d dots=%d", Cells("ab"), Cells("🦈"), Cells("·"), Cells("Jørgen"), Cells("●○"))
	}
	for _, c := range []struct {
		s    string
		w    int
		want string
	}{{"hello", 5, "hello"}, {"hello world", 8, "hello w…"}, {"🦈🦈🦈", 5, "🦈🦈…"}, {"abc", 0, ""}, {"abc", 1, "…"}} {
		got := Truncate(c.s, c.w)
		if got != c.want || Cells(got) > c.w {
			t.Errorf("Truncate(%q, %d) = %q (%d cells), want %q", c.s, c.w, got, Cells(got), c.want)
		}
	}
}

func fixtureRows() []Row {
	b := BoardRows([]byte(doingFixture), time.Local)
	var rows []Row
	for _, n := range []string{"shark", "crab", "phoenix", "butterfly"} {
		r := b[n]
		r.Name = n
		rows = append(rows, r)
	}
	return rows
}

// The wide frame jhf judges: fixed columns icon, name, task id, dots, then the
// check text; the wait reason and its elapsed time on an indented line.
func TestTeamLinesWide(t *testing.T) {
	got := strings.Join(TeamLines(fixtureRows(), 80, fixtureNow), "\n")
	want := `team · 4 live
🦈 shark      r7pveh ●○○      A PiG session shows the widget with name, role, m…
🦀 crab       2qbtmw ●●○      Jørgen sees every tree mark hang from an epic line
   ◷ asked jhf: which frame · 13m
🔥 phoenix    5479y5 ○        The note lists the costliest projects
   ◷ waiting on a CI run · 28m
🦋 butterfly  zz91kq ●●●●●○○○ Every creature name in hug's name list has one Un…`
	if got != want {
		t.Errorf("wide frame\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// The same rows at every width: no line is wider than the width, the columns
// before the check text are the same at each width (only the text and the
// wait's reason are cut), from 32 cells up (the columns are 30), and the long name never pushes the id out.
func TestTeamLinesAtEveryWidth(t *testing.T) {
	rows := fixtureRows()
	wideLines := TeamLines(rows, 120, fixtureNow)
	for w := 24; w <= 120; w++ {
		lines := TeamLines(rows, w, fixtureNow)
		if len(lines) != len(wideLines) {
			t.Fatalf("width %d: %d lines, at 120 there are %d", w, len(lines), len(wideLines))
		}
		for i, l := range lines {
			if Cells(l) > w {
				t.Errorf("width %d: %q is %d cells", w, l, Cells(l))
			}
			if w >= 32 && i > 0 && !strings.HasPrefix(l, "   ◷") {
				col := "🦈 shark      r7pveh ●○○ "
				if strings.HasPrefix(l, "🦋") {
					col = "🦋 butterfly  zz91kq ●●●●●○○○ "
				}
				if strings.HasPrefix(l, "🦈") || strings.HasPrefix(l, "🦋") {
					if !strings.HasPrefix(l, col) {
						t.Errorf("width %d: columns moved: %q", w, l)
					}
				}
			}
		}
	}
}

func TestTeamLinesNarrowTruncatesTextFirst(t *testing.T) {
	lines := TeamLines(fixtureRows(), 40, fixtureNow)
	if !strings.HasPrefix(lines[1], "🦈 shark      r7pveh ●○○      ") || !strings.HasSuffix(lines[1], "…") {
		t.Errorf("narrow: the check text is cut first, the columns stay: %q", lines[1])
	}
}

func TestTeamLinesOmitsUnknownElapsedAndEmpty(t *testing.T) {
	r := Row{Name: "crab", Task: "2qbtmw", Done: 1, Total: 2, Check: "c", Wait: "asked jhf: q"}
	if l := TeamLines([]Row{r}, 60, fixtureNow); !strings.HasSuffix(l[2], "asked jhf: q") {
		t.Errorf("no since: elapsed is omitted, never guessed: %q", l[2])
	}
	if TeamLines(nil, 60, fixtureNow) != nil {
		t.Errorf("no live member: no heading")
	}
	idle := Row{Name: "fox"}
	if l := TeamLines([]Row{idle}, 60, fixtureNow); !strings.Contains(l[1], "no task") {
		t.Errorf("member with no doing task: %q", l[1])
	}
}

func TestSelfLines(t *testing.T) {
	tok := 41000
	got := strings.Join(SelfLines(SelfInfo{Name: "shark", Role: "engineer", Model: "anthropic/claude-sonnet-5-5", Row: fixtureRows()[0], Tokens: &tok, Window: 200000}, 100), "\n")
	want := "🦈 shark · engineer · claude-sonnet-5-5\n" +
		"r7pveh ●○○ A PiG session shows the widget with name, role, model and current task · ctx 41k/200k"
	if got != want {
		t.Errorf("self frame\ngot:\n%s\nwant:\n%s", got, want)
	}
	if SelfLines(SelfInfo{}, 80) != nil {
		t.Errorf("a session that is not a team member shows nothing")
	}
	narrow := SelfLines(SelfInfo{Name: "shark", Row: fixtureRows()[0], Tokens: &tok, Window: 200000}, 40)
	if Cells(narrow[1]) > 40 || !strings.HasSuffix(narrow[1], "ctx 41k/200k") {
		t.Errorf("narrow: the context stays, the check text is cut: %q", narrow[1])
	}
}

func TestLiveNames(t *testing.T) {
	out := "architect  0 live\nengineer  2 live: phoenix, shark\nmechanic  1 live: fox\n"
	got := strings.Join(LiveNames([]byte(out)), ",")
	if got != "phoenix,shark,fox" {
		t.Errorf("LiveNames = %q, want phoenix,shark,fox (hug team ls, in the order it prints)", got)
	}
	if LiveNames([]byte("not hug output")) != nil {
		t.Errorf("a line without 'live:' names a member")
	}
}

func TestCoordinatorName(t *testing.T) {
	if got := CoordinatorName([]byte(`{"coordinator":"crab","next":"hug task requests"}`)); got != "crab" {
		t.Errorf("CoordinatorName = %q, want crab", got)
	}
	if CoordinatorName([]byte("garbage")) != "" || CoordinatorName([]byte(`{"next":"x"}`)) != "" {
		t.Errorf("no coordinator must give \"\" so that no session is taken for it")
	}
}

func TestSelfLinesWithoutTask(t *testing.T) {
	tok := 5000
	got := SelfLines(SelfInfo{Name: "fox", Role: "mechanic", Tokens: &tok, Window: 200000}, 80)
	if len(got) != 2 || got[0] != "🦊 fox · mechanic" || got[1] != "no task taken · ctx 5k/200k" {
		t.Errorf("no task: %q", got)
	}
}
