package piglog

import (
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/touch"
)

// 29zwey, ruling 3: a session's count for a task ends at done, at give back
// and at the approval; the calls after are the session's own (Task "") until
// its next take. A review request or a wait does not end it.

func inputOf(sp []Spend, task string) int64 {
	var n int64
	for _, s := range Of(sp, task) {
		n += s.Input
	}
	return n
}

func TestCountEndsAtDoneAndGiveBackAndTheNextTakeStartsAgain29zwey(t *testing.T) {
	for _, end := range []string{"done", "giveback"} {
		log := session("s1",
			tcall("10:02:00", 1, ""),   // A
			tcall("10:04:00", 10, ""),  // after the end: the session's own
			tcall("10:06:00", 100, ""), // B
		)
		ts := []touch.Touch{
			{At: at("10:01:00"), Session: "s1", Task: "aaaaaa", Cmd: "take"},
			{At: at("10:03:00"), Session: "s1", Task: "aaaaaa", Cmd: end},
			{At: at("10:05:00"), Session: "s1", Task: "bbbbbb", Cmd: "take"},
		}
		got, err := ReadWith(strings.NewReader(log), ts)
		if err != nil {
			t.Fatal(err)
		}
		for task, want := range map[string]int64{"aaaaaa": 1, "": 10, "bbbbbb": 100} {
			if g := inputOf(got, task); g != want {
				t.Errorf("after %s: task %q input = %d, want %d (%+v)", end, task, g, want, got)
			}
		}
	}
}

func TestCountEndsAtTheApprovalAndOnlyATakeBringsItBack29zwey(t *testing.T) {
	log := session("s1",
		tcall("10:02:00", 1, ""),    // A
		tcall("10:04:00", 10, ""),   // after the approval: the session's own
		tcall("10:06:00", 100, ""),  // a note on A does not bring the count back
		tcall("10:08:00", 1000, ""), // a take of A does
	)
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "s1", Task: "aaaaaa", Cmd: "take"},
		{At: at("10:03:00"), Session: "crab", Task: "aaaaaa", Cmd: "approve"}, // another session's
		{At: at("10:05:00"), Session: "s1", Task: "aaaaaa", Cmd: "note"},
		{At: at("10:07:00"), Session: "s1", Task: "aaaaaa", Cmd: "take"},
	}
	got, err := ReadWith(strings.NewReader(log), ts)
	if err != nil {
		t.Fatal(err)
	}
	for task, want := range map[string]int64{"aaaaaa": 1 + 1000, "": 10 + 100} {
		if g := inputOf(got, task); g != want {
			t.Errorf("task %q input = %d, want %d (%+v)", task, g, want, got)
		}
	}
}

func TestReviewRequestAndWaitDoNotEndTheCount29zwey(t *testing.T) {
	log := session("s1",
		tcall("10:02:00", 1, ""),
		tcall("10:04:00", 10, ""), // after the review request: still A (an AMEND is worked on before it is touched)
		tcall("10:06:00", 100, ""),
	)
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "s1", Task: "aaaaaa", Cmd: "take"},
		{At: at("10:03:00"), Session: "s1", Task: "aaaaaa", Cmd: "review"},
		{At: at("10:05:00"), Session: "s1", Task: "aaaaaa", Cmd: "wait"},
	}
	got, _ := ReadWith(strings.NewReader(log), ts)
	if g := inputOf(got, "aaaaaa"); g != 111 {
		t.Errorf("aaaaaa input = %d, want 111 (%+v)", g, got)
	}
}

// The approval is another session's touch: it ends the count of every other
// session whose current task it names, and of no session on another task.
func TestApprovalEndsOnlyTheSessionsOnThatTask29zwey(t *testing.T) {
	log := session("s2", tcall("10:02:00", 1, ""), tcall("10:04:00", 10, ""))
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "s2", Task: "bbbbbb", Cmd: "take"},
		{At: at("10:03:00"), Session: "crab", Task: "aaaaaa", Cmd: "approve"},
	}
	got, _ := ReadWith(strings.NewReader(log), ts)
	if g := inputOf(got, "bbbbbb"); g != 11 {
		t.Errorf("bbbbbb input = %d, want 11: an approval of aaaaaa ended another task's count (%+v)", g, got)
	}
}

// crab's AMEND 1: the approver's own calls end with the approval too.
func TestApproversOwnCallsEndAtTheApproval29zwey(t *testing.T) {
	log := session("s1", tcall("10:02:00", 1, ""), tcall("10:04:00", 10, ""))
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "s1", Task: "aaaaaa", Cmd: "show"},
		{At: at("10:03:00"), Session: "s1", Task: "aaaaaa", Cmd: "approve"},
	}
	got, _ := ReadWith(strings.NewReader(log), ts)
	for task, want := range map[string]int64{"aaaaaa": 1, "": 10} {
		if g := inputOf(got, task); g != want {
			t.Errorf("task %q input = %d, want %d (%+v)", task, g, want, got)
		}
	}
}

// crab's AMEND 2: a land goes red, the answer is AMEND, the holder repairs
// without a take: the work is the task's again.
func TestTaskThatComesBackIsWorkedOnForTheTask29zwey(t *testing.T) {
	log := session("h",
		tcall("10:02:00", 1, ""),    // A
		tcall("10:04:00", 10, ""),   // between approval and AMEND: own
		tcall("10:06:00", 100, ""),  // repair: A
		tcall("10:08:00", 1000, ""), // after the review request: A
	)
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "h", Task: "aaaaaa", Cmd: "take"},
		{At: at("10:03:00"), Session: "crab", Task: "aaaaaa", Cmd: "approve"},
		{At: at("10:05:00"), Session: "crab", Task: "aaaaaa", Cmd: "answer"},
		{At: at("10:07:00"), Session: "h", Task: "aaaaaa", Cmd: "review"},
	}
	got, _ := ReadWith(strings.NewReader(log), ts)
	for task, want := range map[string]int64{"aaaaaa": 1101, "": 10} {
		if g := inputOf(got, task); g != want {
			t.Errorf("task %q input = %d, want %d (%+v)", task, g, want, got)
		}
	}
}

// A session that took B in between stays on B until it touches A.
func TestComingBackDoesNotTakeASessionOffItsNewTask29zwey(t *testing.T) {
	log := session("h",
		tcall("10:02:00", 1, ""),
		tcall("10:04:00", 10, ""),   // B
		tcall("10:06:00", 100, ""),  // after the AMEND: still B
		tcall("10:08:00", 1000, ""), // after a note on A: A
	)
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "h", Task: "aaaaaa", Cmd: "take"},
		{At: at("10:02:30"), Session: "crab", Task: "aaaaaa", Cmd: "approve"},
		{At: at("10:03:00"), Session: "h", Task: "bbbbbb", Cmd: "take"},
		{At: at("10:05:00"), Session: "crab", Task: "aaaaaa", Cmd: "answer"},
		{At: at("10:07:00"), Session: "h", Task: "aaaaaa", Cmd: "note"},
	}
	got, _ := ReadWith(strings.NewReader(log), ts)
	for task, want := range map[string]int64{"aaaaaa": 1 + 1000, "bbbbbb": 110} {
		if g := inputOf(got, task); g != want {
			t.Errorf("task %q input = %d, want %d (%+v)", task, g, want, got)
		}
	}
}

// done and give back stay closed: an answer does not open them.
func TestAnswerDoesNotReopenADoneTask29zwey(t *testing.T) {
	log := session("h", tcall("10:02:00", 1, ""), tcall("10:06:00", 100, ""))
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "h", Task: "aaaaaa", Cmd: "take"},
		{At: at("10:03:00"), Session: "h", Task: "aaaaaa", Cmd: "done"},
		{At: at("10:05:00"), Session: "crab", Task: "aaaaaa", Cmd: "answer"},
	}
	got, _ := ReadWith(strings.NewReader(log), ts)
	if g := inputOf(got, ""); g != 100 {
		t.Errorf("own = %d, want 100 (%+v)", g, got)
	}
}

// done after an approval stays closed even if an answer follows.
func TestDoneAfterApprovalStaysClosed29zwey(t *testing.T) {
	log := session("h", tcall("10:02:00", 1, ""), tcall("10:08:00", 100, ""))
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "h", Task: "aaaaaa", Cmd: "take"},
		{At: at("10:03:00"), Session: "crab", Task: "aaaaaa", Cmd: "approve"},
		{At: at("10:05:00"), Session: "h", Task: "aaaaaa", Cmd: "done"},
		{At: at("10:06:00"), Session: "crab", Task: "aaaaaa", Cmd: "answer"},
	}
	got, _ := ReadWith(strings.NewReader(log), ts)
	if g := inputOf(got, ""); g != 100 {
		t.Errorf("own = %d, want 100 (%+v)", g, got)
	}
}
