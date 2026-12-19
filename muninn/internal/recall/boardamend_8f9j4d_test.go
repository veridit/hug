package recall_test

import (
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/recall"
)

// 8f9j4d: a task whose every check holds but whose latest review answer
// asked for changes has the step amend; the board cue never says "every
// check holds, close it" for it, to its owner or to the coordinator.
func TestBoardCueNoCloseItUnderAmend(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	in := func(self string) recall.BoardInput {
		return recall.BoardInput{
			Tasks: []recall.BoardTask{{ID: "zknz8h", Title: "holder paths", State: "doing", Assignee: []string{"wyvern"}, Checks: 5, Open: 0,
				Step: recall.BoardStep{Kind: "amend", For: "wyvern", Next: "hug task review zknz8h --by finch", Cue: "finch answered AMEND on zknz8h (holder paths): change what it asks, then ask for review again: hug task review zknz8h --by finch"}}},
			Coordinator: "crab",
			Findings:    func() []recall.BoardFinding { return nil },
			Self:        recall.BoardSelf{Name: self},
			Gone:        func(who string, at time.Time) (bool, bool) { return who == "wyvern", true },
		}
	}
	for _, self := range []string{"wyvern", "crab"} {
		line, _ := boardEngine(t).BoardCue(self, "back", "return", now, src(in(self)))
		if strings.Contains(line, "every check") || strings.Contains(line, "hug task done") {
			t.Errorf("%s is told to close an amended task: %q", self, line)
		}
	}
}
