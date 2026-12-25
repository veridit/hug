package task

import (
	"strings"
	"testing"
	"time"
)

// sz4vk6: Jørgen moves an acceptance check. Checks are known by number, so
// the move names the text it saw, and what points at a check by number
// follows it in the same write.
func moveStore(t *testing.T, accept ...string) (*Store, string) {
	t.Helper()
	old := Now
	Now = func() time.Time { return time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { Now = old })
	s := &Store{Root: t.TempDir(), Actor: "jhf"}
	r, e := s.New(NewOptions{Title: "Moves", Goal: "G", Acceptance: accept, Type: "chore"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e := s.TakeAs(r.Task.ID, "nautilus", "claude-opus-5-5"); e != nil {
		t.Fatal(e)
	}
	return s, r.Task.ID
}

func texts(tk Task) string {
	var out []string
	for _, a := range tk.Acceptance {
		out = append(out, a.Text)
	}
	return strings.Join(out, "|")
}

func TestMoveCheckMovesItUpAndDownWithItsTickAndItsStrike(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie", "delta")
	if _, e := s.Check(id, 2); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Strike(id, 4, "not needed", "crab", false); e != nil {
		t.Fatal(e)
	}
	if _, e := s.MoveCheck(id, 4, 1, "delta"); e != nil {
		t.Fatalf("moving the struck check up: %v", e)
	}
	tk, raw := readTask(t, s, id)
	if got := texts(tk); got != "delta|alpha|bravo|charlie" {
		t.Fatalf("after moving 4 to 1: %s\n%s", got, raw)
	}
	if !tk.Acceptance[0].Struck || tk.Acceptance[0].Reason != "not needed" || !tk.Acceptance[2].Checked {
		t.Fatalf("the strike or the tick did not move with its check: %+v\n%s", tk.Acceptance, raw)
	}
	if _, e := s.MoveCheck(id, 1, 4, "delta"); e != nil {
		t.Fatalf("moving it back down: %v", e)
	}
	tk, raw = readTask(t, s, id)
	if got := texts(tk); got != "alpha|bravo|charlie|delta" {
		t.Fatalf("after moving 1 to 4: %s\n%s", got, raw)
	}
	if !tk.Acceptance[1].Checked || !tk.Acceptance[3].Struck {
		t.Fatalf("state lost on the way back: %+v", tk.Acceptance)
	}
}

func TestMoveCheckRefusesACheckThatHasChangedAndWritesNothing(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie")
	before := rawTask(t, s, id)
	_, e := s.MoveCheck(id, 2, 1, "charlie")
	if e == nil {
		t.Fatal("check 2 reads bravo; a move that expected charlie was done")
	}
	for _, want := range []string{"bravo", "charlie", "hug task show " + id} {
		if !strings.Contains(e.Error()+" "+errFix(e), want) {
			t.Errorf("the refusal does not name %q: %v / fix %q", want, e, errFix(e))
		}
	}
	if after := rawTask(t, s, id); after != before {
		t.Errorf("a refused move wrote the file:\n%s", after)
	}
	for _, c := range []struct {
		n, to  int
		expect string
	}{{0, 1, "alpha"}, {4, 1, "alpha"}, {1, 0, "alpha"}, {1, 4, "alpha"}, {1, 2, ""}} {
		if _, e := s.MoveCheck(id, c.n, c.to, c.expect); e == nil {
			t.Errorf("MoveCheck(%d, %d, %q) was accepted", c.n, c.to, c.expect)
		}
	}
	if after := rawTask(t, s, id); after != before {
		t.Errorf("a refused move wrote the file:\n%s", after)
	}
}

func errFix(e error) string {
	if te, ok := e.(*Error); ok {
		return te.Fix
	}
	return ""
}

// A move to where the check already is changes nothing and says so by not
// writing; a prefix of the text is enough to name the check.
func TestMoveCheckToItsOwnPlaceWritesNothingAndAPrefixNamesTheCheck(t *testing.T) {
	s, id := moveStore(t, "alpha one", "bravo two")
	before := rawTask(t, s, id)
	r, e := s.MoveCheck(id, 2, 2, "bravo")
	if e != nil || r.Changed {
		t.Fatalf("a move to its own place: changed=%v err=%v", r.Changed, e)
	}
	if rawTask(t, s, id) != before {
		t.Fatal("a move to its own place wrote the file")
	}
	if _, e := s.MoveCheck(id, 2, 1, "bravo"); e != nil {
		t.Fatalf("a prefix of the text did not name the check: %v", e)
	}
}

func TestMoveCheckCarriesTheOpenQuestionsAndLeavesTheRecord(t *testing.T) {
	s, id := moveStore(t, "alpha", "bravo", "charlie", "delta")
	if e := SetCoordinator(s.Root, "crab"); e != nil {
		t.Fatal(e)
	}
	if _, e := s.CheckWith(id, 4, "delta holds, shown by a test"); e != nil {
		t.Fatal(e)
	}
	for _, q := range []Question{{What: "About bravo?", For: "jhf", Check: 2}, {What: "About charlie?", For: "jhf", Check: 3}, {What: "About none?", For: "jhf"}} {
		if _, e := s.Ask(id, q, "crab"); e != nil {
			t.Fatal(e)
		}
	}
	// charlie (3) goes to the top: alpha and bravo shift down by one.
	if _, e := s.MoveCheck(id, 3, 1, "charlie"); e != nil {
		t.Fatal(e)
	}
	tk, raw := readTask(t, s, id)
	got := map[string]int{}
	for _, q := range OpenQuestions(tk) {
		got[q.Text] = q.Check
	}
	if got["About charlie?"] != 1 || got["About bravo?"] != 3 || got["About none?"] != 0 {
		t.Fatalf("open questions after moving charlie to the top: %v\n%s", got, raw)
	}
	if tk.Fields["asked_check"] != "3" {
		t.Errorf("asked_check (the oldest open question, about bravo) is %q, want 3\n%s", tk.Fields["asked_check"], raw)
	}
	if !strings.Contains(raw, "check 4: delta holds, shown by a test") {
		t.Errorf("the evidence note of the record was changed:\n%s", raw)
	}
	if !strings.Contains(raw, "moved check 3 to 1") || !strings.Contains(raw, "checks 1-2 are now 2-3") {
		t.Errorf("History does not say what moved, with the shift:\n%s", raw)
	}
	// The person asked ticks the check the question is about: charlie is 1.
	s.Actor = "jhf"
	if _, e := s.Check(id, 1); e != nil {
		t.Fatal(e)
	}
	tk, raw = readTask(t, s, id)
	for _, q := range tk.Questions {
		if q.Text == "About charlie?" && q.Answer == nil {
			t.Errorf("ticking the moved check did not answer its question\n%s", raw)
		}
		if q.Text == "About bravo?" && q.Answer != nil {
			t.Errorf("ticking charlie answered the question about bravo\n%s", raw)
		}
	}
}
