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

// t9133j: the hook hug team run uses, on a real board in a scratch repo: it
// returns the title and puts the member on the task, so next --mine lists it.
func TestTeamAssignTaskPutsTheMemberOnTheTask(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("HUG_HOME", home+"/hug")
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
	do := func(user string, args ...string) (int, string) {
		out.Reset()
		a := &cli.App{Cwd: dir, Out: &out, Err: &out, Env: map[string]string{"HUG_USER": user, "HUG_MODEL": "m"}}
		return a.Run(context.Background(), args), out.String()
	}
	do("crab", "init")
	_, o := do("crab", "new", "Brief names the task", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--json")
	i := strings.Index(o, `"id":"`)
	if i < 0 {
		t.Fatalf("no id in %s", o)
	}
	id := o[i+6 : i+12]
	if code, o := do("raccoon", "next", "--mine"); code == 0 {
		t.Fatalf("next --mine listed the task before the assignment:\n%s", o)
	}
	title, err := team.AssignTask("raccoon", dir, id)
	if err != nil || title != "Brief names the task" {
		t.Fatalf("AssignTask = %q, %v", title, err)
	}
	if code, o := do("raccoon", "next", "--mine"); code != 0 || !strings.Contains(o, id) {
		t.Fatalf("next --mine after the assignment: exit %d\n%s", code, o)
	}
	if _, err := team.AssignTask("raccoon", dir, "zzzzzz"); err == nil {
		t.Fatal("an unknown task was assigned")
	}
}
