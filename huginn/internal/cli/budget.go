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
// projected over 1.5x the estimate and still active: a task parked with
// wait or a question has done what the stop asks (finch's call 3), and one
// in review is the reviewer's. A person's own take is never stopped.
func (a *App) stoppedTasks(s *session, ts []task.Task, actor string) []task.Task {
	var out []task.Task
	var spend []piglog.Spend
	loaded := false
	for _, t := range ts {
		if t.State != "doing" || t.Model == "human" || (t.Budget == "" && t.Estimate == "") || !slices.Contains(t.Assignee, actor) {
			continue
		}
		if st := task.Stage(t, ts); st == "waiting" || st == "asked" || st == "review" {
			continue
		}
		if !loaded {
			spend = a.spends(s)
			loaded = true
		}
		if report := budgetReport(t, piglog.Of(spend, t.ID)); report["stop"] == true {
			out = append(out, t)
		}
	}
	return out
}

// stoppedMay says what a stopped holder may still do (finch's call 2,
// Jørgen 2026-12-17): read anything but next, ask, wait, answer on any task,
// a handover note on a stopped task, and give a stopped task back (set
// --state todo, no other field). Ticks, done, take, next and other writes
// wait for the answer.
func stoppedMay(cmd string, f flags, ts []task.Task, stopped []task.Task) bool {
	if cmd != "next" && readOnly[cmd] {
		return true
	}
	switch cmd {
	case "ask", "wait", "answer", "people", "sync", "resume":
		return true
	}
	onStopped := false
	if len(f.args) > 0 {
		if t, err := task.Resolve(ts, f.args[0]); err == nil {
			for _, st := range stopped {
				onStopped = onStopped || st.ID == t.ID
			}
		}
	}
	switch cmd {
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

// budgetGate stops the holder of a task over its budget until it asks
// (z64afg). Never scans PiG logs on a board without a budgeted doing task.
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
	stopped := a.stoppedTasks(s, ts, actor)
	if len(stopped) == 0 || stoppedMay(cmd, f, ts, stopped) {
		return nil
	}
	t := stopped[0]
	report := budgetReport(t, piglog.Of(a.spends(s), t.ID))
	return &OperationError{Problem: fmt.Sprintf("%s: %s", t.ID, report["summary"]), Fix: askFix(s, t.ID)}
}

func askFix(s *session, id string) string {
	to := "NAME"
	if people, _ := task.People(s.r.Dir); len(people) == 1 {
		to = people[0].Short
	}
	return fmt.Sprintf(`hug task ask %s --to %s "Spending alert. Should I stop or continue with a revised budget?"`, id, to)
}

// budgetSetGuard refuses a budget change on a doing task by one of its
// holders: the limit is someone else's to raise (finch's review of
// 56481f37, M2). A person's own take is exempt.
func (a *App) budgetSetGuard(ctx context.Context, s *session, ts []task.Task, ref string) error {
	t, err := task.Resolve(ts, ref)
	if err != nil || t.State != "doing" || t.Model == "human" {
		return nil
	}
	actor, err := a.verifiedActor(ctx, s)
	if err != nil {
		return agentRefusal(ctx, "set", t.ID, err)
	}
	if actor != "" && slices.Contains(t.Assignee, actor) {
		return &OperationError{Problem: t.ID + ": " + actor + " holds this task, so it cannot change its own budget; nothing changed", Fix: askFix(s, t.ID)}
	}
	return nil
}
