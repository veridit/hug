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

// tm86js: Run restarts a member on a task it already holds, so AssignTask on
// the member's own doing task changes nothing and says nothing wrong.
func TestTeamAssignTaskIsQuietOnTheMembersOwnTask(t *testing.T) {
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
	_, o := do("crab", "new", "Own task", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--json")
	id := o[strings.Index(o, `"id":"`)+6:][:6]
	if _, err := team.AssignTask("raccoon", dir, id); err != nil {
		t.Fatal(err)
	}
	if code, o := do("raccoon", "take", id, "--model", "m", "--as", "raccoon"); code != 0 {
		t.Fatalf("take: %s", o)
	}
	_, before := do("raccoon", "show", id)
	title, err := team.AssignTask("raccoon", dir, id)
	if err != nil || title != "Own task" {
		t.Fatalf("AssignTask on the member's own doing task = %q, %v", title, err)
	}
	if _, after := do("raccoon", "show", id); after != before {
		t.Fatalf("AssignTask changed the task:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// tm86js: what a task has gained is a new ticked check or a new commit on
// its branch; anything else leaves the reading the same.
func TestTeamTaskProgressSeesATickAndACommit(t *testing.T) {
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
	git := func(args ...string) {
		t.Helper()
		if o, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", args, o, err)
		}
	}
	git("init", "-q")
	git("-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init")
	var out bytes.Buffer
	do := func(user string, args ...string) (int, string) {
		out.Reset()
		a := &cli.App{Cwd: dir, Out: &out, Err: &out, Env: map[string]string{"HUG_USER": user, "HUG_MODEL": "m"}}
		return a.Run(context.Background(), args), out.String()
	}
	do("crab", "init")
	_, o := do("crab", "new", "Gains", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one", "--accept", "two", "--json")
	id := o[strings.Index(o, `"id":"`)+6:][:6]
	git("branch", id)
	do("raccoon", "take", id, "--model", "m", "--as", "raccoon")
	read := func() string {
		s, err := team.TaskProgress("raccoon", dir, id)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	p0 := read()
	if p0 == "" {
		t.Fatal("TaskProgress reads nothing")
	}
	do("raccoon", "note", id, "a plain note")
	if read() != p0 {
		t.Fatal("a plain note changed the progress")
	}
	if code, o := do("raccoon", "check", id, "1", "evidence: it holds"); code != 0 {
		t.Fatalf("check: %s", o)
	}
	p1 := read()
	if p1 == p0 {
		t.Fatal("a ticked check did not change the progress")
	}
	git("-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "work")
	git("branch", "-f", id, "HEAD")
	if p2 := read(); p2 == p1 {
		t.Fatal("a commit on the task's branch did not change the progress")
	}
}

// crab's review of ygjs8g: the picker's task lookup is hug task next --mine:
// a queued task, nothing queued (exit 4), and a failure that is not that.
func TestTeamQueuedTellsNothingQueuedFromAFailure(t *testing.T) {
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
	do := func(args ...string) string {
		out.Reset()
		a := &cli.App{Cwd: dir, Out: &out, Err: &out, Env: map[string]string{"HUG_USER": "crab", "HUG_MODEL": "m"}}
		a.Run(context.Background(), args)
		return out.String()
	}
	do("init")
	o := do("new", "Queued for raccoon", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--json")
	i := strings.Index(o, `"id":"`)
	id := o[i+6 : i+12]
	if _, err := team.AssignTask("raccoon", dir, id); err != nil {
		t.Fatal(err)
	}
	if gotID, title, err := team.Queued("raccoon", dir); err != nil || gotID != id || title != "Queued for raccoon" {
		t.Fatalf("queued = %q %q %v", gotID, title, err)
	}
	if gotID, _, err := team.Queued("newname", dir); err != nil || gotID != "" {
		t.Fatalf("nothing queued must be no id and no error: %q %v", gotID, err)
	}
	if _, _, err := team.Queued("raccoon", t.TempDir()); err == nil {
		t.Fatal("a folder with no board is an error, not nothing queued")
	}
}
