package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/internal/gitquiet"
	"github.com/veridit/hug/internal/homeguard"
)

// The test binary doubles as $VISUAL for hug task edit: a shell script with
// a #!/bin/sh line cannot be started on Windows ("%1 is not a valid Win32
// application", 4emme8), and perl and sh are not on every PATH there.
const (
	editFrom = "HUG_TEST_EDIT_FROM"
	editTo   = "HUG_TEST_EDIT_TO"
	// editLog names a file the fake editor writes once it has changed the file.
	editLog = "HUG_TEST_EDIT_LOG"
	// editHold makes the fake editor keep the file as it opened it (m31gkd),
	// say "opened" on stdout, wait for a line on stdin, then save that copy
	// with its change: the file on disk meanwhile is overwritten, as a real
	// editor does.
	editHold = "HUG_TEST_EDIT_HOLD"
)

func TestMain(m *testing.M) {
	os.Setenv("TZ", "UTC") // stamps on the board are UTC; a test that needs a zone sets its own (ss51aj)
	if len(os.Args) == 4 && os.Args[3] == SyncChildArg {
		runSyncChild() // a background pass spawned by sync_test.go
	}
	if from, ok := os.LookupEnv(editFrom); ok && len(os.Args) > 1 {
		if os.Getenv(editHold) != "" {
			os.Exit(heldEdit(os.Args[len(os.Args)-1], from, os.Getenv(editTo)))
		}
		code := fakeEdit(os.Args[len(os.Args)-1], from, os.Getenv(editTo))
		if log := os.Getenv(editLog); log != "" && code == 0 {
			// After the change, so a test can tell the editor has run.
			_ = os.WriteFile(log, []byte("ran\n"), 0o644)
		}
		os.Exit(code)
	}
	gitquiet.Setenv()
	// A member's HUG_TEAM_ROLE, HUG_MODEL and HUG_EFFORT (33320s) must not reach
	// the gate or take through the real git and sh these tests start (3vdxk7).
	// A test that wants them sets them itself.
	for _, k := range harnessVars {
		os.Unsetenv(k)
	}
	// A member under hug team run has HUG_TEAM_RESTART and HUG_USER in its
	// environment and may run these tests (finch, snn616 re-review M1): no
	// test may leave its restart marker. The process environment names a
	// marker in a temp folder and a board no test repository is; the run
	// fails at the end when anything is there.
	guard, _ := os.MkdirTemp("", "hug-restart-guard")
	marker := filepath.Join(guard, "marker.json")
	os.Setenv("HUG_TEAM_RESTART", marker)
	os.Setenv("HUG_TEAM_BOARD", filepath.Join(guard, "no-board"))
	// No test reaches this machine's real harness configs (ynh84t).
	code := homeguard.Run(m)
	if _, err := os.Stat(marker); err == nil && code == 0 {
		fmt.Fprintln(os.Stderr, "FAIL: a test left the restart marker "+marker+" (a done must leave it only on the run's board)\nfix: clear HUG_TEAM_RESTART in that test or set a.Env[piginbox.BoardEnv] to its own board")
		code = 1
	}
	os.RemoveAll(guard)
	if repoTemplateDir != "" {
		os.RemoveAll(repoTemplateDir)
	}
	os.Exit(code)
}

// 0n4rnx: a fixture commit and a push to a fixture remote start no
// `git maintenance run --auto`. Without gitquiet.Setenv (the environment
// for the commits, the template config for the bare remote), git 2.54
// started one per commit and one per receive-pack.
func TestFixtureGitStartsNoMaintenance(t *testing.T) {
	t.Parallel()
	a := app(t)
	bare := filepath.Join(t.TempDir(), "remote.git")
	git(t, a.Cwd, "init", "--bare", "-b", "main", bare)
	gitquiet.Remote(t, bare)
	git(t, a.Cwd, "remote", "add", "origin", bare)
	trace := filepath.Join(t.TempDir(), "trace2")
	for _, args := range [][]string{{"commit", "--allow-empty", "-m", "x"}, {"push", "-q", "origin", "main"}} {
		c := exec.Command("git", append([]string{"-C", a.Cwd}, args...)...)
		c.Env = append(os.Environ(), "GIT_TRACE2_EVENT="+trace)
		if out, e := c.CombinedOutput(); e != nil {
			t.Fatalf("git %v: %v\n%s", args, e, out)
		}
	}
	b, e := os.ReadFile(trace)
	if e != nil {
		t.Fatal(e)
	}
	if n := bytes.Count(b, []byte(`"maintenance","run"`)); n != 0 {
		t.Errorf("fixture commit and push started git maintenance %d times, want 0", n)
	}
}

// fakeEdit replaces the first from with to in path, as the editor would.
func fakeEdit(path, from, to string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if from != "" && !strings.Contains(string(b), from) {
		fmt.Fprintf(os.Stderr, "fake editor: %q not in %s\n", from, path)
		return 1
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(b), from, to, 1)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// useEditor makes hug task edit replace the first from with to in the task
// file; from "" leaves the file as it is.
func useEditor(t *testing.T, a *App, from, to string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(exe, " \t") {
		t.Fatalf("test binary path %q has a space; editor.Command splits $VISUAL on spaces", exe)
	}
	// a's environment, passed to the editor it starts: the process's stays
	// as it is, so this test can run in parallel with others (0sbvnq).
	a.Env["VISUAL"], a.Env[editFrom], a.Env[editTo] = exe, from, to
}

// fileEdit is what hug task edit did before drafts (ayvw9p): the task file
// with the first from replaced by to (from "" leaves it), run through the
// guard and committed, as an editor closing on the board's own file. hug
// task edit no longer does this; the guard stays for a file changed by hand
// (its safety net), so the tests of the guard and the tests that need a task
// file in an odd shape come here. code is 0 or 1, out the refusal.
func fileEdit(t *testing.T, a *App, id, from, to string) (code int, out string) {
	t.Helper()
	ctx := context.Background()
	s, err := a.openBoard(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.c.Close()
	s.s.Actor = a.actor(flags{}) // as the command line sets it
	d, err := s.s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.r.Dir, d.Task.Path)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	a.beforeEdit(s, d.Task)
	edited := original
	if from != "" {
		edited = []byte(strings.Replace(string(original), from, to, 1))
		if bytes.Equal(edited, original) {
			t.Fatalf("%q is not in %s", from, path)
		}
	}
	if err := os.WriteFile(path, edited, 0o644); err != nil {
		t.Fatal(err)
	}
	release := s.turn()
	defer release()
	e := a.afterEdit(ctx, s, d.Task, original)
	if e == nil {
		e = s.commit("hug task edit " + id)
	}
	if e != nil {
		return 1, e.Error() + "\nnothing committed"
	}
	return 0, ""
}

// mustFileEdit is fileEdit for a fixture: a refusal fails the test.
func mustFileEdit(t *testing.T, a *App, id, from, to string) {
	t.Helper()
	if code, out := fileEdit(t, a, id, from, to); code != 0 {
		t.Fatalf("file edit of %s: %s", id, out)
	}
}
