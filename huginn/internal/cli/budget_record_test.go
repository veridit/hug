package cli

import (
	"regexp"
	"strings"
	"testing"
)

// 1a8gpv: a stop refuses new work, never the record of work done. costBoard
// puts $94 on one; four checks make a projection of 94 x 4 / ticked.

func fourChecks(t *testing.T, a *App, one string, take ...string) {
	t.Helper()
	for _, s := range []string{"second item", "third item", "fourth item"} {
		execute(t, a, "set", one, "--accept", s)
	}
	execute(t, a, append([]string{"take", one}, take...)...)
}

// recordPasses runs the record of work done on the stopped task one, and
// refuses the new work, whichever stop holds.
func recordPasses(t *testing.T, a *App, one, two string) {
	t.Helper()
	stopped(t, a, "next")
	stopped(t, a, "take", two)
	stopped(t, a, "set", one, "--priority", "high")
	allowed(t, a, "check", one, "3", "evidence for three")
	allowed(t, a, "strike", one, "4", "--reason", "not needed after all")
	allowed(t, a, "note", one, "work goes on")
	allowed(t, a, "new", "A defect found on the way", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")
	allowed(t, a, "review", one, "--by", "crab", "--as", "sheep")
}

// Projection stop: $94 spent, estimate $100, 2 of 4 ticked: projection $188.
func TestBudgetProjectionStopRefusesOnlyNewWork(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	fourChecks(t, a, one, "--estimate", "100")
	execute(t, a, "check", one, "1", "evidence here")
	allowed(t, a, "next") // one tick: no evidence for a projection
	execute(t, a, "check", one, "2", "evidence here")
	if _, out := runText(a, "show", one); !strings.Contains(out, "projection exceeds 1.5x estimate") {
		t.Fatalf("not stopped by the projection:\n%s", out)
	}
	recordPasses(t, a, one, two)
}

func TestBudgetOverBudgetStopRefusesOnlyNewWork(t *testing.T) {
	t.Parallel()
	a, one, two := costBoard(t)
	fourChecks(t, a, one, "--budget", "90")
	execute(t, a, "check", one, "1", "evidence here")
	execute(t, a, "check", one, "2", "evidence here")
	if _, out := runText(a, "show", one); !strings.Contains(out, "over budget: stop and ask") {
		t.Fatalf("not over budget:\n%s", out)
	}
	recordPasses(t, a, one, two)
}

// done records work that is reviewed: it passes under both stops (crab).
func TestBudgetDonePassesUnderBothStops(t *testing.T) {
	t.Parallel()
	for _, flag := range [][]string{{"--estimate", "100"}, {"--budget", "90"}} {
		a, one, _ := costBoard(t)
		fourChecks(t, a, one, flag...)
		for _, n := range []string{"1", "2", "3", "4"} {
			if n == "3" {
				stopped(t, a, "next")
			}
			allowed(t, a, "check", one, n, "evidence for "+n)
		}
		allowed(t, a, "done", one, "--reflect", "fine")
	}
}

// 88zt0k: one tick of four is no projection.
func TestBudgetOneTickIsNoProjection(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	fourChecks(t, a, one, "--estimate", "70")
	allowed(t, a, "check", one, "1", "evidence here")
	allowed(t, a, "next")
	allowed(t, a, "note", one, "still going")
}

// The stop's fix line names the budget that lifts it, strictly above spent
// and projection, and setting it by someone else clears the stop.
func TestBudgetStopFixNamesTheAmountThatLifts(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		flag []string
		want string
	}{{[]string{"--estimate", "100"}, "189"}, {[]string{"--budget", "90"}, "189"}} {
		a, one, _ := costBoard(t)
		fourChecks(t, a, one, c.flag...)
		execute(t, a, "check", one, "1", "evidence here")
		execute(t, a, "check", one, "2", "evidence here")
		_, out := runText(a, "next")
		m := regexp.MustCompile(`hug task set ` + one + ` --budget (\d+)`).FindStringSubmatch(out)
		if m == nil || m[1] != c.want || !strings.Contains(out, "fix: hug task ask "+one) {
			t.Fatalf("want the amount %s in the fix:\n%s", c.want, out)
		}
		a.Env["HUG_USER"] = "other"
		execute(t, a, "set", one, "--budget", m[1])
		a.Env["HUG_USER"] = "tester"
		allowed(t, a, "next")
	}
}

// A projection from one tick is no reason to ask for more money: over budget
// at one tick, the amount lifts the spent money only.
func TestBudgetStopFixIgnoresAOneTickProjection(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	fourChecks(t, a, one, "--budget", "90")
	execute(t, a, "check", one, "1", "evidence here")
	if _, out := runText(a, "next"); !strings.Contains(out, "hug task set "+one+" --budget 95\"") {
		t.Fatalf("want 95 (spent 94 + 1), not the projection of one tick:\n%s", out)
	}
}

// Money for a task is the coordinator's to decide: the alert goes to it, and
// to the one person only when the coordinator is the one stopped.
func TestBudgetStopAsksTheCoordinator(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ coordinator, to string }{{"crab", "crab"}, {"tester", "jhf"}} { // tester is the stopped actor
		a, one, _ := costBoard(t)
		execute(t, a, "people", "add", "jhf", "jhf@example.org")
		execute(t, a, "coordinator", c.coordinator)
		execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
		if _, out := runText(a, "next"); !strings.Contains(out, "fix: hug task ask "+one+" --to "+c.to+" ") {
			t.Fatalf("coordinator %s: the alert should go to %s:\n%s", c.coordinator, c.to, out)
		}
	}
}
