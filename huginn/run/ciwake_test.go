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
