package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// kwfnsj: an approved task that is not landed stays on its member's row in
// IN PROGRESS, and the stage cell says landing; one a land note names, or a
// later AMEND takes back, says what it said before.
func TestApprovedTaskSaysLandingInProgress(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	approve := "- 2026-11-17T09:40 answered review, by crab, for nautilus (doing/review -> doing/active):\n  > review by crab\n  APPROVE a4f1e4f41234567 green\n"
	write := func(id, notes, history string) {
		body := "---\nid: \"" + id + "\"\ntitle: \"Approved work " + id + "\"\nstate: \"doing\"\nstage: \"active\"\ndoing_since: \"2026-11-17T08:00\"\ntype: \"feature\"\npriority: \"high\"\nlabels: [\"bug\"]\nassignee: [\"nautilus\"]\ncreated: \"2026-11-01\"\nupdated: \"2026-11-01\"\n---\n\n## Goal\ng\n\n## Purpose\np\n\n## Principle\nq\n\n## Acceptance\n- [x] a\n\n## Notes\n" + notes + "\n## History\n" + history
		if e := os.WriteFile(filepath.Join(m.store.Root, "0"+id[:1]+"."+id+".t.md"), []byte(body), 0o644); e != nil {
			t.Fatal(e)
		}
	}
	write("hhhhhh", "", approve)
	write("iiiiii", "landed a4f1e4f on main 2026-11-17: x\n", approve)
	write("jjjjjj", "", approve+"- 2026-11-17T09:45 answered review, by crab, for nautilus (doing/review -> doing/active):\n  > review by crab\n  AMEND: rename X\n")
	m.refresh("")
	m.width, m.height = 100, 30
	m.resize()
	m.setView("overview")
	view := ansi.Strip(m.View())
	rowOf := func(id string) string {
		for _, l := range strings.Split(section(view, "IN PROGRESS"), "\n") {
			if strings.Contains(l, id) {
				return l
			}
		}
		t.Fatalf("%s is not in IN PROGRESS:\n%s", id, view)
		return ""
	}
	if r := rowOf("hhhhhh"); !strings.Contains(r, "landing") || !strings.Contains(r, "nautilus") {
		t.Fatalf("approved row does not say landing and keep its member: %q\n%s", r, view)
	}
	for _, id := range []string{"iiiiii", "jjjjjj"} {
		if r := rowOf(id); strings.Contains(r, "landing") {
			t.Fatalf("%s says landing: %q", id, r)
		}
	}
	goldenFile(t, "testdata/kwfnsj/landing-100x30.txt", "== overview at 100x30\n"+view+"\n")
}
