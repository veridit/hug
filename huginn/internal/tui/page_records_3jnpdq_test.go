package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// 3jnpdq: a question on a task page reads clean, and the records hug keeps
// for itself (Sessions, Reviews) are folded away like History.

func askedPage(t *testing.T, q string, w int, check ...int) (model, string) {
	t.Helper()
	m := stageBoard(t)
	m.opts.User = "jhf"
	ask := task.Question{What: q, For: "jhf"}
	if len(check) > 0 {
		ask.Check = check[0]
	}
	if _, err := m.store.Ask("aaaaaa", ask, "nautilus"); err != nil {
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

// Check 2: one blank line between the pieces of a question, however many
// the markdown renderer puts around a list or a code block: asked on a check
// (drawn in the check's row) and asked without one. A code block keeps the
// blank lines written in it.
func TestQuestionPiecesAreOneBlankLineApart(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	q := "Which runner starts the nightly?\n\n```\ncron: 30 21 * * * nightly\n\n\nrunner: mac\n```\n\n- **(a)** the Mac, always on\n- **(b)** yarlung, quiet\n\nI recommend **(b)**."
	for _, check := range []int{0, 2} {
		for _, w := range []int{80, 140} {
			_, body := askedPage(t, q, w, check)
			i, j := strings.Index(body, "Which runner"), strings.Index(body, "I recommend")
			if i < 0 || j < i {
				t.Fatalf("check %d at %d the question is not on the page:\n%s", check, w, body)
			}
			var runs []int
			run := 0
			for _, l := range strings.Split(body[i:j], "\n")[1:strings.Count(body[i:j], "\n")] {
				if strings.TrimSpace(l) == "" {
					run++
				} else {
					if run > 0 {
						runs = append(runs, run)
					}
					run = 0
				}
			}
			if run > 0 {
				runs = append(runs, run)
			}
			// pieces: the heading line, code (with 2 blank lines in it), list
			want := []int{1, 2, 1, 1}
			if fmt.Sprint(runs) != fmt.Sprint(want) {
				t.Errorf("check %d at %d: blank runs %v, want %v (one between pieces, the code block's own two kept):\n%s", check, w, runs, want, body[i:j])
			}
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
	// Open like HISTORY: move to the heading, Enter opens, Enter shuts.
	for _, name := range []string{"SESSIONS (3)", "REVIEWS (2)"} {
		m := recordsPage(t)
		for n := 0; n < 20 && !strings.Contains(detailPlain(m), "▸ "+name); n++ {
			m = press(m, "shift+tab")
		}
		if !strings.Contains(detailPlain(m), "▸ "+name+" · Enter opens") {
			t.Fatalf("the focus does not reach %s:\n%s", name, detailPlain(m))
		}
		m = press(m, "enter")
		open := detailPlain(m)
		if !strings.Contains(open, "▸ "+name+" · Enter folds") || !strings.Contains(open, "pig:019b2c") && !strings.Contains(open, "approve e930a0919") {
			t.Errorf("Enter did not open %s:\n%s", name, open)
		}
		if m = press(m, "enter"); strings.Contains(detailPlain(m), "pig:019b2c") || strings.Contains(detailPlain(m), "approve e930a0919") {
			t.Errorf("a second Enter did not shut %s:\n%s", name, detailPlain(m))
		}
	}
}

// The margins a renderer puts round a piece may be spaces in colour codes:
// they come off the ends, and the blank lines inside stay.
func TestTrimBlankEndsSeesThroughColourCodes(t *testing.T) {
	blank := "\x1b[38;5;252m   \x1b[0m"
	got := trimBlankEnds(strings.Join([]string{"", blank, "a", blank, "", blank, "b", blank, ""}, "\n"))
	if want := strings.Join([]string{"a", blank, "", blank, "b"}, "\n"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
