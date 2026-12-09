package recall_test

import (
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/recall"
)

// fxd9xd (crab's ruling 2026-12-09 10:11Z): checks-all-hold left lint, so
// the coordinator's line for a finished task whose owner is gone (agh2h7)
// reads the task's step (Kind done) and no finding: with no findings at
// all, the coordinator is still told; the owner's own done line is kept.
func TestBoardGoneOwnerDoneStepToCoordinator(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	in := func(self string) recall.BoardInput {
		return recall.BoardInput{
			Tasks: []recall.BoardTask{{ID: "44w1ev", Title: "landing slot", State: "doing", Assignee: []string{"wyvern"}, Checks: 5, Open: 0,
				Step: recall.BoardStep{Kind: "done", For: "wyvern", Next: "hug task done 44w1ev", Cue: "every check of 44w1ev holds (landing slot). Close it: hug task done 44w1ev"}}},
			Coordinator: "crab",
			Findings:    func() []recall.BoardFinding { return nil },
			Self:        recall.BoardSelf{Name: self},
			Gone: func(who string, at time.Time) (bool, bool) {
				return who == "wyvern", who == "wyvern" || who == "crab"
			},
		}
	}
	line, kind := boardEngine(t).BoardCue("crab", "back", "return", now, src(in("crab")))
	if kind != "lint" || !strings.Contains(line, "44w1ev") || !strings.Contains(line, "Its owner wyvern has no live session, so it is yours as coordinator") || !strings.HasSuffix(line, "fix: hug task done 44w1ev") {
		t.Fatalf("coordinator, owner gone, no finding: %q (%s)", line, kind)
	}
	// Said once: the next break within LintRepeat is quiet.
	e := boardEngine(t)
	if line, _ := e.BoardCue("crab", "back", "return", now, src(in("crab"))); line == "" {
		t.Fatal("first break: no line")
	}
	if line, _ := e.BoardCue("crab", "back", "return", now.Add(7*time.Hour), src(in("crab"))); line != "" {
		t.Errorf("said again: %q", line)
	}
	// A person's task (a name the harness does not know) is never gone.
	person := in("crab")
	person.Tasks[0].Assignee = []string{"jhf"}
	if line, _ := boardEngine(t).BoardCue("crab", "back", "return", now, src(person)); line != "" {
		t.Errorf("a person's task to the coordinator: %q", line)
	}
	if line, _ := boardEngine(t).BoardCue("kestrel", "back", "return", now, src(in("kestrel"))); line != "" {
		t.Errorf("a passer-by is told: %q", line)
	}
	// A done-step task whose owner is live: nothing to the coordinator.
	live := in("crab")
	live.Gone = func(who string, at time.Time) (bool, bool) { return false, true }
	if line, _ := boardEngine(t).BoardCue("crab", "back", "return", now, src(live)); line != "" {
		t.Errorf("owner live, coordinator told: %q", line)
	}
}
