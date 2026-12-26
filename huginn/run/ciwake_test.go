package run

import (
	"bytes"
	"context"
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
