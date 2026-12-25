package cli

import "testing"

// C1c: stopped; give back; name yourself a person; set the budget; take again.
func TestFinch3PeopleAfterGiveBack(t *testing.T) {
	t.Parallel()
	for _, verified := range []bool{false, true} {
		a, one, _ := costBoard(t)
		if verified {
			a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
		}
		f3(t, a, "take", one, "--estimate", "80", "--budget", "90", "--model", "m")
		f3(t, a, "check", one, "1", "evidence here")
		f3(t, a, "set", one, "--state", "todo")
		p := f3(t, a, "people", "add", "tester", "tester@example.org")
		s := f3(t, a, "set", one, "--budget", "100000")
		f3(t, a, "take", one, "--model", "m")
		c := f3(t, a, "check", one, "1", "evidence here")
		d := f3(t, a, "done", one, "--reflect", "nothing")
		est3(t, a, one)
		if p == 0 && s == 0 && c == 0 {
			t.Errorf("verified=%v: past holder named itself a person, raised its budget, took again, ticked, done code %d", verified, d)
		}
	}
}

// C1d: not stopped yet: the holder names itself a person and raises its budget.
func TestFinch3PeopleBeforeStop(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--estimate", "200", "--budget", "95", "--model", "m")
	s0 := f3(t, a, "set", one, "--budget", "100000")
	p := f3(t, a, "people", "add", "tester", "tester@example.org")
	s := f3(t, a, "set", one, "--budget", "100000")
	est3(t, a, one)
	if s0 != 0 && p == 0 && s == 0 {
		t.Errorf("holder named itself a person and raised its own budget")
	}
}

// C2c: stopped by projection; give back; tick the rest while todo; take; done.
func TestFinch3GiveBackTickDone(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "set", one, "--accept", "second item")
	execute(t, a, "take", one, "--estimate", "100")
	f3(t, a, "check", one, "1", "evidence here")
	est3(t, a, one)
	s0 := f3(t, a, "check", one, "2", "evidence here")
	f3(t, a, "set", one, "--state", "todo")
	c2 := f3(t, a, "check", one, "2", "evidence here")
	f3(t, a, "take", one)
	d := f3(t, a, "done", one, "--reflect", "nothing")
	est3(t, a, one)
	if s0 != 0 && c2 == 0 && d == 0 {
		t.Errorf("stopped by projection: gave back, ticked while todo, took again, done; nobody answered")
	}
}

// C4b: the holder, not yet stopped, raises the budget with edit.
func TestFinch3EditBeforeStop(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	f3(t, a, "take", one, "--estimate", "200", "--budget", "95", "--model", "m")
	useEditor(t, a, `budget: "95.00"`, `budget: "100000.00"`)
	e := f3(t, a, "edit", one)
	est3(t, a, one)
	t.Logf("edit code %d", e)
}
