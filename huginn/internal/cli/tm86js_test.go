package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/piginbox"
)

// handoverApp is a member under hug team run on a fresh board, with a task it
// took, and the marker file the run would watch.
func handoverApp(t *testing.T) (a *App, id, marker string) {
	t.Helper()
	a = app(t)
	marker = filepath.Join(t.TempDir(), "restart", "tester.json")
	execute(t, a, "init")
	a.Env[piginbox.RestartEnv] = marker
	a.Env[piginbox.BoardEnv] = boardOf(t, a)
	id = newTicket(t, a, "Handed over")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	return a, id, marker
}

func guideOf(r Reply) string {
	g, _ := r["guide"].([]string)
	return strings.Join(g, "\n")
}

// tm86js (1): hug task note ID --handover under hug team run writes the note
// and leaves the restart marker with the task and the handover flag.
func TestHandoverNoteLeavesTheRestartMarker(t *testing.T) {
	t.Parallel()
	a, id, marker := handoverApp(t)
	execute(t, a, "note", id, "--handover", "state: tests red; next: the fix; files in /tmp/x")
	r, ok := piginbox.TakeRestart(marker)
	if !ok || r.Task != id || r.Member != "tester" || !r.Handover {
		t.Fatalf("marker after a handover note: %+v %v, want member tester, task %s, handover", r, ok, id)
	}
	d, e := openDoc(t, a, id)
	if e != nil || !strings.Contains(d, "handover: state: tests red; next: the fix; files in /tmp/x") {
		t.Fatalf("the note is not kept as a handover note (%v):\n%s", e, d)
	}
	if tk := stateOf(t, a, id); tk.State != "doing" {
		t.Fatalf("state %s: a handover leaves the task doing", tk.State)
	}
}

// openDoc is the task's Notes text.
func openDoc(t *testing.T, a *App, id string) (string, error) {
	t.Helper()
	s, e := a.open(context.Background())
	if e != nil {
		return "", e
	}
	defer s.c.Close()
	d, e := s.s.Get(id)
	if e != nil {
		return "", e
	}
	return d.SectionText("Notes"), nil
}

// A plain note leaves nothing, whatever it says (the signal is the flag).
func TestPlainNoteLeavesNoMarker(t *testing.T) {
	t.Parallel()
	a, id, marker := handoverApp(t)
	execute(t, a, "note", id, "all quiet")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a plain note left the restart marker")
	}
	if g := guideOf(execute(t, a, "note", id, "all quiet")); strings.Contains(g, "--handover") {
		t.Fatalf("a note without the word handover got the hint: %s", g)
	}
}

// tm86js (6): a plain note with the word handover says what ends the session.
func TestPlainNoteWithTheWordHandoverSaysTheFlag(t *testing.T) {
	t.Parallel()
	a, id, marker := handoverApp(t)
	for _, text := range []string{"handover: tests red", "this is my Handover to the next session"} {
		g := guideOf(execute(t, a, "note", id, text))
		want := `next: hug task note ` + id + ` --handover "..." ends this session and starts a fresh one`
		if !strings.Contains(g, want) {
			t.Fatalf("note %q: guide %q lacks %q", text, g, want)
		}
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a plain note left the restart marker")
	}
	// A board named but no marker file: not under hug team run, no line.
	c := app(t)
	c.Env[piginbox.RestartEnv] = "" // not the process's: this test may run inside a hug team run
	execute(t, c, "init")
	c.Env[piginbox.BoardEnv] = boardOf(t, c)
	id3 := newTicket(t, c, "Board only")
	execute(t, c, "take", id3, "--as", "tester", "--model", "m")
	if g := guideOf(execute(t, c, "note", id3, "handover: x")); strings.Contains(g, "--handover") {
		t.Fatalf("a note with no HUG_TEAM_RESTART got the hint: %s", g)
	}
	// Outside hug team run nothing starts a session, so no line either.
	b := app(t)
	b.Env[piginbox.RestartEnv], b.Env[piginbox.BoardEnv] = "", ""
	execute(t, b, "init")
	id2 := newTicket(t, b, "Plain")
	execute(t, b, "take", id2, "--as", "tester", "--model", "m")
	if g := guideOf(execute(t, b, "note", id2, "handover: x")); strings.Contains(g, "--handover") {
		t.Fatalf("a note outside hug team run got the hint: %s", g)
	}
}

// tm86js (1): outside hug team run it is a plain note.
func TestHandoverNoteWithoutRunIsAPlainNote(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.Env[piginbox.RestartEnv], a.Env[piginbox.BoardEnv] = "", ""
	execute(t, a, "init")
	id := newTicket(t, a, "Plain")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	execute(t, a, "note", id, "--handover", "state: x")
	if d, _ := openDoc(t, a, id); !strings.Contains(d, "handover: state: x") {
		t.Fatalf("the note is not kept:\n%s", d)
	}
}

// tm86js (2): a task in review has nothing for a fresh session to do: no
// marker, the note is kept, one line says why the session stays.
func TestHandoverNoteInReviewLeavesNoMarker(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	marker := filepath.Join(t.TempDir(), "restart", "tester.json")
	a.Env[piginbox.RestartEnv] = marker
	a.Env[piginbox.BoardEnv] = boardOf(t, a)
	id := newTicket(t, a, "In review")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	execute(t, a, "check", id, "1", "evidence: it holds")
	if tk := stateOf(t, a, id); tk.State != "doing" || tk.Stage != "review" {
		t.Fatalf("after the last tick: %s/%s, want doing/review", tk.State, tk.Stage)
	}
	r := execute(t, a, "note", id, "--handover", "state: waiting for review")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a handover in review left the restart marker")
	}
	if d, _ := openDoc(t, a, id); !strings.Contains(d, "handover: state: waiting for review") {
		t.Fatalf("the note is not kept:\n%s", d)
	}
	if g := guideOf(r); !strings.Contains(g, "this session stays") || !strings.Contains(g, "review") {
		t.Fatalf("no line says why the session stays: %q", g)
	}
}

// tm86js (2): only the member's own task: a handover note on someone else's
// leaves nothing.
func TestHandoverNoteOnAnotherMembersTaskLeavesNoMarker(t *testing.T) {
	t.Parallel()
	a, id, marker := handoverApp(t)
	a.Env["HUG_USER"] = "other"
	execute(t, a, "note", id, "--handover", "state: not mine")
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a handover on another member's task left the marker")
	}
}

// done still leaves its marker without the flag.
func TestDoneMarkerHasNoHandoverFlag(t *testing.T) {
	t.Parallel()
	a, id, marker := handoverApp(t)
	execute(t, a, "check", id, "1")
	execute(t, a, "done", id)
	if r, ok := piginbox.TakeRestart(marker); !ok || r.Handover || r.Task != id {
		t.Fatalf("marker after done: %+v %v, want task %s and no handover flag", r, ok, id)
	}
}

// A handover with no text is refused, with a fix that works.
func TestHandoverNoteNeedsText(t *testing.T) {
	t.Parallel()
	a, id, marker := handoverApp(t)
	_, e := a.Execute(context.Background(), []string{"note", id, "--handover", "  "})
	if e == nil {
		t.Fatal("an empty handover was accepted")
	}
	if _, p, fix := ErrorDetails(e); !strings.Contains(p, "needs its text") || !strings.Contains(fix, "hug task note "+id+" --handover") {
		t.Fatalf("refusal %q fix %q", p, fix)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a refused handover left the marker")
	}
}
