package tui

import (
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// After "f", a field can be shortened: "f l " lists the tags (groups
// are tags since 0r39a5) and
// "f s todo" filters by status (2026-11-16: "f g " said "No completions").
func TestPaletteShortFieldAfterFilter(t *testing.T) {
	t.Parallel()
	s := &task.Store{Root: t.TempDir()}
	if _, err := s.New(task.NewOptions{Title: "One", Goal: "g", Type: "spike", Acceptance: []string{"a"}, Labels: []string{"ops"}}); err != nil {
		t.Fatal(err)
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 100, 30
	m = press(m, ":", "f l ")
	cs := m.completions()
	if len(cs) == 0 {
		t.Fatal("f l + space: no completions")
	}
	for _, c := range cs {
		if !strings.HasPrefix(c.value, "filter tag ") {
			t.Fatalf("f l + space offered %q, want only tags", c.value)
		}
	}
	for short, field := range map[string]string{"s": "state", "t": "type", "p": "priority", "l": "tag", "e": "epic", "a": "assignee"} {
		if got := expandField(short); got != field {
			t.Fatalf("expandField(%q) = %q, want %q", short, got, field)
		}
	}
	if got := expandField("zz"); got != "zz" {
		t.Fatalf("an unknown name must stay as typed, got %q", got)
	}
	m = press(newModel(s, Options{User: "tester"}), ":", "f t spike", "enter")
	if m.prompt != "" || m.filter.Type != "spike" {
		t.Fatalf("f t spike did not filter: prompt=%q type=%q message=%q", m.prompt, m.filter.Type, m.message)
	}
}
