package recall_test

import (
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/recall"
)

// fxd9xd test gaps (crab's mutants pg_kind, pg_asked): the coordinator's
// gone-owner line is for a doing task whose step is done and that has no
// question open; a gone owner's task with a check still open, or with a
// question open to someone, gets no line.
func TestBoardGoneOwnerOnlyForADoneStepNotAsked(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	gone := func(who string, at time.Time) (bool, bool) { return who == "wyvern", true }
	in := func(task recall.BoardTask) recall.BoardInput {
		return recall.BoardInput{
			Tasks:       []recall.BoardTask{task},
			Coordinator: "crab",
			Findings:    func() []recall.BoardFinding { return nil },
			Self:        recall.BoardSelf{Name: "crab"},
			Gone:        gone,
		}
	}
	done := recall.BoardTask{ID: "44w1ev", Title: "landing slot", State: "doing", Assignee: []string{"wyvern"}, Checks: 5, Open: 0,
		Step: recall.BoardStep{Kind: "done", For: "wyvern", Next: "hug task done 44w1ev"}}
	// The control: a done step, owner gone, nothing asked: the line.
	if line, _ := boardEngine(t).BoardCue("crab", "back", "return", now, src(in(done))); line == "" {
		t.Fatal("done step, owner gone: no line to the coordinator")
	}
	open := done
	open.Open = 1
	open.Step = recall.BoardStep{Kind: "check", For: "wyvern", Next: "hug task check 44w1ev 5"}
	if line, kind := boardEngine(t).BoardCue("crab", "back", "return", now, src(in(open))); line != "" {
		t.Errorf("a check still open (step %q), owner gone: %q (%s)", open.Step.Kind, line, kind)
	}
	asked := done
	asked.Asked = true
	if line, kind := boardEngine(t).BoardCue("crab", "back", "return", now, src(in(asked))); line != "" {
		t.Errorf("a question open on it, owner gone: %q (%s)", line, kind)
	}
}
