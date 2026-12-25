package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// 88zt0k check 3: a question to a person is drawn as Markdown: bold, code
// and list items show as such, not as typed (no ** and no backtick, a
// bullet for each "- " line); and the header's status line holds the
// question's first line only, not the whole text run together.
func TestQuestionIsDrawnAsMarkdownAndTheHeaderShowsItsFirstLine(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	q := "Which runner starts the nightly?\n\n```\ncron: 30 21 * * * nightly\n```\n\n- **(a)** the Mac, always on\n- **(b)** yarlung, quiet\n\nI recommend **(b)**: `hostname` is stable there."
	for _, w := range []int{80, 140} {
		m := stageBoard(t)
		m.opts.User = "jhf"
		if _, err := m.store.Ask("aaaaaa", task.Question{What: q, For: "jhf"}, "nautilus"); err != nil {
			t.Fatal(err)
		}
		m.refresh("")
		m.width, m.height = w, 40
		m.resize()
		m = openTask(t, m, "aaaaaa")
		body := ansi.Strip(m.viewport.View())
		for _, bad := range []string{"**", "`"} {
			if strings.Contains(body, bad) {
				t.Errorf("at %d the question shows %q as typed:\n%s", w, bad, body)
			}
		}
		for _, want := range []string{"• (a) the Mac, always on", "• (b) yarlung, quiet", "I recommend (b): hostname is stable there."} {
			if !strings.Contains(body, want) {
				t.Errorf("at %d the question lacks %q:\n%s", w, want, body)
			}
		}
		head := ansi.Strip(strings.Join(m.detailHeader(mustSelected(t, m)), "\n"))
		if !strings.Contains(head, "└ asked: Which runner starts the nightly?") {
			t.Errorf("at %d the header's status line lacks the first line:\n%s", w, head)
		}
		for _, bad := range []string{"cron:", "yarlung", "recommend"} {
			if strings.Contains(head, bad) {
				t.Errorf("at %d the header holds more than the first line (%q):\n%s", w, bad, head)
			}
		}
	}
}

// 88zt0k review 2, 3, 4: a table, a list item's continued line, a numbered
// list and a ~~~ block are each one piece; angle brackets and plain text
// stay as typed.
func TestQuestionPiecesAreDrawnWhole(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, c := range []struct {
		name, q string
		want    []string
		not     []string
	}{
		{"table", "Which keys?\n\n| key | now | then |\n|---|---|---|\n| j | row | line |\n| m | grab | move |", []string{"key", "grab", "move"}, []string{"|---", "| m |"}},
		{"continued", "Which one?\n\n- **(a)** the first option,\n  goes on here\n- **(b)** the second", []string{"• (a) the first option, goes on here", "• (b) the second"}, []string{"**"}},
		{"numbered", "Which one?\n\n1. the first\n2. the second\n3. the third", []string{"1. the first", "2. the second", "3. the third"}, nil},
		{"nested", "Which one?\n\n- keys\n  - j and k\n  - h and l\n- end", []string{"• keys", "j and k", "h and l", "• end"}, nil},
		{"tilde", "Look:\n\n~~~\ncode **x**\n~~~\n", []string{"code **x**"}, []string{"~~~"}},
		{"angle", "Is `hug task show ID` right, or hug task show <ID>? And List<String> or a<b>c?", []string{"hug task show <ID>", "List<String>", "a<b>c"}, nil},
	} {
		m := stageBoard(t)
		m.opts.User = "jhf"
		if _, err := m.store.Ask("aaaaaa", task.Question{What: c.q, For: "jhf"}, "nautilus"); err != nil {
			t.Fatal(err)
		}
		m.refresh("")
		m.width, m.height = 80, 40
		m.resize()
		m = openTask(t, m, "aaaaaa")
		var lines []string
		for _, l := range strings.Split(ansi.Strip(m.viewport.View()), "\n") {
			lines = append(lines, strings.TrimRight(l, " "))
		}
		body := strings.Join(lines, "\n")
		if i := strings.Index(body, " ? "); i >= 0 {
			body = body[i:]
		}
		if i := strings.Index(body, "└"); i >= 0 {
			body = body[:i]
		}
		for _, w := range c.want {
			// On one line: a continued item is one paragraph, not two.
			found := false
			for _, l := range strings.Split(body, "\n") {
				found = found || strings.Contains(strings.Join(strings.Fields(l), " "), strings.Join(strings.Fields(w), " "))
			}
			if !found {
				t.Errorf("%s: the question lacks %q:\n%s", c.name, w, body)
			}
		}
		for _, n := range c.not {
			if strings.Contains(body, n) {
				t.Errorf("%s: the question shows %q as typed:\n%s", c.name, n, body)
			}
		}
	}
}
