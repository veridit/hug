package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// 33yvtg step B: the page of a finished task no separate review counted says
// so under its title, at 80 columns; one a separate review counted does not.
func TestThePageOfAFinishedTaskSaysNotReviewed(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	m.width, m.height = 80, 30
	done := task.Task{ID: "zzzzzz", Title: "Finished", State: "done", Assignee: []string{"panda"}, Sessions: []task.WorkSession{{At: "2026-12-25T09:00", Session: "pig:w1", By: "panda"}}}
	header := func(x task.Task) string {
		return strings.Join(strings.Fields(ansi.Strip(strings.Join(m.detailHeader(x), "\n"))), " ")
	}
	if h := header(done); !strings.Contains(h, "[done] assigned:panda not reviewed") {
		t.Fatalf("header of a done task with no review: %q", h)
	}
	done.Reviews = []task.ReviewRecord{{N: 1, At: "2026-12-25T10:00", By: "sheep", Verdict: "approve", SHA: "abc1234", Findings: "0", Model: "m", Session: "pig:r", Context: "separate"}}
	if h := header(done); strings.Contains(h, "not reviewed") {
		t.Fatalf("header of a reviewed done task: %q", h)
	}
	old := task.Task{ID: "wwwwww", Title: "Old", State: "done", Assignee: []string{"panda"}}
	if h := header(old); strings.Contains(h, "not reviewed") {
		t.Fatalf("header of a task worked before sessions were recorded: %q", h)
	}
	todo := task.Task{ID: "yyyyyy", Title: "Not begun", State: "todo", Stage: "ready"}
	if h := header(todo); strings.Contains(h, "not reviewed") {
		t.Fatalf("header of a task not finished: %q", h)
	}
}
