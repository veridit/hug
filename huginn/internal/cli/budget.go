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

// Guard the holder, not the person answering. Keep inspection and asking
// possible, and never scan PiG logs for an unbudgeted board.
func (a *App) budgetGate(ctx context.Context, s *session, ts []task.Task, cmd string) error {
	actor := s.s.Actor
	if cmd == "ask" || cmd == "show" || cmd == "wait" || cmd == "people" || cmd == "sync" {
		return nil
	}
	verified := false
	var spend []piglog.Spend
	loaded := false
	for _, t := range ts {
		if t.State != "doing" || t.Model == "human" || (t.Budget == "" && t.Estimate == "") {
			continue
		}
		if !verified && a.Agents != nil {
			verified = true
			ag, ok, err := a.Agents.Caller(ctx)
			if err != nil {
				return agentRefusal(ctx, cmd, t.ID, err)
			}
			if ok && ag.Name != "" {
				actor = ag.Name
			}
		}
		if actor == "" || !slices.Contains(t.Assignee, actor) {
			continue
		}
		if !loaded {
			spend = a.spends(s)
			loaded = true
		}
		report := budgetReport(t, piglog.Of(spend, t.ID))
		if report["stop"] != true {
			continue
		}
		to := "NAME"
		if people, _ := task.People(s.r.Dir); len(people) == 1 {
			to = people[0].Short
		}
		return &OperationError{Problem: fmt.Sprintf("%s: %s", t.ID, report["summary"]), Fix: fmt.Sprintf(`hug task ask %s --to %s "Spending alert. Should I stop or continue with a revised budget?"`, t.ID, to)}
	}
	return nil
}
