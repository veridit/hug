package cli

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/touch"
)

func touchesOf(t *testing.T, home string) []touch.Touch {
	t.Helper()
	got, err := touch.Read(filepath.Join(home, "data"), time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// g7db6z: take, check, note and done each write one touch (hug's own say,
// from the reply); a refused command, and a read, write none.
func TestEachSuccessfulWritingCommandWritesOneTouch(t *testing.T) {
	t.Parallel()
	a := app(t)
	home := filepath.Join(t.TempDir(), "hug")
	a.Env["HUG_HOME"] = home
	a.Env["PI_SESSION_ID"] = "sess-1"
	a.Env["PI_SESSION_FILE"] = "/s/sess-1.jsonl"
	execute(t, a, "init")
	id := newTicket(t, a, "Touched")
	base := len(touchesOf(t, home)) // new is a writing command too

	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	execute(t, a, "note", id, "evidence")
	if _, e := a.Execute(context.Background(), []string{"done", id}); e == nil {
		t.Fatal("done went through with an open check")
	}
	execute(t, a, "check", id, "1")
	execute(t, a, "done", id)
	// reads and a refused command: none
	execute(t, a, "show", id)
	execute(t, a, "ls")
	if _, e := a.Execute(context.Background(), []string{"take", "zzzzzz", "--model", "m"}); e == nil {
		t.Fatal("take of a missing task went through")
	}

	got := touchesOf(t, home)[base:]
	var cmds []string
	for _, x := range got {
		if x.Task != id {
			t.Errorf("touch for %q, want %s", x.Task, id)
		}
		cmds = append(cmds, x.Cmd)
	}
	if want := []string{"take", "note", "check", "done"}; len(cmds) < 4 || cmds[0] != want[0] || cmds[1] != want[1] || cmds[2] != want[2] || cmds[len(cmds)-1] != want[3] {
		t.Fatalf("touches %v, want take note check ... done", cmds)
	}
	last := got[len(got)-1]
	if last.Member != "tester" || last.Session != "sess-1" || last.SessionFile != "/s/sess-1.jsonl" || last.Folder == "" || last.Board == "" {
		t.Fatalf("touch fields: %+v", last)
	}
}

// A take of the task the member already holds changes nothing: no touch.
func TestACommandThatChangedNothingWritesNoTouch(t *testing.T) {
	t.Parallel()
	a := app(t)
	home := filepath.Join(t.TempDir(), "hug")
	a.Env["HUG_HOME"] = home
	execute(t, a, "init")
	id := newTicket(t, a, "Twice")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	n := len(touchesOf(t, home))
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
	if got := len(touchesOf(t, home)); got != n {
		t.Fatalf("a repeated take wrote %d touches", got-n)
	}
}

// Outside a team there is no member and no session: they are empty, not guessed.
func TestTouchLeavesWhatIsUnknownEmpty(t *testing.T) {
	t.Parallel()
	a := app(t)
	home := filepath.Join(t.TempDir(), "hug")
	a.Env["HUG_HOME"] = home
	a.Env["HUG_USER"] = ""
	execute(t, a, "init")
	id := newTicket(t, a, "Anon")
	execute(t, a, "take", id, "--model", "m")
	for _, x := range touchesOf(t, home) {
		if x.Session != "" || x.SessionFile != "" {
			t.Fatalf("session guessed: %+v", x)
		}
	}
}

// A data folder hug cannot write never fails the command.
func TestAnUnwritableTouchFolderDoesNotFailTheCommand(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.Env["HUG_HOME"] = "/dev/null/no"
	execute(t, a, "init")
	id := newTicket(t, a, "Quiet")
	execute(t, a, "take", id, "--as", "tester", "--model", "m")
}
