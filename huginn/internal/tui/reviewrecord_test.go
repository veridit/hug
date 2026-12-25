package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 33yvtg: a review answered with a in hug tui is a person's review: the
// record names the person, model human, and a context apart from the work.
func TestReviewAnsweredInTheTUIIsRecordedAsAPerson(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	m.opts.User = "carol"
	m.width, m.height = 100, 30
	if _, e := m.store.Review("bbbbbb", "carol", ""); e != nil {
		t.Fatal(e)
	}
	m.refresh("")
	m.setView("list")
	m = press(m, "#", "bbbbbb", "enter")
	m = press(m, "a")
	if m.prompt != answerPrompt {
		t.Fatalf("a did not open the answer: prompt %q message %q", m.prompt, m.message)
	}
	for _, r := range "APPROVE abc1234def" {
		m = press(m, string(r))
	}
	m = press(m, "enter")
	var path string
	for _, x := range m.all {
		if x.ID == "bbbbbb" {
			path = x.Path
		}
	}
	b, _ := os.ReadFile(filepath.Join(m.store.Root, path))
	if !strings.Contains(string(b), ": approve abc1234def, findings unknown, model human, session person:carol, context separate\n") {
		t.Fatalf("no person's review record (message %q):\n%s", m.message, b)
	}
}
