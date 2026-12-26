package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// 6729a8 check 1: the text of a request, its account, a question of the
// Questions record and its answer is drawn as Markdown (bold, code, a list,
// a code block), and what is stored is what was typed.
const formatted6729a8 = "Please do **both**:\n\n- run `hug task ls`\n- read the note\n\n```\nGOOS=linux go vet\n```\n\nThen say **done**."

func assertFormatted6729a8(t *testing.T, what string, width int, body string) {
	t.Helper()
	for _, bad := range []string{"**", "`"} {
		if strings.Contains(body, bad) {
			t.Errorf("%s at %d shows %q as typed:\n%s", what, width, bad, body)
		}
	}
	for _, want := range []string{"• run hug task ls", "• read the note", "GOOS=linux go vet", "Then say done."} {
		if !strings.Contains(body, want) {
			t.Errorf("%s at %d lacks %q:\n%s", what, width, want, body)
		}
	}
}

func TestRequestAndAccountAreDrawnAsMarkdown6729a8(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, w := range []int{80, 140} {
		m := stageBoard(t)
		m.opts.User = "jhf"
		if _, err := m.store.Request("aaaaaa", formatted6729a8, "jhf"); err != nil {
			t.Fatal(err)
		}
		m.refresh("")
		m.width, m.height = w, 60
		m.resize()
		tk := mustSelected(t, m)
		if got := tk.Requests[0].Text; got != formatted6729a8 {
			t.Fatalf("stored %q, typed %q", got, formatted6729a8)
		}
		m = openTask(t, m, "aaaaaa")
		assertFormatted6729a8(t, "the request", w, ansi.Strip(m.detailText(tk)))
		if _, err := m.store.Resolve("aaaaaa", 1, formatted6729a8, "crab"); err != nil {
			t.Fatal(err)
		}
		m.refresh("")
		tk = mustSelected(t, m)
		page := ansi.Strip(m.detailText(tk))
		if strings.Count(page, "• run hug task ls") != 2 {
			t.Errorf("at %d the request and its account are not both drawn:\n%s", w, page)
		}
		if strings.Contains(page, "**") || strings.Contains(page, "`") {
			t.Errorf("at %d the account shows marks as typed:\n%s", w, page)
		}
	}
}

func TestQuestionRecordAndAnswerAreDrawnAsMarkdown6729a8(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, w := range []int{80, 140} {
		m := stageBoard(t)
		m.opts.User = "jhf"
		if _, err := m.store.Ask("aaaaaa", task.Question{What: formatted6729a8, For: "crab"}, "jhf"); err != nil {
			t.Fatal(err)
		}
		if _, err := m.store.AnswerQuestion("aaaaaa", 1, formatted6729a8, "crab"); err != nil {
			t.Fatal(err)
		}
		m.refresh("")
		m.width, m.height = w, 60
		m.resize()
		tk := mustSelected(t, m)
		if a := tk.Questions[0].Answer; a == nil || a.Text != formatted6729a8 {
			t.Fatalf("answer stored as %+v, typed %q", a, formatted6729a8)
		}
		m = openTask(t, m, "aaaaaa")
		page := ansi.Strip(m.withUnfolded("questions").detailText(tk))
		page = page[strings.Index(page, "QUESTIONS"):]
		page = page[:strings.Index(page, "HISTORY")] // History draws its own copy
		if strings.Count(page, "• run hug task ls") != 2 {
			t.Errorf("at %d the record does not draw question and answer:\n%s", w, page)
		}
		assertFormatted6729a8(t, "the Questions record", w, page)
	}
}
