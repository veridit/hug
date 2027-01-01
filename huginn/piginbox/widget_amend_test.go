package piginbox

import (
	"strings"
	"testing"
	"time"

	"github.com/mattn/go-runewidth"
)

func TestCleanMakesOneLineOfPrintableText(t *testing.T) {
	for in, want := range map[string]string{
		"a\nb\tc\x1b[31md\u202ee": "a b c [31md e",
		"  two   spaces ":         "two spaces",
		"\x00\x07\x7f\u0085":      "",
		"Jørgen 🦈":                "Jørgen 🦈",
	} {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWhoLine(t *testing.T) {
	if got := WhoLine("shark", "engineer"); got != "🦈 shark · engineer" {
		t.Errorf("WhoLine = %q", got)
	}
	if got := WhoLine("fo\nx", "me\x1b[0mchanic"); strings.ContainsAny(got, "\n\x1b") {
		t.Errorf("title/status carries a control character: %q", got)
	}
}

// hostile rows: control characters in every text field, wide and long text.
func hostileRows() []Row {
	return []Row{
		{Name: "shark", Task: "r7\npveh", Done: 1, Total: 3, Check: "line one\nline two\ttab\x1b[31mred", Wait: "asked jhf: why\nnot", Since: fixtureNow.Add(-13 * time.Minute)},
		{Name: "butterfly", Task: "zz91kq", Done: 5, Total: 12, Check: strings.Repeat("日本語🦈", 30), Wait: "waiting on " + strings.Repeat("CI ", 40), Since: fixtureNow.Add(-26 * time.Hour)},
		{Name: "x\ty", Task: "", Wait: "waiting"},
	}
}

// The oracle is go-runewidth, not piginbox's own Cells: a line is never wider
// than the width, whatever the text holds, from width 0 up.
func TestNoLineOverflowsAtAnyWidth(t *testing.T) {
	check := func(w int, what, l string) {
		t.Helper()
		if got := runewidth.StringWidth(l); got > w {
			t.Errorf("%s at width %d: %q is %d cells", what, w, l, got)
		}
		if strings.ContainsAny(l, "\n\r\t\x1b\x00\x07") {
			t.Errorf("%s at width %d: control character in %q", what, w, l)
		}
	}
	for w := 0; w <= 120; w++ {
		for _, l := range TeamLines(hostileRows(), w, fixtureNow) {
			check(w, "team", l)
		}
		for _, r := range hostileRows() {
			in := SelfInfo{Name: r.Name, Row: r, Now: fixtureNow}
			for _, l := range SelfLines(in, w) {
				check(w, "self", l)
			}
		}
	}
}

// A long wait keeps its elapsed time: the reason is cut to what is left
// after the name, the task and the dots.
func TestSelfLinesLongWaitKeepsElapsed(t *testing.T) {
	r := Row{Name: "crab", Task: "2qbtmw", Done: 2, Total: 3, Wait: "waiting on " + strings.Repeat("a long reason ", 10), Since: fixtureNow.Add(-13 * time.Minute)}
	l := SelfLines(SelfInfo{Name: "crab", Row: r, Now: fixtureNow}, 70)[0]
	if !strings.HasSuffix(l, "· 13m") || runewidth.StringWidth(l) > 70 {
		t.Errorf("long wait: %q (%d cells)", l, runewidth.StringWidth(l))
	}
}

const stagesFixture = `{"id":"old111","stage":"asked","assignee":["shark"],"fields":{"doing_since":"2026-12-20T10:00"},"acceptance":[{"state":"open","text":"old"}],"asked":{"for":"jhf","what":"q","since":"2026-12-20T11:00"}}
{"id":"new222","stage":"active","assignee":["shark"],"fields":{"doing_since":"2026-12-23T10:00"},"acceptance":[{"state":"open","text":"now"}]}
{"id":"rev333","stage":"review","assignee":["fox"],"acceptance":[{"state":"ticked","text":"a"}],"review":{"by":"crab","since":"2026-12-23T18:02"}}
{"id":"emp444","stage":"active","assignee":["owl"],"acceptance":[]}
`

func TestBoardRowsPicksActiveAndReadsReview(t *testing.T) {
	rows := BoardRows([]byte(stagesFixture), time.Local)
	if rows["shark"].Task != "new222" {
		t.Errorf("shark holds an old ask and an active task: got %q, want the active one", rows["shark"].Task)
	}
	f := rows["fox"]
	if f.Wait != "in review by crab" || f.Since.IsZero() {
		t.Errorf("review: %+v (stage review, review.since)", f)
	}
	o := rows["owl"]
	if o.Total != 0 || o.Check != "" {
		t.Errorf("owl: %+v", o)
	}
	if l := TeamLines([]Row{o}, 60, fixtureNow)[1]; !strings.Contains(l, "no checks") || strings.Contains(l, "all checks ticked") {
		t.Errorf("zero checks must not read as all ticked: %q", l)
	}
}

// Slow start, then end: the end arrives while the start's refresh still runs;
// it is not dropped, it runs once after, and several that arrive meanwhile
// collapse into the latest.
func TestCoalescerRunsLatestAfterSlowRun(t *testing.T) {
	started, release, done := make(chan string), make(chan struct{}), make(chan struct{})
	var ran []string
	c := NewCoalescer(func(s string) {
		started <- s
		<-release
		ran = append(ran, s)
		done <- struct{}{}
	})
	c.Do("start")
	if got := <-started; got != "start" {
		t.Fatalf("first run %q", got)
	}
	c.Do("end-1") // arrives while start runs
	c.Do("end-2")
	release <- struct{}{}
	<-done
	if got := <-started; got != "end-2" {
		t.Fatalf("second run %q, want the latest request, end-2", got)
	}
	release <- struct{}{}
	<-done
	c.Do("later") // the worker is idle again: a new request runs
	if got := <-started; got != "later" {
		t.Fatalf("third run %q", got)
	}
	release <- struct{}{}
	<-done
	if strings.Join(ran, ",") != "start,end-2,later" {
		t.Errorf("runs: %v", ran)
	}
}

// Stage objects can coexist (cli.go stageObjects): the stage alone says which
// one counts.
const conflictFixture = `{"id":"act111","stage":"active","assignee":["a"],"acceptance":[{"state":"open","text":"c"}],"asked":{"for":"jhf","what":"stale","since":"2026-12-23T18:00"},"waiting":{"on":"stale","since":"2026-12-23T18:00"},"review":{"by":"x","since":"2026-12-23T18:00"}}
{"id":"ask222","stage":"asked","assignee":["b"],"acceptance":[{"state":"open","text":"c"}],"asked":{"for":"jhf","what":"q","since":"2026-12-23T18:00"},"waiting":{"on":"stale","since":"2026-12-23T18:01"},"review":{"by":"x","since":"2026-12-23T18:01"}}
{"id":"wai333","stage":"waiting","assignee":["c"],"acceptance":[{"state":"open","text":"c"}],"asked":{"for":"jhf","what":"stale","since":"2026-12-23T18:01"},"waiting":{"on":"CI","since":"2026-12-23T18:02"}}
{"id":"rev444","stage":"review","assignee":["d"],"acceptance":[{"state":"open","text":"c"}],"asked":{"for":"jhf","what":"stale","since":"2026-12-23T18:01"},"review":{"by":"crab","since":"2026-12-23T18:03"}}
{"id":"ask555","stage":"asked","assignee":["e"],"landing":"deadbeefcafe","acceptance":[{"state":"open","text":"c"}]}
`

func TestBoardRowsStageGatesTheWait(t *testing.T) {
	rows := BoardRows([]byte(conflictFixture), time.Local)
	for who, want := range map[string]string{"a": "", "b": "asked jhf: q", "c": "waiting on CI", "d": "in review by crab", "e": "asked"} {
		if got := rows[who].Wait; got != want {
			t.Errorf("%s (stage %s): Wait = %q, want %q", who, who, got, want)
		}
	}
	if !rows["b"].Since.Equal(time.Date(2026, 12, 23, 18, 0, 0, 0, time.Local)) {
		t.Errorf("b: since %v is not the asked.since", rows["b"].Since)
	}
	if rows["e"].Check == "landing deadbeef" || strings.Contains(rows["e"].Check, "landing") {
		t.Errorf("e: a landing on a task that is not active shows nothing: %q", rows["e"].Check)
	}
}

const landingFixture = `{"id":"land11","stage":"active","assignee":["shark"],"landing":"0123456789abcdef","fields":{"doing_since":"2026-12-23T18:00"},"acceptance":[{"state":"ticked","text":"a"},{"state":"open","text":"an open check"}]}
{"id":"work22","stage":"active","assignee":["shark"],"fields":{"doing_since":"2026-12-22T10:00"},"acceptance":[{"state":"open","text":"real work"}]}
{"id":"land33","stage":"active","assignee":["fox"],"landing":"abcdef0123456789","acceptance":[]}
{"id":"rev44","stage":"review","assignee":["fox"],"review":{"by":"crab","since":"2026-12-23T18:03"},"acceptance":[]}
`

func TestBoardRowsLandingShowsInPlaceOfTheCheckAndRanksLast(t *testing.T) {
	rows := BoardRows([]byte(landingFixture), time.Local)
	if s := rows["shark"]; s.Task != "work22" || s.Check != "real work" {
		t.Errorf("shark: %+v, an ordinary active task comes before one that waits to land", s)
	}
	// 0rj6k2: a landing task is the lead's to land, parked for the member: a
	// task waiting on someone else's answer is the one the row names.
	if f := rows["fox"]; f.Task != "rev44" || f.Wait != "in review by crab" {
		t.Errorf("fox: %+v, a landing task ranks after review (it is parked for the member)", f)
	}
	if l := BoardRows([]byte(strings.Split(landingFixture, "\n")[2]), time.Local)["fox"]; l.Task != "land33" || l.Check != "landing abcdef012" || l.Wait != "" {
		t.Errorf("fox alone: %+v, a landing task shows 'landing SHA' (9 characters) in place of the check", l)
	}
	only := BoardRows([]byte(strings.SplitN(landingFixture, "\n", 2)[0]), time.Local)["shark"]
	if only.Check != "landing 012345678" || only.Done != 1 || only.Total != 2 {
		t.Errorf("landing replaces the current check, the dots stay: %+v", only)
	}
}

// "no checks" and "all checks ticked" are fallbacks for an empty text only: a
// landing SHA stays when no check is counted (none, or all struck).
func TestLandingSurvivesWithNoCountedChecks(t *testing.T) {
	for name, acc := range map[string]string{"none": `[]`, "all struck": `[{"state":"struck","text":"x"}]`} {
		js := `{"id":"land77","stage":"active","assignee":["wolf"],"landing":"0123456789abcdef","acceptance":` + acc + `}`
		row := BoardRows([]byte(js), time.Local)["wolf"]
		if row.Total != 0 || row.Check != "landing 012345678" {
			t.Fatalf("%s: row %+v", name, row)
		}
		if l := TeamLines([]Row{row}, 80, fixtureNow)[1]; !strings.HasSuffix(l, "landing 012345678") {
			t.Errorf("%s: TeamLines: %q", name, l)
		}
		if l := SelfLines(SelfInfo{Name: "wolf", Row: row}, 80)[0]; !strings.HasSuffix(l, "landing 012345678") {
			t.Errorf("%s: SelfLines: %q", name, l)
		}
	}
}
