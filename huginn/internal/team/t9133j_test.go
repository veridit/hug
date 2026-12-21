package team

import (
	"errors"
	"strings"
	"testing"
)

// t9133j: hug team run ROLE --task ID tells the member the task is its own, first,
// with the take command (real model and name), and records the member on the task.
func TestForkBriefNamesTheTaskAsTheMembers(t *testing.T) {
	r := newRig(t)
	r.c.Task, r.c.Model = "abc123", "anthropic/claude-sonnet-5-5"
	var gotName, gotDir, gotTask string
	r.c.AssignTask = func(name, dir, task string) (string, error) {
		gotName, gotDir, gotTask = name, dir, task
		return "hug team run does not tell", nil
	}
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
	if gotName != "wren" || gotDir != r.c.Cwd || gotTask != "abc123" {
		t.Fatalf("assigned %q %q %q", gotName, gotDir, gotTask)
	}
	msg := r.exec[0][len(r.exec[0])-1]
	want := "Your task is abc123 (hug team run does not tell). Take it now: hug task take abc123 --model claude-sonnet-5-5 --as wren"
	if !strings.Contains(msg, want) {
		t.Fatalf("first message lacks %q:\n%s", want, msg)
	}
	if strings.Contains(msg, "when its notes say it is yours") {
		t.Fatalf("the old conditional is still there:\n%s", msg)
	}
	if i, j := strings.Index(msg, "Your task is"), strings.Index(msg, "Start: read AGENTS.md"); i < 0 || j < 0 || i > j {
		t.Fatalf("the task is not named before Start:\n%s", msg)
	}
}

// A task that cannot be assigned stops the start with a fix: line; no member
// starts on a task the board does not know.
func TestForkRefusesWhenTheTaskCannotBeAssigned(t *testing.T) {
	r := newRig(t)
	r.c.Task = "nope00"
	r.c.AssignTask = func(name, dir, task string) (string, error) { return "", errors.New("no task nope00") }
	err := r.c.Fork("mechanic")
	if err == nil || !strings.Contains(err.Error(), "no task nope00") || !strings.Contains(err.Error(), "\nfix: hug task show nope00") {
		t.Fatalf("err = %v", err)
	}
	if len(r.exec) != 0 {
		t.Fatalf("pig started anyway: %v", r.exec)
	}
}

// Without --task nothing is assigned.
func TestForkWithoutTaskAssignsNothing(t *testing.T) {
	r := newRig(t)
	r.c.AssignTask = func(name, dir, task string) (string, error) { t.Fatal("assigned"); return "", nil }
	if err := r.c.Fork("mechanic"); err != nil {
		t.Fatal(err)
	}
}
