package cli

import (
	"strings"
	"testing"
)

// zgvvbz (jhf 2026-12-21 13:41 local: a new task sent the coordinator
// nothing): a task a person creates is delivered to the board coordinator
// as an item of kind "new task", through Deliver and the receipt, and is
// pending until the coordinator's first write to it. An agent's task is
// nobody's request.

const newTaskArgs = "--goal"

// newTask runs hug task new as HUG_USER user (the App's own environment),
// with the extra flags.
func newTask(t *testing.T, a *App, title, user string, flags ...string) (Reply, string) {
	t.Helper()
	a.Env["HUG_USER"] = user
	defer func() { a.Env["HUG_USER"] = "tester" }()
	who := flags
	args := []string{"new", title, "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "one holds"}
	r := execute(t, a, append(args, who...)...)
	return r, r["task"].(Reply)["id"].(string)
}

// Check 1: jhf (a person in hug.toml [people]) makes a task: crab's live
// session gets one message naming it, and the reply carries the receipt.
// wolf (an agent, --model) makes one: nothing is sent. --model human is a
// person without a [people] entry.
func TestNewTaskByPersonReachesCoordinator(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	crab := jc.session(t, "crab", 2000, true)
	a, _ := reviewBoard(t, jc)

	r, id := newTask(t, a, "Triage me", "jhf")
	if r["receipt"] != "pending, delivered to crab ("+crab+")" {
		t.Fatalf("receipt %v, want delivered to crab", r["receipt"])
	}
	msgs := jc.messages()
	if len(msgs) != 1 {
		t.Fatalf("a person's new task sent %d messages, want 1: %q", len(msgs), msgs)
	}
	sid, msg, _ := strings.Cut(msgs[0], "\x00")
	if sid != crab || !strings.Contains(msg, id) || !strings.Contains(msg, "new task") || !strings.Contains(msg, "jhf") {
		t.Fatalf("message to %s lacks the new task, its id %s or jhf:\n%s", sid, id, msg)
	}

	if r, _ := newTask(t, a, "Agent made", "wolf", "--model", "claude-sonnet-5-5"); r["receipt"] != nil {
		t.Fatalf("an agent's new task has a receipt: %v", r["receipt"])
	}
	if n := len(jc.messages()); n != 1 {
		t.Fatalf("an agent's new task sent a message: %d in all: %q", n, jc.messages())
	}

	r, _ = newTask(t, a, "Human by model", "somebody", "--model", "human")
	if r["receipt"] == nil || len(jc.messages()) != 2 {
		t.Fatalf("--model human is a person: receipt %v, %d messages", r["receipt"], len(jc.messages()))
	}
}

// Check 2: until crab acts, the task shows in crab's requests with its
// receipt pending; crab's first write (a note) acknowledges it and it
// leaves the list. A write by anyone else changes nothing.
func TestNewTaskPendingUntilCoordinatorActs(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	jc.session(t, "crab", 2000, true)
	a, _ := reviewBoard(t, jc)
	_, id := newTask(t, a, "Triage me", "jhf")

	list := func() string {
		code, out := runText(a, "requests")
		if code != 0 {
			t.Fatalf("requests: %d\n%s", code, out)
		}
		return out
	}
	out := list()
	if !strings.Contains(out, id+" new task") || !strings.Contains(out, "receipt: pending, delivered to crab") {
		t.Fatalf("requests lacks the pending new task %s:\n%s", id, out)
	}
	if n := execute(t, a, "next", "--as", "crab")["task"].(Reply)["id"]; n != id {
		t.Fatalf("crab's next is %v, want the new task %s", n, id)
	}

	execute(t, a, "note", id, "wolf looking at it", "--as", "otter")
	if !strings.Contains(list(), id+" new task") {
		t.Fatalf("a write by otter triaged it:\n%s", list())
	}

	execute(t, a, "note", id, "split it in two", "--as", "crab")
	if out := list(); strings.Contains(out, id+" new task") {
		t.Fatalf("crab's first write left it listed:\n%s", out)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, "new task 1 acknowledged by crab") {
		t.Fatalf("History lacks the acknowledge:\n%s", f)
	}
}

// Not delivered (no live session for crab) is the receipt, not an error;
// the task still waits for crab. A task crab makes itself is nobody's to
// triage: no message, no item.
func TestNewTaskNotDeliveredAndByCoordinator(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	a, _ := reviewBoard(t, jc)
	r, id := newTask(t, a, "Nobody home", "jhf")
	if rc, _ := r["receipt"].(string); !strings.HasPrefix(rc, "pending, not delivered: ") {
		t.Fatalf("receipt %v, want pending, not delivered", r["receipt"])
	}
	if _, out := runText(a, "requests"); !strings.Contains(out, id+" new task") {
		t.Fatalf("an undelivered new task is not listed:\n%s", out)
	}
	r, own := newTask(t, a, "Crab's own", "crab")
	if r["receipt"] != nil {
		t.Fatalf("the coordinator's own task has a receipt: %v", r["receipt"])
	}
	if _, out := runText(a, "requests"); strings.Contains(out, own) {
		t.Fatalf("the coordinator's own task is listed:\n%s", out)
	}
}
