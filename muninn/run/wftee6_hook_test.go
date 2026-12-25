package run

import (
	"strings"
	"testing"
)

// wftee6: the jcode hook hands over what was filed for the board's holder of
// the session's name with its first turn: the first tool result of the turn
// carries it, once, even when recall found nothing.
func TestJcodeHookHandsOverWhatWasFiledForAHolder(t *testing.T) {
	_, j := midturnFixture(t)
	setMidturn(t, false)
	var queue []string
	var gotHarness, gotSession string
	prev := deliverMsgHolder
	deliverMsgHolder = func(h, session, user, folder string) ([]string, error) {
		gotHarness, gotSession = h, session
		out := queue
		queue = nil
		return out, nil
	}
	t.Cleanup(func() { deliverMsgHolder = prev })

	queue = []string{"hug msg from alice (jcode, /x) [abc123]:\nyour task"}
	j.turnUser("message_1", "nothing in the store matches this xyzzy plugh")
	j.event("turn_start")
	j.turnTool()
	out := j.event("post_tool_feedback")
	if !strings.Contains(out, "your task") || gotHarness != "jcode" || gotSession != j.sid {
		t.Fatalf("first turn printed %q (harness %q, session %q), want the message handed over", out, gotHarness, gotSession)
	}

	j.turnAnswer()
	j.event("turn_end")
	j.turnUser("message_2", "nothing in the store matches this xyzzy plugh")
	j.event("turn_start")
	j.turnTool()
	if out := j.event("post_tool_feedback"); strings.Contains(out, "your task") {
		t.Fatalf("second turn repeats it: %q", out)
	}
}
