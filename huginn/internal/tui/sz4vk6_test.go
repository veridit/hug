package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// sz4vk6: m on a check grabs it, j/k move it on screen, Enter writes the move
// once, Esc puts it back. J and K are not move keys (crab rnz5t7: they scroll
// on the page and page in lists).
func checksModel(t *testing.T, accept ...string) (m model, commits *[]string, id string) {
	t.Helper()
	t.Setenv("NO_COLOR", "1")
	m = fixture(t)
	m.width, m.height = 100, 40
	m.resize()
	alpha := alphaTask(m)
	id = alpha.ID
	if _, err := m.store.SetText(id, nil, accept); err != nil {
		t.Fatal(err)
	}
	var log []string
	m.opts.Commit = func(msg string) error { log = append(log, msg); return nil }
	m.refresh(alphaTask(m).Path)
	m = press(m, "enter") // open Alpha: the checks are focused
	if m.detailPane != focusAcceptance {
		t.Fatal("setup: the checks are not focused")
	}
	m = press(m, "enter") // enter the checks: j/k step
	return m, &log, id
}

func order(m model) string {
	var out []string
	for _, a := range alphaTask(m).Acceptance {
		out = append(out, a.Text)
	}
	return strings.Join(out, "|")
}

// checkRows is the checks as the page draws them: "1. text" per line.
func checkRows(m model) []string {
	var out []string
	for _, l := range strings.Split(ansi.Strip(m.detailText(alphaTask(m))), "\n") {
		if i := strings.Index(l, ". "); i > 0 && i <= 16 && strings.ContainsAny(l[:i], "0123456789") && strings.ContainsAny(l[:i], "☐☑☒") {
			out = append(out, strings.TrimSpace(l[i-1:]))
		}
	}
	return out
}

func TestMGrabsACheckJKMoveItAndEnterWritesOnce(t *testing.T) {
	m, commits, _ := checksModel(t, "third check", "fourth check")
	start := order(m) // first check|second check|third check|fourth check
	m = press(m, "j", "j")
	if m.acceptance != 2 {
		t.Fatalf("setup: marked check %d, want 3", m.acceptance+1)
	}
	m = press(m, "m")
	m = press(m, "k", "k")
	if got := order(m); got != start || len(*commits) != 0 {
		t.Fatalf("moving a grabbed check on screen wrote: order %q commits %v", got, *commits)
	}
	if rows := checkRows(m); len(rows) < 3 || !strings.Contains(rows[0], "third check") || !strings.Contains(rows[2], "second check") {
		t.Fatalf("the page does not show the grabbed check at the top: %q", rows)
	}
	m = press(m, "enter")
	if got := order(m); got != "third check|first check|second check|fourth check" {
		t.Fatalf("after Enter: %q (message %q)", got, m.message)
	}
	if len(*commits) != 1 || !strings.Contains((*commits)[0], "--move-check") {
		t.Fatalf("Enter did not write exactly one commit: %v", *commits)
	}
	if m.acceptance != 0 {
		t.Errorf("focus is on check %d, want it to follow the moved check to 1", m.acceptance+1)
	}
	// A grab dropped where it began writes nothing.
	m = press(m, "m", "enter")
	if len(*commits) != 1 {
		t.Errorf("a grab dropped in place wrote a commit: %v", *commits)
	}
}

func TestEscPutsAGrabbedCheckBack(t *testing.T) {
	m, commits, _ := checksModel(t, "third check")
	start := order(m)
	m = press(m, "m", "j", "j", "esc")
	if got := order(m); got != start || len(*commits) != 0 {
		t.Fatalf("Esc after a grab: order %q commits %v", got, *commits)
	}
	if rows := checkRows(m); len(rows) < 3 || !strings.Contains(rows[0], "first check") {
		t.Fatalf("the page is not back in its order: %q", rows)
	}
	if m.acceptance != 0 {
		t.Errorf("focus is on check %d after Esc, want the grabbed check's own place 1", m.acceptance+1)
	}
}

func TestJAndKDoNotMoveACheck(t *testing.T) {
	m, commits, _ := checksModel(t, "third check")
	start := order(m)
	m = press(m, "J", "K", "J")
	if order(m) != start || len(*commits) != 0 {
		t.Fatalf("J/K moved or wrote a check: %q %v", order(m), *commits)
	}
}

func TestAnOpenQuestionFollowsItsGrabbedCheck(t *testing.T) {
	m, commits, id := checksModel(t, "third check")
	if _, err := m.store.Take(id, "tester"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.Ask(id, task.Question{What: "Is it right?", For: "tester", Check: 2}, "tester"); err != nil {
		t.Fatal(err)
	}
	m.refresh(alphaTask(m).Path)
	m = press(m, "j", "m", "j") // second check down to place 3, on screen
	var line string
	lines := strings.Split(ansi.Strip(m.detailText(alphaTask(m))), "\n")
	for i, l := range lines {
		if strings.Contains(l, "second check") && i+1 < len(lines) {
			line = lines[i+1] // the question is under the check it is about
		}
	}
	if rows := checkRows(m); len(rows) < 3 || !strings.Contains(rows[2], "second check") || !strings.Contains(line, "Is it right?") {
		t.Fatalf("grabbed page: %q, the line under the grabbed check %q", rows, line)
	}
	m = press(m, "enter")
	for _, q := range task.OpenQuestions(alphaTask(m)) {
		if q.Text == "Is it right?" && q.Check != 3 {
			t.Errorf("the question is about check %d, want 3: the check it was asked about moved to 3", q.Check)
		}
	}
	if len(*commits) != 1 {
		t.Errorf("commits %v, want one", *commits)
	}
}

// Another writer moved the check while it was grabbed: Enter is refused with
// what the check reads now, and nothing is written.
func TestAGrabbedCheckThatChangedIsRefusedAtEnter(t *testing.T) {
	m, commits, id := checksModel(t, "third check")
	m = press(m, "m", "j")
	if _, err := m.store.MoveCheck(id, 1, 3, "first check"); err != nil { // someone else
		t.Fatal(err)
	}
	after := order(alphaTask2(m, t))
	m = press(m, "enter")
	if len(*commits) != 0 {
		t.Errorf("a stale grab wrote a commit: %v", *commits)
	}
	if !strings.Contains(m.message, "now reads") {
		t.Errorf("the refusal does not say what the check reads now: %q", m.message)
	}
	if got := order(m); got != after {
		t.Errorf("a refused grab changed the order: %q, was %q", got, after)
	}
}

func alphaTask2(m model, t *testing.T) model {
	m.refresh(alphaTask(m).Path)
	return m
}

// A check that wraps to three lines, grabbed and moved to the bottom of a
// short pane at 80 columns, stays wholly in view after every move.
func TestAGrabbedThreeLineCheckStaysInViewAtTheBottom(t *testing.T) {
	long := strings.Repeat("a long check that wraps over several lines ", 4)
	m, _, _ := checksModel(t, long, "fifth check", "sixth check", "seventh check", "eighth check")
	m.width, m.height = 80, 14
	m.resize()
	for i := 0; i < 8 && m.acceptance < 2; i++ {
		m = press(m, "j") // a short pane scrolls before it steps
	}
	m = press(m, "m") // the long one is the third check
	if s, e, ok := m.markedBlock(); !ok || e-s != 2 {
		t.Fatalf("setup: the grabbed check is not three lines: %d-%d %v", s, e, ok)
	}
	for i := 0; i < 5; i++ {
		m = press(m, "j")
		s, e, ok := m.markedBlock()
		if !ok {
			t.Fatalf("after %d moves no check is marked", i+1)
		}
		if s < m.viewport.YOffset || e >= m.viewport.YOffset+m.viewport.Height {
			t.Fatalf("after %d moves the grabbed check (lines %d-%d) is not wholly in the pane (offset %d, height %d)", i+1, s, e, m.viewport.YOffset, m.viewport.Height)
		}
	}
}

func TestAcceptanceHeadingNamesMToMove(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, w := range []int{80, 100} {
		m := fixture(t)
		m.width, m.height = w, 40
		m.resize()
		m = press(m, "enter")
		found := false
		for _, line := range strings.Split(ansi.Strip(m.detailText(alphaTask(m))), "\n") {
			if strings.Contains(line, "ACCEPTANCE") {
				found = true
				for _, want := range []string{"Space ticks", "- strikes out", "+ adds", "m moves"} {
					if !strings.Contains(line, want) {
						t.Errorf("at %d the heading %q does not say %q", w, line, want)
					}
				}
			}
		}
		if !found {
			t.Errorf("at %d no ACCEPTANCE heading", w)
		}
	}
}

// crab sz4vk6 amend 3: a grabbed check holds back a reload, as a grabbed task
// does, and a page drawn after the checks went away does not panic.
func TestACheckGrabHoldsBackAReload(t *testing.T) {
	m, _, _ := checksModel(t, "third check")
	m = press(m, "m", "j")
	if !m.busy() {
		t.Error("a grabbed check must hold back a reload, as a grabbed task does")
	}
	if m.pulsing() {
		t.Error("the sign pulses during a check grab; it does not during a task grab")
	}
}

func TestAGrabbedPageDrawsWhenChecksWentAway(t *testing.T) {
	m, _, _ := checksModel(t, "third check", "fourth check")
	m = press(m, "m", "G")
	tk := alphaTask(m)
	tk.Acceptance = tk.Acceptance[:2]
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("drawing panics: %v", r)
		}
	}()
	_ = m.grabbedView(tk)
}
