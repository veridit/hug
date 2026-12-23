package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// k954pk (jhf's cv7nwz screenshot): a question whose text is its check's
// text shows once on the task page, the asker line under it; a question
// that says something else still shows under its check, text and asker.
func TestQuestionRepeatingItsCheckShowsOnce(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	m.opts.User = "jhf"
	// aaaaaa's checks read "a" (ticked) and "b"; "c" is added, open.
	if _, err := m.store.Ask("aaaaaa", task.Question{What: "b", For: "jhf", Check: 2}, "nautilus"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.SetText("aaaaaa", nil, []string{"c"}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.Ask("aaaaaa", task.Question{What: "is c still right?", For: "jhf", Check: 3}, "nautilus"); err != nil {
		t.Fatal(err)
	}
	m.refresh("")
	m.width, m.height = 100, 40
	m.resize()
	m = openTask(t, m, "aaaaaa")
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	at := func(prefix string) int {
		for i, l := range lines {
			if strings.HasPrefix(strings.TrimLeft(l, " >·"), prefix) {
				return i
			}
		}
		t.Fatalf("no line starts %q:\n%s", prefix, strings.Join(lines, "\n"))
		return -1
	}
	two := at("? ☐ 2. b")
	if next := strings.TrimSpace(lines[two+1]); !strings.HasPrefix(next, "└ ") {
		t.Fatalf("under check 2 (asked with its own text) comes %q, want the asker line └ ...:\n%s", next, strings.Join(lines, "\n"))
	}
	one := at("? ☐ 3. c")
	if next := strings.TrimSpace(lines[one+1]); next != "is c still right?" {
		t.Fatalf("under check 3 comes %q, want its different question text", next)
	}
	if next := strings.TrimSpace(lines[one+2]); !strings.HasPrefix(next, "└ ") {
		t.Fatalf("under check 3's question comes %q, want the asker line", next)
	}
	goldenFile(t, "testdata/k954pk/page.txt", strings.Join(lines, "\n")+"\n")
}
