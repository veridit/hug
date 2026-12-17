package cli

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piglog"
)

var usdAmount = regexp.MustCompile(`^[0-9]{1,9}(\.[0-9]{1,2})?$`)

// Validate all amounts before the first write, including a multi-field set.
func parseAmounts(f flags) error {
	for _, k := range []string{"estimate", "budget"} {
		if !f.has(k) {
			continue
		}
		s := strings.TrimPrefix(f.get(k), "$")
		n, err := strconv.ParseFloat(s, 64)
		if len(f.values[k]) != 1 || !usdAmount.MatchString(s) || err != nil || n <= 0 {
			return usage("--"+k+" needs a positive USD amount with at most two decimals", "hug task "+f.cmd+" --help")
		}
		f.values[k] = []string{fmt.Sprintf("%.2f", n)}
	}
	return nil
}

// Keep the original estimate independent of the budget. Only ticked,
// applicable checks measure progress. No extrapolation before the first tick.
func budgetReport(t task.Task, rows []piglog.Spend) Reply {
	if t.Estimate == "" && t.Budget == "" {
		return nil
	}
	estimate, _ := strconv.ParseFloat(t.Estimate, 64)
	budget, _ := strconv.ParseFloat(t.Budget, 64)
	_, total := piglog.Sum(rows)
	r := Reply{"spent": total.Cost}
	label := func(n float64) string {
		if n == 0 {
			return "not set"
		}
		return money(n)
	}
	done, count := 0, 0
	for _, c := range t.Acceptance {
		if !c.Struck {
			count++
			if c.Checked {
				done++
			}
		}
	}
	projected := 0.0
	projection := "pending"
	if done > 0 && len(rows) > 0 {
		projected = total.Cost * float64(count) / float64(done)
		projection = money(projected)
		r["projection"] = projected
	}
	spent := "no PiG calls recorded"
	if len(rows) > 0 {
		spent = money(total.Cost)
	}
	summary := fmt.Sprintf("estimate %s, spent %s, projection %s, budget %s (PiG logs)", label(estimate), spent, projection, label(budget))
	// Ignore floating point addition noise at the exact threshold.
	over := func(a, b float64) bool { return b > 0 && a-b > math.Max(1, b)*1e-12 }
	reason := ""
	if over(total.Cost, budget) {
		reason = "over budget"
	} else if over(projected, 1.5*estimate) && (!t.RevisedBudget || over(projected, budget)) {
		reason = "projection exceeds 1.5x estimate"
	}
	if reason != "" {
		r["stop"] = true
		summary = reason + ": stop and ask: " + summary
	}
	r["summary"] = summary
	return r
}

// verifiedActor is who runs this command: the verified PiG or Antigravity
// name when hug finds one, else the name the command gives (HUG_USER, --as,
// the harness session). Without a verified session the guard is only as
// strong as that name (finch's review of 56481f37, S5).
func (a *App) verifiedActor(ctx context.Context, s *session) (string, error) {
	actor := s.s.Actor
	if a.Agents != nil {
		ag, ok, err := a.Agents.Caller(ctx)
		if err != nil {
			return "", err
		}
		if ok && ag.Name != "" {
			actor = ag.Name
		}
	}
	return actor, nil
}

// stoppedTasks are the doing tasks actor holds that are over budget or
// projected over 1.5x the estimate, whatever their stage, and whether each
// is parked: in wait, asked or review. A person's own take is never
// stopped.
func (a *App) stoppedTasks(s *session, ts []task.Task, actor string) (stopped []task.Task, parked map[string]bool) {
	parked = map[string]bool{}
	var spend []piglog.Spend
	loaded := false
	for _, t := range ts {
		if t.State != "doing" || t.Model == "human" || (t.Budget == "" && t.Estimate == "") || !slices.Contains(t.Assignee, actor) {
			continue
		}
		if !loaded {
			spend = a.spends(s)
			loaded = true
		}
		if report := budgetReport(t, piglog.Of(spend, t.ID)); report["stop"] == true {
			stopped = append(stopped, t)
			if st := task.Stage(t, ts); st == "waiting" || st == "asked" || st == "review" {
				parked[t.ID] = true
			}
		}
	}
	return stopped, parked
}

// stoppedMay says what a stopped holder may still do (finch's call 2,
// Jørgen 2026-12-17): read anything but next, ask, wait, answer on any task,
// a handover note on a stopped task, and give a stopped task back (set
// --state todo, no other field). Ticks, strikes, done, take, next and other
// writes wait for the answer. onStopped: the command names a stopped task.
func stoppedMay(cmd string, f flags, onStopped bool) bool {
	if cmd != "next" && readOnly[cmd] {
		return true
	}
	switch cmd {
	case "ask", "wait", "answer", "people", "sync", "resume":
		return true
	case "note":
		return onStopped
	case "set":
		if !onStopped || f.get("state") != "todo" {
			return false
		}
		for k := range f.values {
			if k != "state" && k != "json" && k != "as" && k != "model" {
				return false
			}
		}
		return true
	}
	return false
}

// budgetGate stops the holder of a task over its budget until someone else
// revises the budget (z64afg). Parking the task (wait, ask, review) frees
// the holder's other tasks, never the stopped task itself (finch's
// re-review of 2fc85e49, M2). Never scans PiG logs on a board without a
// budgeted doing task.
func (a *App) budgetGate(ctx context.Context, s *session, ts []task.Task, cmd string, f flags) error {
	budgeted := false
	for _, t := range ts {
		budgeted = budgeted || t.State == "doing" && (t.Budget != "" || t.Estimate != "")
	}
	if !budgeted {
		return nil
	}
	actor, err := a.verifiedActor(ctx, s)
	if err != nil {
		return agentRefusal(ctx, cmd, "", err)
	}
	if actor == "" {
		return nil
	}
	stopped, parked := a.stoppedTasks(s, ts, actor)
	if len(stopped) == 0 {
		return nil
	}
	var target *task.Task
	if len(f.args) > 0 {
		if t, err := task.Resolve(ts, f.args[0]); err == nil {
			for i := range stopped {
				if stopped[i].ID == t.ID {
					target = &stopped[i]
				}
			}
		}
	}
	if target == nil {
		// Another task, or none named: only a stopped task that is not
		// parked holds it.
		for i := range stopped {
			if !parked[stopped[i].ID] {
				target = &stopped[i]
				break
			}
		}
		if target == nil || stoppedMay(cmd, f, false) {
			return nil
		}
	} else if stoppedMay(cmd, f, true) {
		return nil
	}
	report := budgetReport(*target, piglog.Of(a.spends(s), target.ID))
	return &OperationError{Problem: fmt.Sprintf("%s: %s", target.ID, report["summary"]), Fix: askFix(s, target.ID)}
}

func askFix(s *session, id string) string {
	to := "NAME"
	if people, _ := task.People(s.r.Dir); len(people) == 1 {
		to = people[0].Short
	}
	return fmt.Sprintf(`hug task ask %s --to %s "Spending alert. Should I stop or continue with a revised budget?"`, id, to)
}

// budgetSetGuard refuses a budget change by a name that holds or held the
// task while it had a budget or an estimate, in any state: the limit is
// someone else's to set (Jørgen's call 1; finch's review of 56481f37 M2,
// re-review of 2fc85e49 M3: give back, set, take again). A person's own
// take, and a person on the board, are exempt.
func (a *App) budgetSetGuard(ctx context.Context, s *session, ts []task.Task, ref string) error {
	t, err := task.Resolve(ts, ref)
	if err != nil {
		return nil
	}
	actor, err := a.verifiedActor(ctx, s)
	if err != nil {
		return agentRefusal(ctx, "set", t.ID, err)
	}
	if actor == "" || t.Model == "human" && slices.Contains(t.Assignee, actor) {
		return nil
	}
	held := slices.Contains(t.HeldBy, actor) || t.State == "doing" && slices.Contains(t.Assignee, actor)
	if !held {
		return nil
	}
	if people, _ := task.People(s.r.Dir); slices.ContainsFunc(people, func(p task.Person) bool { return p.Short == actor }) {
		return nil
	}
	return &OperationError{Problem: t.ID + ": " + actor + " holds or held this task, so it cannot change its own budget; nothing changed", Fix: askFix(s, t.ID)}
}
