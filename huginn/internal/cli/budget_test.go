package cli

import (
	"strings"
	"testing"
)

func TestBudgetStopAndRecovery(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t) // $94 on one
	execute(t, a, "take", one, "--estimate", "$80", "--budget", "90.00")
	if code, out := runText(a, "next"); code == 0 || !strings.Contains(out, "over budget: stop and ask") || !strings.Contains(out, "fix: hug task ask "+one) {
		t.Fatalf("guard %d %s", code, out)
	}
	if code, out := runText(a, "show", one); code != 0 || !strings.Contains(out, "estimate $80.00, spent $94.00, projection pending, budget $90.00") || !strings.Contains(out, "stop and ask") {
		t.Fatalf("show %d %s", code, out)
	}
	a.Env["HUG_USER"] = "other"
	execute(t, a, "next")
	execute(t, a, "set", one, "--budget", "100")
	a.Env["HUG_USER"] = "tester"
	execute(t, a, "check", one, "1", "evidence for check")
	if code, out := runText(a, "show", one); code != 0 || !strings.Contains(out, "projection $94.00, budget $100.00") {
		t.Fatalf("show %d %s", code, out)
	}
	if code, _ := runText(a, "take", one, "--estimate", "99"); code == 0 {
		t.Fatal("estimate overwritten")
	}
}

func TestBudgetProjection(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "set", one, "--accept", "second item")
	execute(t, a, "set", one, "--accept", "third item")
	execute(t, a, "set", one, "--accept", "fourth item")
	execute(t, a, "take", one, "--estimate", "100")
	execute(t, a, "check", one, "1", "evidence here")
	execute(t, a, "check", one, "2", "evidence here")
	if code, out := runText(a, "next"); code == 0 || !strings.Contains(out, "projection $188.00") || !strings.Contains(out, "stop and ask") {
		t.Fatalf("projection %d %s", code, out)
	}
	a.Env["HUG_USER"] = "other"
	execute(t, a, "set", one, "--budget", "190")
	a.Env["HUG_USER"] = "tester"
	execute(t, a, "next")
	if _, out := runText(a, "show", one); !strings.Contains(out, "estimate $100.00") || strings.Contains(out, "stop and ask") {
		t.Fatal(out)
	}
}

func TestBudgetVerifiedAgent(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--budget", "93.99")
	a.Env["HUG_USER"] = ""
	a.Agents = &fakeAgents{caller: &Agent{Harness: "pig", Name: "tester"}}
	if code, out := runText(a, "next"); code == 0 || !strings.Contains(out, "over budget: stop and ask") {
		t.Fatal(out)
	}
}

func TestBudgetRejectsInvalidAmounts(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	for _, v := range []string{"0", "NaN", "-1", "1e9", ".001", "1.234", "$$5", "Inf"} {
		if code, out := runText(a, "take", one, "--estimate", v); code == 0 || !strings.Contains(out, "fix:") {
			t.Fatalf("%q: %d %s", v, code, out)
		}
	}
}
