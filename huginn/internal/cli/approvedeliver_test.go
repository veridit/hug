package cli

import (
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// 7f21nd: the approval reaches the member with the one line that closes it;
// an AMEND (no approval) does not say it.
func TestApproveDeliveryNamesDone(t *testing.T) {
	t.Parallel()
	tk := task.Task{ID: "abc123", Title: "T", State: "doing", Stage: "active", Assignee: []string{"nautilus"}, Approval: &task.Approval{By: "crab", Text: "APPROVE"}}
	ans := &task.Answer{Stage: "review", Text: "APPROVE", By: "crab", For: "nautilus"}
	msg := deliverMessage("/b/hug", tk, task.Item{Kind: "answer", N: 1}, "crab", "APPROVE", ans, "tok", nil, "nautilus", "")
	if !strings.Contains(msg, "\napproved: run hug task done abc123\n") {
		t.Fatalf("approve message:\n%s", msg)
	}
	tk.Approval = nil
	msg = deliverMessage("/b/hug", tk, task.Item{Kind: "answer", N: 1}, "crab", "AMEND: x", ans, "tok", nil, "nautilus", "")
	if strings.Contains(msg, "approved:") {
		t.Fatalf("amend message says approved:\n%s", msg)
	}
}
