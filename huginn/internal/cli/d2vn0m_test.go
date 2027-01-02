package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// d2vn0m (orangutan, 1 January: five refused takes in a row, each naming
// one more task): one refused take names everything that stands in the way,
// one row and one command each.

type blockedFixture struct {
	a     *App
	stale []string // s1: stale and in hand; s2: stale, every check holds, held with s1
	hand  []string // a1, a2: touched now, held with s1
	todo  string
}

func blockedBoard(t *testing.T) blockedFixture {
	t.Helper()
	now := time.Now().Truncate(time.Minute)
	staleClock(t, now.Add(-48*time.Hour))
	a := app(t)
	a.Env["HUG_MODEL"] = ""
	execute(t, a, "init")
	f := blockedFixture{a: a}
	s1 := newStaleTask(t, a, "Plain and old", "built")
	s2 := newStaleTask(t, a, "Finished and old", "built")
	execute(t, a, "take", s1, "--as", "crab", "--model", "m")
	execute(t, a, "take", s2, "--with", s1, "--as", "crab", "--model", "m")
	execute(t, a, "check", s2, "1", "--as", "crab", "--model", "m")
	f.stale = []string{s1, s2}
	for _, title := range []string{"In hand one", "In hand two"} {
		id := newStaleTask(t, a, title, "built")
		execute(t, a, "take", id, "--with", s1, "--as", "crab", "--model", "m")
		f.hand = append(f.hand, id)
	}
	staleClock(t, now)
	for _, id := range f.hand {
		execute(t, a, "note", id, "on it", "--as", "crab", "--model", "m")
	}
	f.todo = newStaleTask(t, a, "New work", "built")
	return f
}

// fixLines are the fix: lines of a refusal, without the prefix.
func fixLines(out string) []string {
	var got []string
	for _, m := range staleFixLine.FindAllStringSubmatch(out, -1) {
		got = append(got, m[1])
	}
	return got
}

// d2vn0m check 1: two stale and two active tasks, one refusal names all
// four, each with its command; no row or fix line is longer than 160.
func TestRefusedTakeNamesEveryTaskInTheWay(t *testing.T) {
	f := blockedBoard(t)
	code, out := runText(f.a, "take", f.todo, "--as", "crab", "--model", "m")
	if code != 3 {
		t.Fatalf("exit %d, want 3:\n%s", code, out)
	}
	fixes := fixLines(out)
	if len(fixes) != 4 {
		t.Fatalf("%d fix: lines, want one per task in the way (4):\n%s", len(fixes), out)
	}
	for _, id := range append(append([]string{}, f.stale...), f.hand...) {
		if !strings.Contains(out, "\n"+id+" (") {
			t.Errorf("no row for %s:\n%s", id, out)
		}
		found := false
		for _, fix := range fixes {
			found = found || strings.Contains(fix, " "+id)
		}
		if !found {
			t.Errorf("no command for %s:\n%s", id, out)
		}
	}
	if !strings.Contains(fixes[0]+fixes[1], "hug task done "+f.stale[1]) {
		t.Errorf("the finished stale task's command is done:\n%s", out)
	}
	for _, l := range strings.Split(out, "\n") {
		if n := len([]rune(l)); n > 160 && !strings.HasPrefix(l, "not taking") {
			t.Errorf("row of %d characters: %s", n, l)
		}
	}
	if !strings.Contains(out, "hug task set ID --state todo") || !strings.Contains(out, "--with ID") {
		t.Errorf("the other two ways are not named:\n%s", out)
	}
	if strings.Contains(out, "fix: hug task note "+f.stale[0]) {
		t.Errorf("a stale task in hand is told to note, which frees nothing:\n%s", out)
	}
}

// splitCommand splits a fix: line into words, honouring double quotes.
func splitCommand(s string) []string {
	var out []string
	var cur strings.Builder
	in, has := false, false
	for _, r := range s {
		switch {
		case r == '"':
			in, has = !in, true
		case r == ' ' && !in:
			if has {
				out, has = append(out, cur.String()), false
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if has {
		out = append(out, cur.String())
	}
	return out
}

// d2vn0m check 2: the printed commands, run as they stand, and the take
// works on the next try.
func TestTakeWorksAfterThePrintedCommands(t *testing.T) {
	f := blockedBoard(t)
	_, out := runText(f.a, "take", f.todo, "--as", "crab", "--model", "m")
	fixes := fixLines(out)
	if len(fixes) != 4 {
		t.Fatalf("%d fix: lines, want 4:\n%s", len(fixes), out)
	}
	for _, fix := range fixes {
		w := splitCommand(fix)
		if len(w) < 3 || w[0] != "hug" || w[1] != "task" {
			t.Fatalf("not a hug task command: %q", fix)
		}
		if code, o := runText(f.a, append(w[2:], "--as", "crab", "--model", "m")...); code != 0 {
			t.Fatalf("%s: exit %d\n%s", fix, code, o)
		}
	}
	if code, o := runText(f.a, "take", f.todo, "--as", "crab", "--model", "m"); code != 0 {
		t.Fatalf("the take is still refused after every printed command: exit %d\n%s", code, o)
	}
}

// d2vn0m check 3: the last line of a refused take is a fix: line, as text
// (stale, busy, both) and as JSON, whose next is a fix.
func TestLastLineOfARefusedTakeIsAFix(t *testing.T) {
	f := blockedBoard(t)
	check := func(what, out string) {
		t.Helper()
		lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
		if last := lines[len(lines)-1]; !strings.HasPrefix(last, "fix: hug task ") {
			t.Errorf("%s: last line is %q:\n%s", what, last, out)
		}
	}
	_, out := runText(f.a, "take", f.todo, "--as", "crab", "--model", "m")
	check("stale and active", out)
	code, stdout, _ := runJSON(f.a, "take", f.todo, "--as", "crab", "--model", "m", "--json")
	var r struct {
		Fix   string   `json:"fix"`
		Next  string   `json:"next"`
		Fixes []string `json:"fixes"`
	}
	if e := json.Unmarshal([]byte(stdout), &r); e != nil || code != 3 || len(r.Fixes) != 4 || !strings.HasPrefix(r.Next, "hug task ") || r.Next != r.Fix {
		t.Errorf("JSON refusal: exit %d %v %+v\n%s", code, e, r, stdout)
	}
	// One active task: the busy refusal.
	g := boardApp(t)
	x, y := newStaleTask(t, g, "First", "C"), newStaleTask(t, g, "Second", "C")
	execute(t, g, "take", x, "--as", "crab", "--model", "m")
	_, out = runText(g, "take", y, "--as", "crab", "--model", "m")
	check("busy", out)
}

// d2vn0m: only tasks that really block get a row: a waiting, asked or
// landing task of the taker is not listed, and one active task alone keeps
// take's busy refusal (its detour and --with ways).
func TestOnlyTasksThatBlockGetARow(t *testing.T) {
	t.Parallel()
	g := boardApp(t)
	x, y, w := newStaleTask(t, g, "First", "C"), newStaleTask(t, g, "Second", "C"), newStaleTask(t, g, "Waits", "C")
	execute(t, g, "take", w, "--as", "crab", "--model", "m")
	execute(t, g, "wait", w, "on CI", "--as", "crab", "--model", "m")
	execute(t, g, "take", x, "--as", "crab", "--model", "m")
	_, out := runText(g, "take", y, "--as", "crab", "--model", "m")
	if strings.Contains(out, w) || len(fixLines(out)) != 5 || !strings.Contains(out, "hug task take "+y+" --with "+x) {
		t.Fatalf("a waiting task got a row, or the busy refusal changed:\n%s", out)
	}
}

// d2vn0m, crab's review item 1: a command is never cut. A stale row whose
// own step carries a 200-character question prints the whole command, its
// quotes closed, so it can be pasted.
func TestLongStepIsPrintedWholeNeverCut(t *testing.T) {
	now := time.Now().Truncate(time.Minute)
	staleClock(t, now.Add(-48*time.Hour))
	a := boardApp(t)
	execute(t, a, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
	long := "Jørgen confirms on his board after release that " + strings.TrimSpace(strings.Repeat("every long word counts ", 8))
	id := newStaleTask(t, a, "Person check", "built", long)
	todo := newStaleTask(t, a, "New work", "built")
	execute(t, a, "take", id, "--as", "crab", "--model", "m")
	execute(t, a, "check", id, "1", "--as", "crab", "--model", "m")
	staleClock(t, now)
	_, out := runText(a, "take", todo, "--as", "crab", "--model", "m")
	fixes := fixLines(out)
	if len(fixes) != 1 || !strings.Contains(fixes[0], long) || strings.Count(fixes[0], `"`)%2 != 0 || strings.HasSuffix(fixes[0], "...") {
		t.Fatalf("the command was cut (%d characters, want it whole):\n%s", len([]rune(long)), out)
	}
	if w := splitCommand(fixes[0]); len(w) < 2 || w[len(w)-1] != long {
		t.Fatalf("the command does not parse to the whole question: %q", w)
	}
}
