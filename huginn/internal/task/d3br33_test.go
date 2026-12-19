package task

import (
	"strings"
	"testing"
)

// d3br33: New with a Parent writes the parent in the same write as the task,
// and refuses a parent that is itself a child, before anything is written.
func TestNewWithParent(t *testing.T) {
	s := &Store{Root: t.TempDir()}
	mk := func(o NewOptions) (Result, error) {
		o.Goal, o.Acceptance = "g", []string{"a"}
		return s.New(o)
	}
	epic, err := mk(NewOptions{Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	kid, err := mk(NewOptions{Title: "Kid", Parent: epic.Task.ID})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(kid.Task.ID)
	if err != nil || got.Task.Parent != epic.Task.ID {
		t.Fatalf("parent %q (%v), want %s", got.Task.Parent, err, epic.Task.ID)
	}
	before, _ := s.Tasks()
	_, err = mk(NewOptions{Title: "Grandkid", Parent: kid.Task.ID})
	if err == nil || !strings.Contains(err.Error(), "already has parent") {
		t.Fatalf("a child as parent: %v", err)
	}
	after, _ := s.Tasks()
	if len(after) != len(before) {
		t.Fatalf("a refused parent still wrote a task: %d -> %d", len(before), len(after))
	}
}
