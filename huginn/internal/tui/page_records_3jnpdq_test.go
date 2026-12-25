package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// 3jnpdq: a question on a task page reads clean, and the records hug keeps
// for itself (Sessions, Reviews) are folded away like History.

func askedPage(t *testing.T, q string, w int) (model, string) {
	t.Helper()
	m := stageBoard(t)
	m.opts.User = "jhf"
	if _, err := m.store.Ask("aaaaaa", task.Question{What: q, For: "jhf"}, "nautilus"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	m.width, m.height = w, 40
	m.resize()
	m = openTask(t, m, "aaaaaa")
	return m, ansi.Strip(m.viewport.View())
}

// Check 1: the header's asked: line is plain: no backticks, no stars, and the
// words are kept.
func TestHeaderAskedLineHasNoMarks(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, w := range []int{80, 140} {
		m, _ := askedPage(t, "Does `hug task show` print **both** the id and `title`?\n\n- **(a)** yes\n- **(b)** no", w)
		head := ansi.Strip(strings.Join(m.detailHeader(mustSelected(t, m)), "\n"))
		if !strings.Contains(head, "└ asked: Does hug task show print both the id and title?") || strings.ContainsAny(head, "`*") {
			t.Errorf("at %d the asked: line is not plain, or lost words:\n%s", w, head)
		}
	}
}

// Check 2: one blank line between the pieces of a question, however many the
// markdown renderer puts around a list or a code block.
func TestQuestionPiecesAreOneBlankLineApart(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	q := "Which runner starts the nightly?\n\n```\ncron: 30 21 * * * nightly\n```\n\n- **(a)** the Mac, always on\n- **(b)** yarlung, quiet\n\nI recommend **(b)**."
	for _, w := range []int{80, 140} {
		_, body := askedPage(t, q, w)
		i, j := strings.Index(body, "Which runner"), strings.Index(body, "I recommend")
		if i < 0 || j < i {
			t.Fatalf("at %d the question is not on the page:\n%s", w, body)
		}
		run, most := 0, 0
		for _, l := range strings.Split(body[i:j], "\n")[1:strings.Count(body[i:j], "\n")] {
			if strings.TrimSpace(l) == "" {
				run++
				most = max(most, run)
			} else {
				run = 0
			}
		}
		if most != 1 {
			t.Errorf("at %d the longest run of blank lines in the question is %d, want 1:\n%s", w, most, body[i:j])
		}
	}
}

func recordsPage(t *testing.T) model {
	t.Helper()
	text := "---\nid: 3jn001\ntitle: \"Records\"\nstate: \"doing\"\ntype: feature\npriority: \"medium\"\nassignee: [\"ox\"]\nlabels: []\nrank: \"zzzzzzzzzzwh\"\ncreated: 2026-11-19\nupdated: 2026-11-19\n---\n\n" +
		"## Goal\nThe goal.\n\n## Purpose\nThe purpose.\n\n## Principle\nThe principle.\n\n## Acceptance\n- [ ] one check\n\n" +
		"## Reviews\n- 2026-12-25T17:40 review 1 by crab: amend f94c8f585, findings 2, model claude-opus-5-6/high, session pig:rev1, context separate\n- 2026-12-25T18:40 review 2 by crab: approve e930a0919, findings 0, model claude-opus-5-6/high, session pig:rev2, context separate\n\n" +
		"## Sessions\n- 2026-12-25T17:40 session pig:019b2c by panda from pig:019a77\n- 2026-12-25T18:40 session pig:019b3d by panda\n- 2026-12-25T19:40 session pig:019b4e by panda\n\n" +
		"## History\nhistory entry 1\n"
	file := filepath.Join(t.TempDir(), "3jn001.md")
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	m := fileBoard(t, file, "3jn001", 100, 40)
	m.viewport.GotoTop()
	return m
}

// Check 3: a short Sessions and Reviews are still folded, each with its
// count, and open like History does.
func TestSessionsAndReviewsAreFoldedWithACount(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := recordsPage(t)
	page := detailPlain(m)
	for _, want := range []string{"› SESSIONS (3)", "› REVIEWS (2)"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks the folded %q:\n%s", want, page)
		}
	}
	for _, bad := range []string{"pig:019b2c", "pig:rev1"} {
		if strings.Contains(page, bad) {
			t.Errorf("a session id stands open (%q):\n%s", bad, page)
		}
	}
	// Open like HISTORY: the fold's own key opens it, and the lines show.
	t0, _ := m.selected()
	for _, key := range []string{"sessions", "reviews"} {
		m.unfolded[key] = true
	}
	open := ansi.Strip(m.detailText(t0))
	for _, want := range []string{"⌄ SESSIONS (3)", "pig:019b2c", "⌄ REVIEWS (2)", "approve e930a0919"} {
		if !strings.Contains(open, want) {
			t.Errorf("opened, the page lacks %q:\n%s", want, open)
		}
	}
}
