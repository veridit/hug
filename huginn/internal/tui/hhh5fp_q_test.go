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
	if strings.Contains(ansi.Strip(m.viewport.View()), "Is the mark sign right?") { // the status line under the title names it too (zpywwm)
		t.Fatalf("fixture: the first question is in view before Q:\n%s", ansi.Strip(m.View()))
	}
	want := []string{"Is the mark sign right?", "Keep folding on grouped headings?", "Ship it today?", "Is the mark sign right?"}
	for i, w := range want {
		before := m.viewport.YOffset
		m = press(m, "Q")
		if got := focusedText(t, m); got != w {
			t.Fatalf("Q press %d focuses %q, want %q (page order, wrapping)", i+1, got, w)
		}
		if !strings.Contains(ansi.Strip(m.viewport.View()), w) {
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

// Colour: the amber of overview ASKED in the corner and on the ? of a
// question, and nowhere else: the text of a block question, a check's text
// and the cursor keep their own colours.
func TestAmberOnCornerAndQuestionMark(t *testing.T) {
	m := askBoard(t, 100, 24)
	m.styles = newTheme()
	m.styles.renderer.SetColorProfile(termenv.TrueColor)
	amberQ := m.styles.forYou.Bold(true).Underline(true).Render("Q")
	if first := strings.SplitN(m.View(), "\n", 2)[0]; !strings.Contains(first, amberQ) {
		t.Fatalf("corner lacks the underlined amber Q %q: %q", amberQ, first)
	}
	amber := m.styles.forYou.Render("?")
	for _, focused := range []bool{false, true} {
		v := m
		if focused {
			v.detailPane, v.question = focusQuestion, 0 // the first block question
			v.syncDetail()
		} else {
			v.detailPane = focusPage
			v.syncDetail()
		}
		tk := mustSelected(t, v)
		rows := map[string]string{}
		for _, l := range strings.Split(v.detailText(tk), "\n") {
			for _, key := range []string{"Is the mark sign right?", "☐ 2. b", "         Ship it today?"} {
				if strings.Contains(ansi.Strip(l), key) {
					rows[key] = l
				}
			}
		}
		for _, key := range []string{"Is the mark sign right?", "☐ 2. b", "         Ship it today?"} {
			if rows[key] == "" {
				t.Fatalf("focused=%v: no row for %q in:\n%s", focused, key, ansi.Strip(v.detailText(tk)))
			}
		}
		for key, row := range rows {
			if strings.Contains(key, "Ship") {
				continue
			}
			if !strings.Contains(row, amber) {
				t.Fatalf("focused=%v: the ? before %q is not amber: %q", focused, key, row)
			}
			if strings.Count(row, amber) != 1 {
				t.Fatalf("focused=%v: %q has more than the one amber ?: %q", focused, key, row)
			}
		}
		// The block question's text, punctuation and all, is the normal colour.
		block := rows["Is the mark sign right?"]
		// Drawn as Markdown (88zt0k) the words are in the page's body
		// colour, as the Goal's are (38;5;252 on dark), not in amber: the
		// ? is the one amber thing in the row.
		after := block[strings.Index(block, amber)+len(amber):]
		if strings.Contains(after, "38;2;255;179;84") || !strings.Contains(after, "\x1b[38;5;252mIs the mark sign") {
			t.Fatalf("focused=%v: block text is not in the body colour, or holds amber: %q", focused, after)
		}
		if focused {
			if cursor := v.signIn(">", false); !strings.Contains(block, cursor) {
				t.Fatalf("the cursor lost its own style: %q (want %q)", block, cursor)
			}
		}
		// The text under check 2 is the normal colour too, not amber.
		if row := rows["         Ship it today?"]; row == "" || strings.Contains(row, v.styles.forYou.Render("Ship it today?")) {
			t.Fatalf("a question's text is amber: %q", row)
		}
	}
	// NO_COLOR keeps the symbols.
	t.Setenv("NO_COLOR", "1")
	p := askBoard(t, 100, 24)
	if !strings.Contains(ansi.Strip(p.detailText(mustSelected(t, p))), "? ☐ 2. b") || !strings.Contains(cornerOf(p), "Q ·") {
		t.Fatalf("NO_COLOR lost the symbols")
	}
}

// An answered question and a question for someone else are no stops, and
// are not counted.
func TestQSkipsAnsweredQuestions(t *testing.T) {
	m := stageBoard(t)
	m.opts.User = "jhf"
	for _, q := range []task.Question{
		{What: "First?", For: "jhf"},
		{What: "Second, answered?", For: "jhf"},
		{What: "Third?", For: "jhf"},
	} {
		if _, err := m.store.Ask("aaaaaa", q, "nautilus"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.store.AnswerQuestion("aaaaaa", 2, "yes", "jhf"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	m = openTask(t, m, "aaaaaa")
	if got := cornerOf(m); !strings.HasSuffix(got, "Q · 2 questions for you") {
		t.Fatalf("corner counts the answered one: %q", got)
	}
	for i, w := range []string{"Third?", "First?", "Third?"} {
		m = press(m, "Q")
		if got := focusedText(t, m); got != w {
			t.Fatalf("Q press %d focuses %q, want %q", i+1, got, w)
		}
	}
}

// A tall Acceptance with questions on its checks (the qs6xxh shape): the size
// rule never folds a list that asks something of a person (workTall,
// anyCheckAsked), so nothing hides a question but the fold of the page; Q
// shows the question with its answer action, and a second Q advances and
// wraps even when a question's block is taller than the page.
func TestQInTallAcceptance(t *testing.T) {
	m := sizedTask(t, 1, 1, 1)
	m.opts.User = "jhf"
	long := strings.TrimSpace(strings.Repeat("a long question line that fills the width of the page. ", 12))
	for _, q := range []task.Question{
		{What: "Check 30 asks?", For: "jhf", Check: 30},
		{What: long, For: "jhf", Check: 35},
	} {
		if _, err := m.store.Ask("qs6x01", q, "ox"); err != nil {
			t.Fatal(err)
		}
	}
	m.refresh("")
	m.height = 14
	m.resize()
	m = openTask(t, m, "qs6x01")
	tk := mustSelected(t, m)
	m.unfolded = nil
	if m.sectionShut(tk, "acceptance") {
		t.Fatalf("a list that asks something is folded by size")
	}
	if n := len(strings.Split(ansi.Strip(m.detailText(tk)), "\n")); n < 4*m.viewport.Height {
		t.Fatalf("fixture: the page is %d lines at height %d, not tall", n, m.viewport.Height)
	}
	m.detailPane = focusPage
	m.viewport.GotoTop()
	m.syncDetail()
	m = press(m, "Q")
	view := ansi.Strip(m.View())
	if focusedText(t, m) != "Check 30 asks?" || !strings.Contains(view, "30. check number 30") || answerActions(view) < 1 {
		t.Fatalf("first Q: focus %q:\n%s", focusedText(t, m), view)
	}
	m = press(m, "Q")
	if got := focusedText(t, m); got != long {
		t.Fatalf("second Q focuses %q, want the long question", got)
	}
	if s, e, ok := m.markedBlock(); !ok || e-s+1 <= m.viewport.Height {
		t.Fatalf("fixture: the long question's block (%d..%d) fits the %d-line view", s, e, m.viewport.Height)
	}
	m = press(m, "Q")
	if got := focusedText(t, m); got != "Check 30 asks?" {
		t.Fatalf("third Q focuses %q, want it wrapped to the first (stuck on the tall block?)", got)
	}
}

// Q has nothing to go to while a file is shown: no Q in the corner, no help
// row, the key does nothing.
func TestQNotOnAShownFile(t *testing.T) {
	m, _ := pictureModel(t, 100, 30, nil, "rows.ans")
	m = openTask(t, m, "000002")
	if !strings.Contains(cornerOf(m), "Q · 1 question for you") {
		t.Fatalf("fixture: no Q on the task page: %q", cornerOf(m))
	}
	f := press(m, "enter")
	if !f.glance {
		t.Fatalf("Enter did not show the file")
	}
	if got := cornerOf(f); strings.Contains(got, "Q ·") {
		t.Fatalf("a shown file advertises Q: %q", got)
	}
	before := f.viewport.YOffset
	g := press(f, "Q")
	if !g.glance || g.viewport.YOffset != before || g.message != f.message {
		t.Fatalf("Q did something on a shown file: glance %v offset %d message %q", g.glance, g.viewport.YOffset, g.message)
	}
	g = press(g, "?")
	if strings.Contains(ansi.Strip(g.View()), "go to the next question") {
		t.Fatalf("help on a shown file lists Q")
	}
}
