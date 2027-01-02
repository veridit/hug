package cli

import (
	"context"
	"regexp"
	"strings"
	"testing"
)

// 9er4ew: hug task note ID --handover leaves the History line "handover by
// NAME" next to the note; --read-handover leaves "handover read by NAME" and
// no note.
func TestNoteHandoverLeavesItsHistoryLineAndReadHandoverLeavesItsOwn(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Handed over")
	execute(t, a, "note", id, "--handover", "state: X; next: Y", "--as", "crab")
	f := taskFile(t, a, id)
	if !regexp.MustCompile(`\n- \d{4}-\d\d-\d\dT\d\d:\d\dZ handover by crab\n`).MatchString(f) || !strings.Contains(f, "\nhandover: state: X; next: Y\n") {
		t.Fatalf("after --handover:\n%s", f)
	}
	notes := notesOf(t, a, id)
	execute(t, a, "note", id, "--read-handover", "--as", "wren")
	f = taskFile(t, a, id)
	if !regexp.MustCompile(`\n- \d{4}-\d\d-\d\dT\d\d:\d\dZ handover read by wren\n`).MatchString(f) {
		t.Fatalf("after --read-handover:\n%s", f)
	}
	if got := notesOf(t, a, id); got != notes {
		t.Errorf("--read-handover changed the notes:\n%s\nwas:\n%s", got, notes)
	}
}

// crab's review: both flags with no task panicked (f.args[0] before the count).
func TestNoteHandoverFlagsRefuseBadArgumentsWithoutPanicking(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Args")
	before := taskFile(t, a, id)
	for _, args := range [][]string{
		{"note", "--handover", "x", "--read-handover"},
		{"note", id, "--handover", "x", "--read-handover"},
		{"note", "--read-handover"},
		{"note", id, "extra", "--read-handover"},
		{"note", "zzzzzz", "--read-handover"},
		{"note", "--handover", "x"},
	} {
		if _, e := a.Execute(context.Background(), args); e == nil {
			t.Errorf("%v: no error", args)
		}
	}
	if got := taskFile(t, a, id); got != before {
		t.Errorf("a refused note changed the task:\n%s", got)
	}
}
