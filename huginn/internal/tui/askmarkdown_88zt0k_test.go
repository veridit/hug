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
