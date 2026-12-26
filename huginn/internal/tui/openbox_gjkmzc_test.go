package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// gjkmzc check 1: r and a always show the box you type in, at any window
// size, on a task with a long record (REQUESTS and QUESTIONS folded when no
// box is open): the drawn View holds the box and what was typed, and its
// bottom line.
func gjkmzcBoard(t *testing.T, w, h int) model {
	t.Helper()
	m := stageBoard(t)
	m.opts.User = "jhf"
	for i := 1; i <= 9; i++ {
		text := fmt.Sprintf("Request %d: change the page so that the long record of this task stays readable, and say in the account what was done and why, in a few full lines of text.", i)
		if _, err := m.store.Request("ffffff", text, "jhf"); err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i <= 4; i++ {
		q := fmt.Sprintf("Old question %d: which of the several long options should the page take, and what follows from it for the other sections of the record?", i)
		if _, err := m.store.Ask("ffffff", task.Question{What: q, For: "crab"}, "jhf"); err != nil {
			t.Fatal(err)
		}
		if _, err := m.store.AnswerQuestion("ffffff", i, "Answer "+fmt.Sprint(i)+": the second option, because it keeps the record short and the rest of the page as it is.", "crab"); err != nil {
			t.Fatal(err)
		}
	}
	m.refresh("")
	m.width, m.height = w, h
	m.resize()
	m.setView("list")
	m.clamp()
	m = selectRow(t, m, "ffffff")
	return m
}

func TestRequestBoxIsOnTheScreenWhateverTheSizegjkmzc(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, sz := range [][2]int{{80, 24}, {80, 30}, {100, 30}, {80, 36}} {
		m := gjkmzcBoard(t, sz[0], sz[1])
		m = press(m, "r")
		for _, r := range "typed here" {
			m = press(m, string(r))
		}
		screen := ansi.Strip(m.View())
		for _, want := range []string{"request: typed here", "Enter send"} {
			if !strings.Contains(screen, want) {
				t.Errorf("r at %dx%d: the screen lacks %q:\n%s", sz[0], sz[1], want, screen)
			}
		}
		// The fold comes back when the box closes, as before.
		if !strings.Contains(ansi.Strip(openTask(t, gjkmzcBoard(t, sz[0], sz[1]), "ffffff").detailText(mustSelected(t, m))), "REQUESTS (") {
			t.Errorf("at %dx%d REQUESTS is not folded with no box open: the test's fixture is too short", sz[0], sz[1])
		}
		back := ansi.Strip(press(m, "esc").detailText(mustSelected(t, m)))
		if !strings.Contains(back, "REQUESTS (") || strings.Contains(back, "request: typed") {
			t.Errorf("at %dx%d REQUESTS did not fold again after Esc:\n%s", sz[0], sz[1], back)
		}
	}
}

func TestAnswerBoxIsOnTheScreenWhateverTheSizegjkmzc(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, sz := range [][2]int{{80, 24}, {80, 30}, {100, 30}, {80, 36}} {
		m := gjkmzcBoard(t, sz[0], sz[1])
		if _, err := m.store.Ask("ffffff", task.Question{What: "Which one now?", For: "jhf"}, "crab"); err != nil {
			t.Fatal(err)
		}
		m.refresh("")
		m = selectRow(t, m, "ffffff")
		m = openTask(t, m, "ffffff")
		m = press(m, "a")
		for _, r := range "typed here" {
			m = press(m, string(r))
		}
		screen := ansi.Strip(m.View())
		for _, want := range []string{"answer: typed here", "Enter send"} {
			if !strings.Contains(screen, want) {
				t.Errorf("a at %dx%d: the screen lacks %q:\n%s", sz[0], sz[1], want, screen)
			}
		}
	}
}
