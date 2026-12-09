package cli

import (
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// at3qep checks 1 and 2, since fxd9xd: a landed ticket with no check ticked
// and a doing ticket nothing touched are no lint finding and no show lint
// block (lint checks files; Jørgen 2026-12-08 21:57Z). show's next: is the
// step due, the first open check.
func TestBoardStateIsNotLint(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Landed work", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "one", "--accept", "two")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--model", "test-model")
	execute(t, a, "note", id, task.LandedNote(task.Commit{Hash: "61bfb21aaaaaaa", Subject: "hug: work (" + id + ")", Date: "2026-11-17"}, "main"))
	if code, out := runText(a, "lint"); code != 0 || !strings.Contains(out, "no findings") {
		t.Fatalf("lint on a landed, unticked task: exit %d\n%s", code, out)
	}
	_, show := runText(a, "show", id)
	if strings.Contains(show, "lint:") || !strings.HasSuffix(show, "next: hug task check "+id+" 1\n") {
		t.Fatalf("show:\n%s", show)
	}
}
