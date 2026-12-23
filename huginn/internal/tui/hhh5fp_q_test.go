package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/veridit/hug/huginn/internal/task"
)

// hhh5fp checks 6-8 (jhf 2026-12-23, qs6xxh check 5 was below the fold):
// on a task's page the corner reads "Q · N questions for you", N the open
// questions to the viewer on this task; Q reveals the first, then cycles
// them in page order; the overview keeps "? N for you".

// askBoard is stageBoard with aaaaaa asking jhf three questions (two that
// name no check, one on check 2), one asking someone else, and one answered.
func askBoard(t *testing.T, w, h int) model {
	t.Helper()
	m := stageBoard(t)
	m.opts.User = "jhf"
	for _, q := range []task.Question{
		{What: "Is the mark sign right?", For: "jhf"},
		{What: "Keep folding on grouped headings?", For: "jhf"},
		{What: "Ship it today?", For: "jhf", Check: 2},
		{What: "Not for the viewer?", For: "crab"},
	} {
		if _, err := m.store.Ask("aaaaaa", q, "nautilus"); err != nil {
			t.Fatal(err)
		}
	}
	m.refresh("")
	m.width, m.height = w, h
	m.resize()
	return openTask(t, m, "aaaaaa")
}

// cornerOf is the right end of the task page's first line, plain.
func cornerOf(m model) string {
	return strings.TrimSpace(ansi.Strip(strings.SplitN(m.View(), "\n", 2)[0]))
}

func TestCornerCountsThisTasksQuestions(t *testing.T) {
	m := askBoard(t, 100, 24)
	if got := cornerOf(m); !strings.HasSuffix(got, "Q · 3 questions for you") || strings.Contains(got, "? ") {
		t.Fatalf("task corner = %q, want it to end in %q and no '? N for you'", got, "Q · 3 questions for you")
	}
	// Narrow: the shortcut stays, the crumb gives way.
	n := askBoard(t, 36, 24)
	if got := cornerOf(n); !strings.HasSuffix(got, "Q · 3 questions for you") {
		t.Fatalf("narrow corner = %q, want the Q kept", got)
	}
	// The overview keeps '? N for you' and no Q.
	o := press(m, "esc")
	if got := cornerOf(o); !strings.Contains(got, "? ") || !strings.HasSuffix(got, "for you") || strings.Contains(got, "Q ·") {
		t.Fatalf("overview corner = %q, want '? N for you' and no Q", got)
	}
	// Another task, the board still asking the viewer elsewhere: no Q corner
	// and not the board's total either.
	d := press(m, "esc")
	d = openTask(t, d, "bbbbbb")
	if got := cornerOf(d); strings.Contains(got, "Q ·") || strings.Contains(got, "for you") {
		t.Fatalf("a task with no question for the viewer shows %q, want no Q corner", got)
	}
}

func TestCornerOneQuestionIsSingular(t *testing.T) {
	m := stageBoard(t)
	m.opts.User = "jhf"
	if _, err := m.store.Ask("aaaaaa", task.Question{What: "Only one?", For: "jhf"}, "nautilus"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	m = openTask(t, m, "aaaaaa")
	if got := cornerOf(m); !strings.HasSuffix(got, "Q · 1 question for you") {
		t.Fatalf("corner = %q, want Q · 1 question for you", got)
	}
}

// focusedText is the question text the focus is on, "" for none.
func focusedText(t *testing.T, m model) string {
	t.Helper()
	q, ok := m.focusedQuestion(mustSelected(t, m))
	if !ok {
		return ""
	}
	return q.what
}

func TestQRevealsAndCyclesMyQuestions(t *testing.T) {
	m := askBoard(t, 100, 12)
	tk := mustSelected(t, m)
	// Below the fold: the page is scrolled to its end, the first question out of view.
	m.viewport.GotoBottom()
	m.syncDetail()
	if strings.Contains(ansi.Strip(m.View()), "Is the mark sign right?") {
		t.Fatalf("fixture: the first question is in view before Q:\n%s", ansi.Strip(m.View()))
	}
	want := []string{"Is the mark sign right?", "Keep folding on grouped headings?", "Ship it today?", "Is the mark sign right?"}
	for i, w := range want {
		before := m.viewport.YOffset
		m = press(m, "Q")
		if got := focusedText(t, m); got != w {
			t.Fatalf("Q press %d focuses %q, want %q (page order, wrapping)", i+1, got, w)
		}
		if !strings.Contains(ansi.Strip(m.View()), w) {
			t.Fatalf("Q press %d: %q is not in view (offset %d -> %d):\n%s", i+1, w, before, m.viewport.YOffset, ansi.Strip(m.View()))
		}
	}
	// The question for someone else is never a stop.
	for range 5 {
		m = press(m, "Q")
		if got := focusedText(t, m); got == "Not for the viewer?" || got == "" {
			t.Fatalf("Q reached %q", got)
		}
	}
	_ = tk
}

func TestQWithOneQuestionReturnsThere(t *testing.T) {
	m := stageBoard(t)
	m.opts.User = "jhf"
	if _, err := m.store.Ask("aaaaaa", task.Question{What: "Only one?", For: "jhf"}, "nautilus"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	m.height = 12
	m.resize()
	m = openTask(t, m, "aaaaaa")
	m = press(m, "Q")
	if got := focusedText(t, m); got != "Only one?" {
		t.Fatalf("first Q focuses %q", got)
	}
	m = press(m, "tab", "tab")
	m = press(m, "Q")
	if got := focusedText(t, m); got != "Only one?" {
		t.Fatalf("Q after leaving focuses %q, want it back on the one question", got)
	}
}

func TestQKeysAroundIt(t *testing.T) {
	m := askBoard(t, 100, 24)
	m = press(m, "Q", "a")
	if !m.answerBox.Focused() {
		t.Fatalf("a after Q does not open the answer box")
	}
	// Q types normally in a prompt.
	m = press(m, "Q", "Q")
	if !strings.Contains(ansi.Strip(m.View()), "answer: QQ") {
		t.Fatalf("Q is not typed in the answer:\n%s", ansi.Strip(m.View()))
	}
	h := askBoard(t, 100, 24)
	h = press(h, "?")
	if !h.help {
		t.Fatalf("? no longer opens help")
	}
}

// Colour: the amber of overview ASKED, in the corner and on the ? beside a
// question, and nowhere else on the check row.
func TestAmberOnCornerAndQuestionMark(t *testing.T) {
	m := askBoard(t, 100, 24)
	m.styles = newTheme()
	m.styles.renderer.SetColorProfile(termenv.TrueColor)
	amberQ := m.styles.forYou.Bold(true).Underline(true).Render("Q")
	if first := strings.SplitN(m.View(), "\n", 2)[0]; !strings.Contains(first, amberQ) {
		t.Fatalf("corner lacks the underlined amber Q %q: %q", amberQ, first)
	}
	tk := mustSelected(t, m)
	var row string
	for _, l := range strings.Split(m.detailText(tk), "\n") {
		if strings.Contains(ansi.Strip(l), "☐ 2. b") {
			row = l
		}
	}
	if row == "" {
		t.Fatalf("no check 2 row in:\n%s", ansi.Strip(m.detailText(tk)))
	}
	if !strings.Contains(row, m.styles.forYou.Render("?")) {
		t.Fatalf("the ? on check 2 is not amber: %q", row)
	}
	if strings.Contains(row, m.styles.forYou.Render("☐")) || strings.Contains(row, m.styles.forYou.Render("b")) {
		t.Fatalf("more than the ? is amber on the check row: %q", row)
	}
	// NO_COLOR keeps the symbols.
	t.Setenv("NO_COLOR", "1")
	p := askBoard(t, 100, 24)
	if !strings.Contains(ansi.Strip(p.detailText(mustSelected(t, p))), "? ☐ 2. b") || !strings.Contains(cornerOf(p), "Q ·") {
		t.Fatalf("NO_COLOR lost the symbols")
	}
}
