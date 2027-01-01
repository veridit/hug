package run

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/cli"
	"github.com/veridit/hug/huginn/internal/team"
)

// h31csj: the hooks hug team run uses, on a real board in a scratch repo:
// CIWaits finds the member's waiting task and its run, CIWake ends the wait
// (the task is active again). Home and data are scratch; the message that
// follows the wake is the msg package's (TestSendAsCINamesCIAndReachesTheMember).
func TestTeamCIHooksFindAndWakeAWaitingTask(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("HUG_HOME", home+"/hug")
	// CI has no git identity: hug task's commits need one.
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "T")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "t@example.invalid")
	}
	dir := t.TempDir()
	for _, g := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init"}} {
		if o, err := exec.Command("git", append([]string{"-C", dir}, g...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", g, o, err)
		}
	}
	var out bytes.Buffer
	do := func(args ...string) string {
		out.Reset()
		a := &cli.App{Cwd: dir, Out: &out, Err: &out, Env: map[string]string{"HUG_USER": "wren", "HUG_MODEL": "m"}}
		if code := a.Run(context.Background(), args); code != 0 {
			t.Fatalf("hug task %v: exit %d\n%s", args, code, out.String())
		}
		return out.String()
	}
	do("init")
	o := do("new", "Wait", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--json")
	i := strings.Index(o, `"id":"`)
	if i < 0 {
		t.Fatalf("no id in %s", o)
	}
	id := o[i+6 : i+12]
	do("take", id, "--as", "wren", "--model", "m")
	if w, _ := team.CIWaits("wren", dir); len(w) != 0 {
		t.Fatalf("an active task has CI waits: %v", w)
	}
	do("wait", id, "--ci", "777", "--as", "wren")
	w, err := team.CIWaits("wren", dir)
	if err != nil || len(w) != 1 || w[0].Task != id || w[0].Run != "777" {
		t.Fatalf("CIWaits = %v, %v; want %s on run 777", w, err, id)
	}
	if o, _ := team.CIWaits("other", dir); len(o) != 0 {
		t.Fatalf("another member sees wren's wait: %v", o)
	}
	team.CIWake("wren", dir, w[0], "hug: CI run 777 finished") // the message may fail without a session; the wait must end
	if got := do("show", id); !strings.Contains(got, "stage: active") {
		t.Fatalf("after the wake:\n%s", got)
	}
	if w, _ := team.CIWaits("wren", dir); len(w) != 0 {
		t.Fatalf("the wait is still found after the wake: %v", w)
	}
}

// ciBoard is a scratch repo with a hug board; do runs hug task as wren.
func ciBoard(t *testing.T) (dir string, do func(args ...string) string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("HUG_HOME", home+"/hug")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "T")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "t@example.invalid")
	}
	dir = t.TempDir()
	for _, g := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init"}} {
		if o, err := exec.Command("git", append([]string{"-C", dir}, g...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", g, o, err)
		}
	}
	var out bytes.Buffer
	do = func(args ...string) string {
		out.Reset()
		a := &cli.App{Cwd: dir, Out: &out, Err: &out, Env: map[string]string{"HUG_USER": "wren", "HUG_MODEL": "m"}}
		if code := a.Run(context.Background(), args); code != 0 {
			t.Fatalf("hug task %v: exit %d\n%s", args, code, out.String())
		}
		return out.String()
	}
	do("init")
	return dir, do
}

func ciTask(t *testing.T, do func(args ...string) string) string {
	t.Helper()
	o := do("new", "Wait", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--json")
	i := strings.Index(o, `"id":"`)
	if i < 0 {
		t.Fatalf("no id in %s", o)
	}
	id := o[i+6 : i+12]
	do("take", id, "--as", "wren", "--model", "m")
	return id
}

func ciRuns(dir string) string {
	w, _ := team.CIWaits("wren", dir)
	var runs []string
	for _, x := range w {
		runs = append(runs, x.Run)
	}
	return strings.Join(runs, ",")
}

// 1qy8cq: two --ci waits on one task. The wake of run 1 ends only run 1's
// wait: the task stays waiting on run 2 (its stage is waiting between the
// wakes), and the wake of run 2 then resumes it. The wake does not depend
// on resume succeeding: a run whose task is already active is woken as well.
func TestTeamCIWakeResolvesOnlyItsOwnRun(t *testing.T) {
	dir, do := ciBoard(t)
	id := ciTask(t, do)
	do("wait", id, "--ci", "111", "--as", "wren")
	do("wait", id, "--ci", "222", "--as", "wren")
	if got := ciRuns(dir); got != "111,222" {
		t.Fatalf("waits found = %q, want 111,222", got)
	}
	w, _ := team.CIWaits("wren", dir)
	team.CIWake("wren", dir, w[0], "hug: CI run 111 finished") // the message may fail without a session
	if got := do("show", id); !strings.Contains(got, "stage: waiting") {
		t.Fatalf("run 111 ended and run 222 has not: the task must stay waiting:\n%s", got)
	}
	if got := ciRuns(dir); got != "222" {
		t.Fatalf("after the wake of run 111 the waits found = %q, want 222 alone", got)
	}
	team.CIWake("wren", dir, w[1], "hug: CI run 222 finished")
	if got := do("show", id); !strings.Contains(got, "stage: active") {
		t.Fatalf("every recorded run has ended: the task must be active:\n%s", got)
	}
	if got := ciRuns(dir); got != "" {
		t.Fatalf("waits found after both wakes = %q, want none", got)
	}

	// The member records a second wait after the first wake (lion's case):
	// run 111's line must not come back, and a wake on an active task works.
	do("wait", id, "--ci", "333", "--as", "wren")
	do("resume", id)
	err := team.CIWake("wren", dir, team.CIWait{Task: id, Run: "333"}, "hug: CI run 333 finished")
	if err != nil && (strings.Contains(err.Error(), "resume") || strings.Contains(err.Error(), "not-allowed")) {
		t.Fatalf("the wake of a run whose task is already active failed on the board: %v", err)
	}
}

// tyc8f8 check 2: a task given back while it waited on a CI run (todo, the
// condition still in Depends on) is found by the watcher and its wait ends as
// on a doing one: the condition goes, the task stays todo.
func TestTeamCIHooksEndTheWaitOfAGivenBackTodoTask(t *testing.T) {
	dir, do := ciBoard(t)
	id := ciTask(t, do)
	do("wait", id, "--ci", "888", "--as", "wren")
	do("set", id, "--state", "todo")
	w, err := team.CIWaits("wren", dir)
	if err != nil || len(w) != 1 || w[0].Task != id || w[0].Run != "888" {
		t.Fatalf("CIWaits = %v, %v; want the todo task %s on run 888", w, err, id)
	}
	if o, _ := team.CIWaits("other", dir); len(o) != 0 {
		t.Fatalf("another member sees wren's given-back wait: %v", o)
	}
	team.CIWake("wren", dir, w[0], "hug: CI run 888 finished")
	got := do("show", id)
	if strings.Contains(got, "ci run 888 finished") || !strings.Contains(got, "todo") {
		t.Fatalf("after the wake the condition stays or the task left todo:\n%s", got)
	}
	if w, _ := team.CIWaits("wren", dir); len(w) != 0 {
		t.Fatalf("the wait is still found after the wake: %v", w)
	}
}

// sent replaces ciSend for the test and gives what the member was told.
func sent(t *testing.T) *[]string {
	t.Helper()
	var got []string
	old := ciSend
	ciSend = func(dir, name, text string) error { got = append(got, name+"|"+text); return nil }
	t.Cleanup(func() { ciSend = old })
	return &got
}

// e3x9kp check 1: A is parked on a CI run and B is active (the member took it
// as it should). The run ends: the wake does not fail, the member gets one
// message that names the task, the run and the result and says what to do,
// B stays active, and A's wait is over.
func TestTeamCIWakeOfAParkedTaskWhileTheMemberIsOnAnotherTask(t *testing.T) {
	dir, do := ciBoard(t)
	a := ciTask(t, do)
	do("wait", a, "--ci", "555", "--as", "wren")
	b := ciTask(t, do)
	told := sent(t)
	w, _ := team.CIWaits("wren", dir)
	if len(w) != 1 || w[0].Task != a {
		t.Fatalf("CIWaits = %v, want %s on run 555", w, a)
	}
	text := "hug: CI run 555 finished (completed: failure on 1a2b3c4d5); your wait on it is over. Task " + a + ": hug task show " + a
	if err := team.CIWake("wren", dir, w[0], text); err != nil {
		t.Fatalf("the wake failed though the member is on %s: %v", b, err)
	}
	if len(*told) != 1 {
		t.Fatalf("the member was told %d times: %q; want once", len(*told), *told)
	}
	for _, want := range []string{"wren|", "CI run 555", "completed: failure", a, "finish or park " + b, "hug task resume " + a} {
		if !strings.Contains((*told)[0], want) {
			t.Errorf("the message lacks %q:\n%s", want, (*told)[0])
		}
	}
	if got := do("show", b); !strings.Contains(got, "stage: active") {
		t.Errorf("%s is not active after the wake:\n%s", b, got)
	}
	if got := ciRuns(dir); got != "" {
		t.Errorf("the wait on run 555 is still found: %q", got)
	}
	if got := do("show", a); strings.Contains(got, "ci run 555 finished") {
		t.Errorf("%s still carries the condition of run 555:\n%s", a, got)
	}
}

// e3x9kp check 3: with nothing else active the parked task is resumed as
// before, and the member is told as before (no advice to finish or park).
func TestTeamCIWakeWithNothingElseActiveResumesAndTellsAsBefore(t *testing.T) {
	dir, do := ciBoard(t)
	a := ciTask(t, do)
	do("wait", a, "--ci", "556", "--as", "wren")
	told := sent(t)
	w, _ := team.CIWaits("wren", dir)
	text := "hug: CI run 556 finished (completed: success on 1a2b3c4d5); your wait on it is over."
	if err := team.CIWake("wren", dir, w[0], text); err != nil {
		t.Fatal(err)
	}
	if got := do("show", a); !strings.Contains(got, "stage: active") {
		t.Errorf("the task was not resumed:\n%s", got)
	}
	if len(*told) != 1 || !strings.Contains((*told)[0], "CI run 556") || strings.Contains((*told)[0], "finish or park") {
		t.Errorf("told %q, want the wake text once and no advice", *told)
	}
}

// e3x9kp AMEND (crab): whatever the board says to ending the wait (here the
// spending guard's refusal of the dep --remove), the member is told the run
// ended and why the board did not follow; the wake is not an error.
func TestTeamCIWakeTellsTheMemberWhenTheBoardRefusesTheStep(t *testing.T) {
	dir, do := ciBoard(t)
	a := ciTask(t, do)
	do("wait", a, "--ci", "557", "--as", "wren")
	told := sent(t)
	old := ciBoardApp
	ciBoardApp = func(name, dir string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "dep" {
			return "", errors.New("hug task dep " + a + " --remove: exit 1: projection exceeds 1.5x estimate: stop and ask")
		}
		return old(name, dir, args...)
	}
	t.Cleanup(func() { ciBoardApp = old })
	w, _ := team.CIWaits("wren", dir)
	text := "hug: CI run 557 finished (completed: failure on 1a2b3c4d5); your wait on it is over. Task " + a + ": hug task show " + a
	if err := team.CIWake("wren", dir, w[0], text); err != nil {
		t.Fatalf("the wake failed on the board's refusal: %v", err)
	}
	if len(*told) != 1 {
		t.Fatalf("the member was told %d times: %q; want once", len(*told), *told)
	}
	for _, want := range []string{"CI run 557", "completed: failure", "projection exceeds 1.5x estimate", a} {
		if !strings.Contains((*told)[0], want) {
			t.Errorf("the message lacks %q:\n%s", want, (*told)[0])
		}
	}
}
