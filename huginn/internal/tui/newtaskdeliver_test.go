package tui

import "testing"

// zgvvbz: a task the reader makes with N goes to the coordinator through
// Options.Deliver, once, as kind "new task", written by the reader.
func TestNewTaskInTUIDelivers(t *testing.T) {
	t.Parallel()
	m := fixture(t)
	m.opts.User = "jhf"
	var calls []string
	m.opts.Deliver = func(id, kind, by string) (string, error) {
		calls = append(calls, kind+" "+by)
		return "pending, delivered to crab (s1)", nil
	}
	m = press(m, "N", "Made in the TUI", "enter", "enter")
	nt, ok := titled(m, "Made in the TUI")
	if !ok {
		t.Fatal("N did not create the task")
	}
	if len(calls) != 1 || calls[0] != "new task jhf" {
		t.Fatalf("N delivered %q, want [new task jhf]", calls)
	}
	if nt.NewTask == nil || nt.NewTask.By != "jhf" {
		t.Fatalf("the new task has no new-task item by jhf: %+v", nt.NewTask)
	}
}
