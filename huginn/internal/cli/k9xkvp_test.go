package cli

import (
	"strings"
	"testing"
)

// k9xkvp: hug task note ID - keeps the text from stdin, as answer ID - does.
func TestNoteDashKeepsStdinVerbatim(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Notes")
	text := "first `line` $(x)\n\n  second \"line\" 'q'\nthird"
	a.In = strings.NewReader(text + "\n")
	execute(t, a, "note", id, "-")
	got := notesOf(t, a, id)
	if !strings.Contains(got, "first `line` $(x)") || !strings.Contains(got, "  second \"line\" 'q'") || !strings.Contains(got, "third") {
		t.Errorf("the note lost its text:\n%s", got)
	}
	if strings.Contains(got, "\n- ") && !strings.Contains(got, "first") {
		t.Errorf("the note is a bare dash:\n%s", got)
	}
}

func TestNoteDashWithEmptyStdinIsRefusedAndWritesNothing(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Notes")
	before := taskFile(t, a, id)
	a.In = strings.NewReader(" \n")
	code, out := runText(a, "note", id, "-")
	if code == 0 || !strings.Contains(out, "fix: ") {
		t.Errorf("exit %d, want a refusal with a fix line:\n%s", code, out)
	}
	if after := taskFile(t, a, id); after != before {
		t.Errorf("a refused note changed the task:\n%s", after)
	}
}

// k9xkvp 3: wait ID - reads what it waits on from stdin; it was saved as a
// bare dash. (ask and answer read it already; check, request and resolve
// too.)
func TestWaitDashReadsStdin(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Waits")
	execute(t, a, "take", id, "--as", "sheep", "--model", "m")
	a.In = strings.NewReader("CI run 123\nof the release\n")
	execute(t, a, "wait", id, "-", "--as", "sheep")
	f := taskFile(t, a, id)
	if !strings.Contains(f, "CI run 123") || strings.Contains(f, `waiting_on: "-"`) {
		t.Errorf("wait saved the dash:\n%s", f)
	}
}
