package task

import (
	"os"
	"testing"
)

// Jørgen adds a check with + and moves it up; an agent ticks another check meanwhile in its own clone.
func TestMergeOfAnAddedAndMovedCheckKeepsEveryCheckAndItsPlace(t *testing.T) {
	for _, moveOurs := range []bool{true, false} {
		s, id := moveStore(t, "alpha", "bravo", "charlie")
		path, base := crabFile(t, s, id)
		if _, e := s.SetText(id, nil, []string{"mine"}); e != nil {
			t.Fatal(e)
		}
		if _, e := s.MoveCheck(id, 4, 2, "mine"); e != nil {
			t.Fatal(e)
		}
		_, moved := crabFile(t, s, id)
		if e := os.WriteFile(path, []byte(base), 0o644); e != nil {
			t.Fatal(e)
		}
		if _, e := s.Check(id, 3); e != nil {
			t.Fatal(e)
		}
		_, ticked := crabFile(t, s, id)
		ours, theirs := moved, ticked
		if !moveOurs {
			ours, theirs = ticked, moved
		}
		out, _, e := MergeTask(id[:1]+"/"+id+".md", []byte(base), []byte(ours), []byte(theirs), MergeSide{})
		if e != nil {
			t.Fatal(e)
		}
		tk := Parse(id+".md", out).Task
		if got := texts(tk); got != "alpha|mine|bravo|charlie" {
			t.Errorf("moveOurs=%v: %s, want alpha|mine|bravo|charlie", moveOurs, got)
			continue
		}
		if !tk.Acceptance[3].Checked {
			t.Errorf("moveOurs=%v: the tick on charlie is gone", moveOurs)
		}
	}
}
