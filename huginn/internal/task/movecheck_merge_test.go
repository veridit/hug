package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func crabFile(t *testing.T, s *Store, id string) (string, string) {
	t.Helper()
	d, _, e := s.load(id)
	if e != nil {
		t.Fatal(e)
	}
	return filepath.Join(s.Root, filepath.FromSlash(d.Task.Path)), string(d.Bytes())
}

// A check written over several lines moves whole.
func TestMoveCheckTakesItsWrappedLinesWithIt(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie")
	path, raw := crabFile(t, s, id)
	raw = strings.Replace(raw, "- [ ] alpha\n", "- [ ] alpha\n      alpha goes on here\n", 1)
	if e := os.WriteFile(path, []byte(raw), 0o644); e != nil {
		t.Fatal(e)
	}
	if _, e := s.MoveCheck(id, 1, 3, "alpha"); e != nil {
		t.Fatal(e)
	}
	_, got := crabFile(t, s, id)
	if !strings.Contains(got, "- [ ] alpha\n      alpha goes on here\n") {
		i := strings.Index(got, "## Acceptance")
		t.Errorf("the wrapped line stayed behind:\n%s", got[i:min(len(got), i+200)])
	}
}

// Here a check is moved; there another is ticked or added. All checks survive and the tick stays on its own.
func TestMergeOfAMoveAndATickKeepsEveryCheck(t *testing.T) {
	for _, moveOurs := range []bool{true, false} {
		for tick := 1; tick <= 4; tick++ {
			s, id := moveStore(t, "alpha", "bravo", "charlie", "delta")
			path, base := crabFile(t, s, id)
			if _, e := s.MoveCheck(id, 4, 1, "delta"); e != nil {
				t.Fatal(e)
			}
			_, moved := crabFile(t, s, id)
			if e := os.WriteFile(path, []byte(base), 0o644); e != nil {
				t.Fatal(e)
			}
			if _, e := s.Check(id, tick); e != nil {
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
			want := []string{"alpha", "bravo", "charlie", "delta"}[tick-1]
			seen := map[string]int{}
			for _, a := range tk.Acceptance {
				seen[a.Text]++
				if a.Checked != (a.Text == want) {
					t.Errorf("moveOurs=%v tick %s: %q checked=%v", moveOurs, want, a.Text, a.Checked)
				}
			}
			for _, x := range []string{"alpha", "bravo", "charlie", "delta"} {
				if seen[x] != 1 {
					t.Errorf("moveOurs=%v tick %s: check %q is there %d times: %s", moveOurs, want, x, seen[x], texts(tk))
				}
			}
		}
	}
}

// bkeg-style helper: two clones edit one base, each in the store; the merge
// runs both ways round (ours/theirs and swapped), and the result of each is
// handed to check.
func mergeBoth(t *testing.T, s *Store, id string, a, b func(), check func(name string, tk Task, raw string, kept []Kept)) {
	t.Helper()
	path, base := crabFile(t, s, id)
	reset := func() {
		if e := os.WriteFile(path, []byte(base), 0o644); e != nil {
			t.Fatal(e)
		}
		s.Invalidate()
	}
	a()
	_, fa := crabFile(t, s, id)
	reset()
	b()
	_, fb := crabFile(t, s, id)
	reset()
	for _, swap := range []bool{false, true} {
		ours, theirs := fa, fb
		name := "A ours, B theirs"
		if swap {
			ours, theirs, name = fb, fa, "B ours, A theirs"
		}
		out, kept, e := MergeTask(id[:1]+"/"+id+".md", []byte(base), []byte(ours), []byte(theirs), MergeSide{})
		if e != nil {
			t.Fatalf("%s: %v", name, e)
		}
		check(name, Parse(id+".md", out).Task, string(out), kept)
	}
}

func eachOnce(t *testing.T, name string, tk Task, want ...string) {
	t.Helper()
	seen := map[string]int{}
	for _, a := range tk.Acceptance {
		seen[a.Text]++
	}
	for _, w := range want {
		if seen[w] != 1 {
			t.Errorf("%s: check %q is there %d times: %s", name, w, seen[w], texts(tk))
		}
	}
	if len(tk.Acceptance) != len(want) {
		t.Errorf("%s: %d checks, want %d: %s", name, len(tk.Acceptance), len(want), texts(tk))
	}
}

func TestMergeOfAMoveAndAnAddedCheckKeepsBoth(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie", "delta")
	mergeBoth(t, s, id,
		func() { s.MoveCheck(id, 4, 1, "delta") },
		func() { s.SetText(id, nil, []string{"echo"}) },
		func(name string, tk Task, raw string, _ []Kept) {
			eachOnce(t, name, tk, "alpha", "bravo", "charlie", "delta", "echo")
			if tk.Acceptance[0].Text != "delta" || tk.Acceptance[4].Text != "echo" {
				t.Errorf("%s: order %s, want the move kept and the new check last", name, texts(tk))
			}
		})
}

func TestMergeOfAMoveAndAStrikeKeepsTheStrikeOnItsCheck(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie", "delta")
	mergeBoth(t, s, id,
		func() { s.MoveCheck(id, 4, 1, "delta") },
		func() { s.Strike(id, 2, "not needed", "crab", false) },
		func(name string, tk Task, raw string, _ []Kept) {
			eachOnce(t, name, tk, "alpha", "bravo", "charlie", "delta")
			for _, a := range tk.Acceptance {
				if a.Struck != (a.Text == "bravo") {
					t.Errorf("%s: %q struck=%v: %s", name, a.Text, a.Struck, texts(tk))
				}
			}
		})
}

// A question asked there about check 2 (bravo) is about bravo here, where it
// is check 3 after the move.
func TestMergeOfAMoveAndAQuestionAboutAMovedCheckFollowsTheCheck(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie", "delta")
	if e := SetCoordinator(s.Root, "crab"); e != nil {
		t.Fatal(e)
	}
	mergeBoth(t, s, id,
		func() { s.MoveCheck(id, 4, 1, "delta") },
		func() { s.Ask(id, Question{What: "About bravo?", For: "jhf", Check: 2}, "crab") },
		func(name string, tk Task, raw string, _ []Kept) {
			eachOnce(t, name, tk, "alpha", "bravo", "charlie", "delta")
			open := OpenQuestions(tk)
			if len(open) != 1 || open[0].Check != 3 || tk.Fields["asked_check"] != "3" {
				t.Errorf("%s: open questions %+v asked_check %q, want one about check 3 (bravo)\n%s", name, open, tk.Fields["asked_check"], raw)
			}
		})
}

// A question asked before, about charlie, answered there by ticking charlie;
// here the checks moved: the answer and the tick both stay on charlie.
func TestMergeOfAMoveAndAnAnswerByTickingAMovedCheck(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie", "delta")
	if e := SetCoordinator(s.Root, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Ask(id, Question{What: "About charlie?", For: "jhf", Check: 3}, "crab"); e != nil {
		t.Fatal(e)
	}
	mergeBoth(t, s, id,
		func() { s.MoveCheck(id, 4, 1, "delta") },
		func() { s.Actor = "jhf"; s.Check(id, 3); s.Actor = "nautilus" },
		func(name string, tk Task, raw string, _ []Kept) {
			eachOnce(t, name, tk, "alpha", "bravo", "charlie", "delta")
			for _, a := range tk.Acceptance {
				if a.Checked != (a.Text == "charlie") {
					t.Errorf("%s: %q checked=%v: %s", name, a.Text, a.Checked, texts(tk))
				}
			}
			if len(OpenQuestions(tk)) != 0 || len(tk.Questions) != 1 || tk.Questions[0].Answer == nil {
				t.Errorf("%s: the question is not answered: %+v\n%s", name, tk.Questions, raw)
			}
		})
}

// Both moved: the board's order (theirs) wins, ours is kept in a note; every
// check is there once and carries its own state.
func TestMergeOfTwoMovesKeepsTheBoardsOrderAndEveryCheck(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie", "delta")
	if _, e := s.Check(id, 2); e != nil { // bravo ticked in the base
		t.Fatal(e)
	}
	mergeBoth(t, s, id,
		func() { s.MoveCheck(id, 4, 1, "delta") },
		func() { s.MoveCheck(id, 1, 4, "alpha") },
		func(name string, tk Task, raw string, kept []Kept) {
			eachOnce(t, name, tk, "alpha", "bravo", "charlie", "delta")
			for _, a := range tk.Acceptance {
				if a.Checked != (a.Text == "bravo") {
					t.Errorf("%s: %q checked=%v", name, a.Text, a.Checked)
				}
			}
			if len(kept) == 0 {
				t.Errorf("%s: two moves merged and nothing was kept in a note", name)
			}
		})
	// The board's order is the theirs side's: B-theirs gives bravo|charlie|delta|alpha.
	path, base := crabFile(t, s, id)
	_ = path
	s.MoveCheck(id, 4, 1, "delta")
	_, ours := crabFile(t, s, id)
	os.WriteFile(path, []byte(base), 0o644)
	s.Invalidate()
	s.MoveCheck(id, 1, 4, "alpha")
	_, theirs := crabFile(t, s, id)
	out, _, e := MergeTask(id[:1]+"/"+id+".md", []byte(base), []byte(ours), []byte(theirs), MergeSide{})
	if e != nil {
		t.Fatal(e)
	}
	if got := texts(Parse(id+".md", out).Task); got != "bravo|charlie|delta|alpha" {
		t.Errorf("the board's order did not win: %s", got)
	}
}

// Two checks with the same text are matched in the order they stand: no
// check is lost and the tick stays on the one it was put on.
func TestMergeOfAMoveAndATickWithTwoChecksOfOneTextKeepsAll(t *testing.T) {
	s, id := moveStore(t, "alpha", "alpha", "bravo")
	mergeBoth(t, s, id,
		func() { s.MoveCheck(id, 3, 1, "bravo") },
		func() { s.Check(id, 1) },
		func(name string, tk Task, raw string, _ []Kept) {
			if got := texts(tk); got != "bravo|alpha|alpha" {
				t.Errorf("%s: %s", name, got)
			}
			if !tk.Acceptance[1].Checked || tk.Acceptance[0].Checked || tk.Acceptance[2].Checked {
				t.Errorf("%s: ticks %+v, want only the first alpha", name, tk.Acceptance)
			}
		})
}

// The last check has no newline at the end of the file.
func TestMoveCheckOfTheLastCheckWithNoNewlineAtTheEndOfTheFile(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie")
	path, raw := crabFile(t, s, id)
	i := strings.Index(raw, "- [ ] charlie")
	raw = raw[:i] + "- [ ] charlie\n      charlie goes on\n"
	raw = strings.TrimSuffix(raw, "\n")
	if e := os.WriteFile(path, []byte(raw), 0o644); e != nil {
		t.Fatal(e)
	}
	s.Invalidate()
	if _, e := s.MoveCheck(id, 3, 1, "charlie"); e != nil {
		t.Fatal(e)
	}
	_, got := crabFile(t, s, id)
	if !strings.Contains(got, "- [ ] charlie\n      charlie goes on\n- [ ] alpha\n- [ ] bravo") {
		i := strings.Index(got, "## Acceptance")
		t.Errorf("the moved block or the line ends are wrong:\n%q", got[i:])
	}
	tk := Parse(id+".md", []byte(got)).Task
	if texts(tk) != "charlie|alpha|bravo" {
		t.Errorf("order %s", texts(tk))
	}
}

// A check whose text was edited on one side is still the same check beside a
// move on the other (paired by place when the text no longer matches).
func TestMergeOfAnEditedCheckAndAMoveKeepsEveryCheck(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie", "delta")
	mergeBoth(t, s, id,
		func() {
			path, raw := crabFile(t, s, id)
			os.WriteFile(path, []byte(strings.Replace(raw, "- [ ] charlie", "- [ ] charlie, reworded", 1)), 0o644)
			s.Invalidate()
		},
		func() { s.MoveCheck(id, 4, 1, "delta"); s.Check(id, 4) },
		func(name string, tk Task, raw string, kept []Kept) {
			// The tick and the new wording are one value changed on both
			// sides: the board's wins, the other is kept in a note.
			if len(tk.Acceptance) != 4 || tk.Acceptance[0].Text != "delta" || len(kept) == 0 {
				t.Errorf("%s: %s (kept %d)", name, texts(tk), len(kept))
			}
		})
}

// Two promoted checks moved on one side, a tick on the other: the promoted
// text is matched to its own check, not to the one that stands in its place.
func TestMergeOfPromotedChecksAndAMoveKeepsEachWordOnce(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie")
	mergeBoth(t, s, id,
		func() {
			s.Promote(id, 2)
			s.Promote(id, 3)
			s.MoveCheck(id, 3, 1, "charlie")
		},
		func() { s.Check(id, 2) },
		func(name string, tk Task, raw string, _ []Kept) {
			var w []string
			for _, a := range tk.Acceptance {
				w = append(w, checkWord(a.Text))
			}
			if got := strings.Join(w, "|"); got != "charlie|alpha|bravo" {
				t.Errorf("%s: %s", name, got)
			}
		})
}
