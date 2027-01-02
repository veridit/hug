package piginbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// j32bq9: badger worked on jfhtt5 (active) and the row showed 2vjb3c, which
// waits for the release. The three lines are the board's real shapes.
func TestTaskInHandBeatsOneThatWaits(t *testing.T) {
	board := `{"id":"2vjb3c","stage":"waiting","assignee":["badger"],"waiting":{"on":"the next release","since":"2027-01-02T11:26Z"},"fields":{"doing_since":"2027-01-02T02:18"},"acceptance":[{"state":"open","text":"a"}]}
{"id":"ayvw9p","stage":"asked","assignee":["badger"],"asked":{"for":"jhf","what":"q","since":"2027-01-01T22:58"},"fields":{"doing_since":"2027-01-01T20:11"},"acceptance":[{"state":"open","text":"a"}]}
{"id":"jfhtt5","stage":"active","assignee":["badger"],"fields":{"doing_since":"2027-01-02T12:51Z"},"acceptance":[{"state":"open","text":"a"}]}
`
	got := BoardRows([]byte(board), time.UTC)["badger"]
	if got.Task != "jfhtt5" || got.Wait != "" {
		t.Fatalf("row = %s wait %q, want jfhtt5 in hand", got.Task, got.Wait)
	}
}

// Jørgen's wanted panel (j32bq9, 100 wide): this window's row first, with the
// bar; a role on every row; the columns of every row line up.
func wantedRows() []Row {
	return []Row{
		{Name: "badger", Role: "engineer", Task: "jfhtt5", Total: 6, Slug: "compaction-piece-work", Tags: []string{"team", "cost"}, Check: "c"},
		{Name: "heron", Role: "architect", Task: "2rdpgx", Total: 5, Slug: "survey-ways-compact-long", Tags: []string{"team"}, Check: "c"},
		{Name: "sheep", Role: "engineer", Task: "evkbvm", Done: 5, Total: 6, Slug: "hug-tui-team-view", Tags: []string{"tui", "team"}, Wait: "in review by crab", Check: "c"},
	}
}

// check 1 and 2: the picture of the task's Details, the rows at 100 wide.
func TestPanelRowsAreJorgensPictureAt100(t *testing.T) {
	got := PanelRows(wantedRows(), "crab", "foreman", 100)
	want := []string{
		"▌🦀 crab    foreman    runs the board",
		" 🐑 sheep   engineer   evkbvm 5/6  hug-tui-team-view         #tui #team   waits on crab",
		" 🦡 badger  engineer   jfhtt5 0/6  compaction-piece-work     #team #cost",
		" 🪿 heron   architect  2rdpgx 0/5  survey-ways-compact-long  #team",
		rule(100),
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// check 1: the bar stands on this session's row and on no other, so it shows
// without colour.
func TestOnlyThisWindowsRowHasTheBar(t *testing.T) {
	for _, w := range []int{100, 70, 45} {
		n := 0
		for i, l := range PanelRows(wantedRows(), "crab", "foreman", w) {
			if strings.Contains(l, "▌") {
				n++
				if i != 0 || !strings.HasPrefix(l, "▌") {
					t.Errorf("at %d the bar is on row %d: %q", w, i, l)
				}
			}
		}
		if n != 1 {
			t.Errorf("at %d %d rows have the bar", w, n)
		}
	}
}

// check 1: bold and the accent colour go on the row with the bar and no other.
func TestMarkSelfStylesOnlyTheBarRow(t *testing.T) {
	lines := PanelRows(wantedRows(), "crab", "foreman", 100)
	got := MarkSelf(lines, func(s string) string { return "<b>" + s + "</b>" })
	for i, l := range got {
		if styled := strings.HasPrefix(l, "<b>"); styled != (i == 0) {
			t.Errorf("row %d styled=%v: %q", i, styled, l)
		}
		if i > 0 && l != lines[i] {
			t.Errorf("row %d changed: %q", i, l)
		}
	}
	if lines[0] != strings.TrimSuffix(strings.TrimPrefix(got[0], "<b>"), "</b>") {
		t.Errorf("the text of the row changed: %q", got[0])
	}
}

// check 2: a role on every row at 100 and 70; narrow, the tags go and then the
// title; name, role and id stay; the roles start in one column.
func TestEveryRowHasItsRoleAt100And70(t *testing.T) {
	for _, w := range []int{100, 70, 50} {
		got := PanelRows(wantedRows(), "crab", "foreman", w)
		col := -1
		for i, want := range []string{"foreman", "engineer", "engineer", "architect"} {
			l := got[i]
			at := strings.Index(l, want)
			if at < 0 {
				t.Fatalf("at %d row %d has no role %q: %q", w, i, want, l)
			}
			if col >= 0 && Cells(l[:at]) != col {
				t.Errorf("at %d the roles start in different columns:\n%s", w, strings.Join(got, "\n"))
			}
			col = Cells(l[:at])
			if Cells(l) > w {
				t.Errorf("at %d a line is %d cells: %q", w, Cells(l), l)
			}
		}
		for _, id := range []string{"evkbvm 5/6", "jfhtt5 0/6", "2rdpgx 0/5"} {
			if !strings.Contains(strings.Join(got, "\n"), id) {
				t.Errorf("at %d %q is gone:\n%s", w, id, strings.Join(got, "\n"))
			}
		}
	}
	if all := strings.Join(PanelRows(wantedRows(), "crab", "foreman", 70), "\n"); strings.Contains(all, "#team") {
		t.Errorf("at 70 the tags go first:\n%s", all)
	}
}

// check 2: the roles come from `hug team ls`.
func TestLiveRolesReadsHugTeamLs(t *testing.T) {
	out := "foreman   1 live: crab\nengineer  2 live: badger, sheep\narchitect  0 live\n"
	got := LiveRoles([]byte(out))
	if got["crab"] != "foreman" || got["badger"] != "engineer" || got["sheep"] != "engineer" || len(got) != 3 {
		t.Errorf("LiveRoles = %v", got)
	}
}

// check 5: what the person typed, not what hug delivered or a command.
func TestTypedInputIsWhatThePersonTyped(t *testing.T) {
	cases := []struct{ source, text, want string }{
		{"interactive", "fix the panel", "fix the panel"},
		{"interactive", "  two\n lines \n here ", "two lines here"},
		{"extension", "hug msg from crab: go on", ""},
		{"interactive", "/team-panel", ""},
		{"interactive", "/model opus", ""},
		{"interactive", "", ""},
		{"interactive", "/var/folders/x/T/pi-clipboard-ab12.png what is this", "[picture] what is this"},
		{"interactive", "/var/folders/x/T/pi-clipboard-ab12.png", "[picture]"},
		{"interactive", "look at /tmp/a/shot.png and /tmp/b/c.jpeg now", "look at [picture] and [picture] now"},
		{"interactive", "/src/main.go is wrong", "/src/main.go is wrong"},
	}
	for _, c := range cases {
		if got := TypedInput(c.source, c.text); got != c.want {
			t.Errorf("TypedInput(%q, %q) = %q, want %q", c.source, c.text, got, c.want)
		}
	}
}

// check 5: one line below 40 rows of height, two from 40 when the text needs
// them; cut with an ellipsis; never wider than the width.
func TestLastInputRowsOneLineBelow40AndTwoFrom40(t *testing.T) {
	text := "please look at the panel again: when I scroll up I lose what I last told you, and then I do not know what this is about"
	if got := LastInputLines("fix it", 80, 50); len(got) != 1 || got[0] != "you: fix it" {
		t.Errorf("short text: %q", got)
	}
	one := LastInputLines(text, 60, 39)
	two := LastInputLines(text, 60, 40)
	if len(one) != 1 || len(two) != 2 {
		t.Fatalf("39 high: %q; 40 high: %q", one, two)
	}
	for _, l := range append(one, two...) {
		if Cells(l) > 60 {
			t.Errorf("a line is %d cells: %q", Cells(l), l)
		}
	}
	if !strings.HasPrefix(one[0], "you: please") || !strings.HasSuffix(one[0], "…") {
		t.Errorf("one line: %q", one)
	}
	if !strings.HasPrefix(two[0], "you: please") || !strings.HasSuffix(two[1], "…") || strings.HasSuffix(two[0], "…") {
		t.Errorf("two lines: %q", two)
	}
	if got := LastInputLines("", 60, 50); len(got) != 0 {
		t.Errorf("no input, no row: %q", got)
	}
}

// check 5: the row sits above the rule, after the members; folded, none.
func TestLastInputRowIsAboveTheRuleAndFoldedPanelHasNone(t *testing.T) {
	got := PanelRowsWithInput(wantedRows(), "crab", "foreman", 100, 30, "fix the panel")
	if n := len(got); n != 6 || got[n-2] != "you: fix the panel" || got[n-1] != rule(100) {
		t.Errorf("rows:\n%s", strings.Join(got, "\n"))
	}
	if got := PanelRowsWithInput(wantedRows(), "crab", "foreman", 100, 30, ""); len(got) != 5 {
		t.Errorf("no input: %d rows", len(got))
	}
	if f := PanelFolded(wantedRows(), "crab", "foreman", 100); strings.Contains(f, "you:") {
		t.Errorf("folded: %q", f)
	}
}

// check 5: the state keeps the newest typed text, and only that.
func TestPanelStateKeepsTheNewestTypedInput(t *testing.T) {
	var p PanelState
	p.Input("interactive", "first")
	p.Input("extension", "hug msg from crab: x")
	p.Input("interactive", "/team-panel")
	if got := p.LastInput(); got != "first" {
		t.Errorf("LastInput = %q, want first", got)
	}
	p.Input("interactive", "second")
	if got := p.LastInput(); got != "second" {
		t.Errorf("LastInput = %q, want second", got)
	}
	p.Reset()
	if got := p.LastInput(); got != "" {
		t.Errorf("a new session starts with none until its file is read: %q", got)
	}
}

// check 5: after a reload, a restart or a compaction the last typed entry of
// the session file is the row's text.
func TestLastInputReadFromTheSessionFile(t *testing.T) {
	dir := t.TempDir()
	long := strings.Repeat("x", 300000)
	body := `{"type":"session","id":"s"}` + "\n" +
		`{"type":"custom","customType":"hug.lastinput","data":{"text":"old one"}}` + "\n" +
		`{"type":"message","message":{"role":"user","content":"` + long + `"}}` + "\n" +
		`{"type":"custom","customType":"other","data":{"text":"not mine"}}` + "\n" +
		`{"type":"custom","customType":"hug.lastinput","data":{"text":"newest one"}}` + "\n" +
		`{"type":"compaction","summary":"` + long + `"}` + "\n"
	path := filepath.Join(dir, "s.jsonl")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := LastInputFromSession(path); got != "newest one" {
		t.Errorf("LastInputFromSession = %q", got)
	}
	if got := LastInputFromSession(filepath.Join(dir, "none.jsonl")); got != "" {
		t.Errorf("a missing file: %q", got)
	}
	os.WriteFile(path, []byte(`{"type":"session"}`+"\n"), 0o644)
	if got := LastInputFromSession(path); got != "" {
		t.Errorf("no entry: %q", got)
	}
}
