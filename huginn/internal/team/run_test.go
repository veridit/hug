package team

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// endsTask is what hug's extension does when the member runs hug task done:
// it leaves the marker at HUG_TEAM_RESTART, then pig ends.
func endsTask(t *testing.T, env []string, task string) {
	t.Helper()
	for _, e := range env {
		if p, ok := strings.CutPrefix(e, "HUG_TEAM_RESTART="); ok {
			os.MkdirAll(filepath.Dir(p), 0o755)
			if err := os.WriteFile(p, []byte(`{"member":"wren","task":"`+task+`","at":"2030-01-02T03:04:05Z"}`+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("the fork has no HUG_TEAM_RESTART: the extension has nowhere to say a task ended")
}

// snn616 check 1: a finished task makes hug team run fork again, from the
// same base, with the next-task start message and not the first task.
func TestRunForksAgainWhenATaskEnds(t *testing.T) {
	r := newRig(t)
	r.c.Task = "abc123"
	calls := 0
	rec := r.c.Exec
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		rec(p, a, d, env)
		calls++
		if calls <= 2 {
			endsTask(t, env, "task"+string(rune('0'+calls)))
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 3 {
		t.Fatalf("%d forks, want 3 (two tasks ended, the third pig quit):\n%v", len(r.exec), r.exec)
	}
	if len(r.builds()) != 1 {
		t.Fatalf("builds %q: the base is built once, the restarts fork the current one", r.builds())
	}
	first, second := strings.Join(r.exec[0], " "), strings.Join(r.exec[1], " ")
	if !strings.Contains(first, "Your task is abc123") {
		t.Fatalf("first fork lost --task: %s", first)
	}
	if strings.Contains(second, "Your task is") || !strings.Contains(second, "take the next one queued for you") || !strings.Contains(second, "stop") {
		t.Fatalf("the restart's start message: %s", second)
	}
	if !strings.Contains(r.out.String(), "wren finished task task1") {
		t.Fatalf("hug did not say why it forks again:\n%s", r.out.String())
	}
	sess := func(a []string) string {
		for i, x := range a {
			if x == "--fork" {
				return a[i+1]
			}
		}
		return ""
	}
	if sess(r.exec[0]) == "" || sess(r.exec[0]) != sess(r.exec[1]) || sess(r.exec[1]) != sess(r.exec[2]) {
		t.Fatalf("the forks are not of one base: %q %q %q", sess(r.exec[0]), sess(r.exec[1]), sess(r.exec[2]))
	}
	if _, err := os.Stat(r.c.MarkerPath()); !os.IsNotExist(err) {
		t.Fatal("the marker was left behind")
	}
}

// A pig that ends with no marker is the person quitting: no second fork.
func TestRunStopsWhenPigEndsWithoutATaskDone(t *testing.T) {
	r := newRig(t)
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 1 {
		t.Fatalf("%d forks, want 1", len(r.exec))
	}
}

// A marker from an earlier run (a crash between marker and restart) is not a
// finished task of this one.
func TestRunIgnoresAStaleMarker(t *testing.T) {
	r := newRig(t)
	endsTask(t, []string{"HUG_TEAM_RESTART=" + r.c.MarkerPath()}, "old000")
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 1 {
		t.Fatalf("%d forks: a stale marker restarted the member", len(r.exec))
	}
}

// A failed base build ends the loop with the build's fix: line, no fork.
func TestRunStopsOnAFailedBuild(t *testing.T) {
	r := newRig(t)
	r.c.Env = append(os.Environ(), "FAKE_PIG_FAIL=1")
	err := r.c.Run("engineer")
	if err == nil || !strings.Contains(err.Error(), "\nfix: ") || len(r.exec) != 0 {
		t.Fatalf("err %v, forks %d", err, len(r.exec))
	}
}

// The whole thing with a real child process: hug team run, a fake pig that
// ends its first two sessions with a task done (the marker) and its third
// without.
func TestMainRunLoopsWithARealChild(t *testing.T) {
	r := newRig(t)
	home := filepath.Dir(r.c.DataDir)
	count := filepath.Join(home, "count")
	script := "#!/bin/sh\necho \"$*\" >> '" + r.log + "'\ncase \"$*\" in *--fork*) ;; *) exit 0;; esac\n" +
		"n=$(cat '" + count + "' 2>/dev/null || echo 0); n=$((n+1)); echo $n > '" + count + "'\n" +
		"[ $n -le 2 ] && { mkdir -p \"$(dirname \"$HUG_TEAM_RESTART\")\"; echo '{\"member\":\"wren\",\"task\":\"t'$n'\",\"at\":\"2030-01-02T03:04:05Z\"}' > \"$HUG_TEAM_RESTART\"; }\nexit 3\n"
	if err := os.WriteFile(r.c.Pig, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HUG_HOME", home)
	for _, g := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init"}} {
		if o, err := exec.Command("git", append([]string{"-C", r.c.Cwd}, g...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", g, o, err)
		}
	}
	var told []string
	old := Tell
	Tell = func(name, dir, text string) error {
		told = append(told, name+"|"+dir+"|"+text)
		return nil
	}
	t.Cleanup(func() { Tell = old })
	var out, errOut bytes.Buffer
	code := Main([]string{"run", "mechanic", "--name", "wren", "--cwd", r.c.Cwd, "--pig", r.c.Pig, "--task", "abc123"}, "v1", &out, &errOut)
	if code != 0 {
		t.Fatalf("exit %d: %s%s", code, out.String(), errOut.String())
	}
	b, _ := os.ReadFile(count)
	if strings.TrimSpace(string(b)) != "3" {
		t.Fatalf("pig forked %q times, want 3\n%s", strings.TrimSpace(string(b)), out.String())
	}
	// g3j22b: the third pig ended without a task done; the real Notify told
	// the coordinator once, as the member, from the member's folder.
	if len(told) != 1 || !strings.HasPrefix(told[0], "wren|"+r.c.Cwd+"|hug team run: wren's session ended") || !strings.Contains(told[0], "\nfix: hug task ls --state doing") {
		t.Fatalf("the coordinator was told %q; want one message as wren from %s", told, r.c.Cwd)
	}
}

// R8 (finch): a marker that is not JSON is no marker: Run stops, no fork.
func TestRunStopsOnAGarbageMarker(t *testing.T) {
	r := newRig(t)
	r.c.Exec = func(p string, args []string, d string, env []string) error {
		r.exec = append(r.exec, append([]string{p, d}, args...))
		os.MkdirAll(filepath.Dir(r.c.MarkerPath()), 0o755)
		return os.WriteFile(r.c.MarkerPath(), []byte("garbage"), 0o644)
	}
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 1 {
		t.Fatalf("forks = %d, want 1 (a garbage marker must not restart)", len(r.exec))
	}
}

// finch, snn616 re-review M1: the run names the board it serves, so a done
// elsewhere leaves no marker; a run that cannot name one refuses to start.
func TestRunGivesThePigItsBoard(t *testing.T) {
	r := newRig(t)
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if e := strings.Join(r.envs[0], "\n"); !strings.Contains(e, "HUG_TEAM_BOARD="+r.c.Board+"\n") && !strings.HasSuffix(e, "HUG_TEAM_BOARD="+r.c.Board) {
		t.Fatalf("the fork's environment lacks HUG_TEAM_BOARD=%s:\n%s", r.c.Board, e)
	}
}

func TestRunRefusesWithoutABoard(t *testing.T) {
	r := newRig(t)
	r.c.Board = ""
	err := r.c.Run("mechanic")
	if err == nil || !strings.Contains(err.Error(), "fix: hug team run mechanic --name wren --cwd") {
		t.Fatalf("Run without a board: %v, want a refusal with a fix line", err)
	}
	if len(r.exec) != 0 {
		t.Fatal("a pig was started without a board")
	}
}

// 1fgspk check 2: a run that fails to start tells the coordinator, with the
// error and its fix line, not only its own pane.
func TestRunTellsTheCoordinatorWhenItCannotStart(t *testing.T) {
	r := newRig(t)
	r.c.Board = filepath.Join(filepath.Dir(r.log), "repo", ".git")
	r.c.Env = append(r.c.Env, "FAKE_PIG_FAIL=1")
	var sent []string
	r.c.Notify = func(text string) error { sent = append(sent, text); return nil }
	err := r.c.Run("mechanic")
	if err == nil {
		t.Fatal("a failed build must fail the run")
	}
	if len(sent) != 1 || !strings.Contains(sent[0], "building the mechanic base failed") || !strings.Contains(sent[0], "fix: run it yourself") || !strings.Contains(sent[0], "wren") {
		t.Fatalf("the coordinator was told %q; want the member, the error and its fix line", sent)
	}
}

// g3j22b check 1: a pig that ends without hug task done (the member quit,
// crashed or was killed) is said to the coordinator, naming the member and
// the task, so nobody has to watch the pane.
func TestRunTellsTheCoordinatorWhenAMemberEndsWithItsTaskOpen(t *testing.T) {
	r := newRig(t)
	r.c.Board = filepath.Join(filepath.Dir(r.log), "repo", ".git")
	r.c.Task = "abc123"
	var sent []string
	r.c.Notify = func(text string) error { sent = append(sent, text); return nil }
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || !strings.Contains(sent[0], "wren") || !strings.Contains(sent[0], "abc123") || !strings.Contains(sent[0], "\nfix: hug task show abc123") {
		t.Fatalf("the coordinator was told %q; want one message naming wren, abc123 and a fix: line", sent)
	}
}

// g3j22b check 2: a task that ends with hug task done (the marker) is not
// news; only the last pig, which ends without a task done, is. Its task is
// the one the member took after the restart, so it is not named.
func TestRunSaysNothingOfATaskDone(t *testing.T) {
	r := newRig(t)
	r.c.Board = filepath.Join(filepath.Dir(r.log), "repo", ".git")
	r.c.Task = "abc123"
	var sent []string
	r.c.Notify = func(text string) error { sent = append(sent, text); return nil }
	calls := 0
	rec := r.c.Exec
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		rec(p, a, d, env)
		calls++
		if calls == 1 {
			endsTask(t, env, "abc123")
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || strings.Contains(sent[0], "abc123") || !strings.Contains(sent[0], "wren") || !strings.Contains(sent[0], "\nfix: hug task ls --state doing") {
		t.Fatalf("the coordinator was told %q; want one message for the second pig, not naming the finished abc123", sent)
	}
}

// mmmpk9 (finch's B9): hug team run started from a folder inside the repository
// gives the pig the board's git dir in HUG_TEAM_BOARD, not the folder it was
// started in: the board of a done is the git dir, so a cwd would never match.
func TestMainRunSetsTheBoardToTheGitDirNotTheCwd(t *testing.T) {
	r := newRig(t)
	t.Setenv("HUG_HOME", t.TempDir())
	t.Setenv("HUG_USER", "crab")
	repo := r.c.Cwd
	for _, g := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init"}} {
		if o, err := exec.Command("git", append([]string{"-C", repo}, g...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", g, o, err)
		}
	}
	boardFile := filepath.Join(filepath.Dir(r.c.DataDir), "board")
	script := "#!/bin/sh\necho \"$*\" >> '" + r.log + "'\ncase \"$*\" in *--fork*) echo \"$HUG_TEAM_BOARD\" > '" + boardFile + "';; esac\nexit 0\n"
	if err := os.WriteFile(r.c.Pig, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(repo, "deep", "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	old := Tell
	Tell = nil
	t.Cleanup(func() { Tell = old })
	var out, errOut bytes.Buffer
	if code := Main([]string{"run", "mechanic", "--name", "wren", "--cwd", sub, "--pig", r.c.Pig}, "v1", &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s%s", code, out.String(), errOut.String())
	}
	b, err := os.ReadFile(boardFile)
	if err != nil {
		t.Fatalf("the pig was not forked: %v\n%s%s", err, out.String(), errOut.String())
	}
	got := strings.TrimSpace(string(b))
	want, _ := filepath.EvalSymlinks(filepath.Join(repo, ".git"))
	have, _ := filepath.EvalSymlinks(got)
	if got == "" || have != want {
		t.Fatalf("HUG_TEAM_BOARD = %q, want the git dir %q (not the cwd %q)", got, want, sub)
	}
}
