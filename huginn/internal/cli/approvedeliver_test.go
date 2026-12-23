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
	msg := deliverMessage("/b/hug", tk, task.Item{Kind: "answer", N: 1}, "crab", "APPROVE", ans, "tok", nil, "nautilus", "", "")
	if !strings.Contains(msg, "\napproved: run hug task done abc123\n") {
		t.Fatalf("approve message:\n%s", msg)
	}
	tk.Approval = nil
	msg = deliverMessage("/b/hug", tk, task.Item{Kind: "answer", N: 1}, "crab", "AMEND: x", ans, "tok", nil, "nautilus", "", "")
	if strings.Contains(msg, "approved:") {
		t.Fatalf("amend message says approved:\n%s", msg)
	}
}

// p6t4r8: a member whose work is approved is told who lands it, and is
// offered neither done nor hug land; the coordinator's text is as before.
func TestApproveDeliveryMemberNamesWhoLands(t *testing.T) {
	t.Parallel()
	tk := task.Task{ID: "abc123", Title: "T", State: "doing", Stage: "active", Assignee: []string{"nautilus"}, Approval: &task.Approval{By: "crab", Text: "APPROVE"}}
	ans := &task.Answer{Stage: "review", Text: "APPROVE", By: "crab", For: "nautilus"}
	msg := deliverMessage("/b/hug", tk, task.Item{Kind: "answer", N: 1}, "crab", "APPROVE", ans, "tok", nil, "nautilus", "", "crab")
	if !strings.Contains(msg, "\napproved: crab lands it; nothing is left for you on this task.\nnext: hug task next\n") {
		t.Fatalf("member's approve message:\n%s", msg)
	}
	for _, bad := range []string{"hug task done", "hug land", "stop"} {
		if strings.Contains(msg, bad) {
			t.Fatalf("member's approve message offers %q:\n%s", bad, msg)
		}
	}
}
