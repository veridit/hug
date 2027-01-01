package cli

import (
	"strings"
	"testing"
)

// kmrp2g: hug task show says needs and needed by; the JSON keeps its names.
func TestShowSaysNeedsAndNeededBy(t *testing.T) {
	t.Parallel()
	a, ids := boardWithTasks(t,
		[]string{"First", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"},
		[]string{"Second", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"})
	execute(t, a, "dep", ids[1], "--add", ids[0])
	_, out := runText(a, "show", ids[1])
	if !strings.Contains(out, "needs: "+ids[0]) {
		t.Errorf("show of the needing task lacks 'needs: %s':\n%s", ids[0], out)
	}
	_, out = runText(a, "show", ids[0])
	if !strings.Contains(out, "needed by: "+ids[1]) {
		t.Errorf("show of the needed task lacks 'needed by: %s':\n%s", ids[1], out)
	}
	for _, old := range []string{"dependency:", "dependent:"} {
		if strings.Contains(out, old) {
			t.Errorf("show still prints %q:\n%s", old, out)
		}
	}
}

// kmrp2g amend 2, 5: the words a person reads in cli text.
func TestBoardFooterAndDepHelpAndBriefSayNeeds(t *testing.T) {
	t.Parallel()
	a, ids := boardWithTasks(t,
		[]string{"First", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"},
		[]string{"Second", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"})
	_, out := runText(a, "dep", ids[1], "--add", ids[0])
	if !strings.Contains(out, "needs "+ids[0]) || strings.Contains(out, "depends on") {
		t.Errorf("dep's brief: %q", out)
	}
	_, out = runText(a, "dep", ids[1], "--remove", ids[0])
	if !strings.Contains(out, "no longer needs "+ids[0]) {
		t.Errorf("dep --remove's brief: %q", out)
	}
	execute(t, a, "dep", ids[1], "--add", ids[0])
	_, out = runText(a, "board")
	if !strings.Contains(out, "! = needs another task that is not done") || strings.Contains(out, "dependency") {
		t.Errorf("board's footer:\n%s", out)
	}
	_, out = runText(a, "help", "dep")
	if first := strings.SplitN(out, "\n", 4); !strings.Contains(strings.Join(first, "\n"), "tasks this one needs") || strings.Contains(first[0]+first[1], "dependency references") {
		t.Errorf("dep help's first line:\n%s", out)
	}
}

// The stage line of show reads needs; --json keeps depends.
func TestShowStageLineSaysNeedsAndJSONKeepsDepends(t *testing.T) {
	t.Parallel()
	if got := stageLine(Reply{"stage": "depends"}); got != "needs" {
		t.Errorf("stageLine(depends) = %q, want needs", got)
	}
	if got := stageLine(Reply{"stage": "active"}); got != "active" {
		t.Errorf("stageLine(active) = %q", got)
	}
	a, ids := boardWithTasks(t,
		[]string{"First", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"},
		[]string{"Second", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"})
	execute(t, a, "dep", ids[1], "--add", ids[0])
	if st, _ := execute(t, a, "show", ids[1])["task"].(Reply)["stage"].(string); st != "depends" {
		t.Errorf("show --json: stage %q, want the stored depends", st)
	}
}
