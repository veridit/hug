package task

import (
	"strings"
	"testing"
)

// kmrp2g: a person reads the stage "depends" as "needs"; what is stored and
// what machines read stays "depends"; a typed "needs" means the same stage.
func TestStageLabelAndStageWord(t *testing.T) {
	t.Parallel()
	if StageLabel("depends") != "needs" || StageLabel("active") != "active" || StageLabel("") != "" {
		t.Errorf("StageLabel: depends=%q active=%q", StageLabel("depends"), StageLabel("active"))
	}
	if StageWord("needs") != "depends" || StageWord("depends") != "depends" || StageWord("ready") != "ready" {
		t.Errorf("StageWord: needs=%q depends=%q", StageWord("needs"), StageWord("depends"))
	}
}

func TestStatesTextSaysNeedsForTheStage(t *testing.T) {
	t.Parallel()
	out := StatesText()
	if !strings.Contains(out, "  needs              another task must be done first") {
		t.Errorf("states lacks the needs stage row:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "depends ") && (strings.HasPrefix(line, "  depends") || strings.Contains(line, "first wins")) {
			t.Errorf("states still names the stage depends: %q", line)
		}
	}
	if strings.Contains(out, ", depends,") {
		t.Errorf("the order lines still say depends:\n%s", out)
	}
}

// crab's first note: a lint finding is about the file's text, where the
// stored word is the only valid one.
func TestStageFindingKeepsTheStoredWord(t *testing.T) {
	t.Parallel()
	dep := stageDoc("bbbbbb", "state: \"doing\"\nstage: \"active\"")
	got := codes(dep, stageDoc("aaaaaa", "state: \"todo\"\nstage: \"ready\"", "bbbbbb"))
	if len(got) != 1 || !strings.Contains(got[0], "it depends on bbbbbb (doing), so its stage is depends") {
		t.Errorf("finding %q: want the stored word depends", got)
	}
}
