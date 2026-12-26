package cli

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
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
func budgetReport(t task.Task, rows []piglog.Spend, people []task.Person) Reply {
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
	done, count := t.AgentProgress(people) // checks for a person are not the agent's cost (29zwey)
	projected := 0.0
	projection := "pending"
	if done > 0 && len(rows) > 0 {
		projection = money(total.Cost * float64(count) / float64(done))
		r["projection"] = total.Cost * float64(count) / float64(done)
		// One tick is no evidence of the pace: the projection informs and
		// stops nothing before the second (1a8gpv). Spent still floors it.
		if done >= 2 {
			projected = total.Cost * float64(count) / float64(done)
		}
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
	} else if floor := math.Max(projected, total.Cost); over(floor, 1.5*estimate) && (!t.RevisedBudget || over(floor, budget)) {
		reason = "projection exceeds 1.5x estimate"
	}
	if reason != "" {
		r["stop"] = true
		r["lift"] = math.Max(projected, total.Cost)
		summary = reason + ": stop and ask: " + summary
	}
	r["summary"] = summary
	return r
}

// verifiedActor is who runs this command: the verified PiG or Antigravity
// name when hug finds one (agent true), else the name the command gives
// (HUG_USER, --as, the harness session). Without a verified session the
// guard is only as strong as that name (finch's review of 56481f37, S5).
func (a *App) verifiedActor(ctx context.Context, s *session) (actor string, agent bool, err error) {
	actor = s.s.Actor
	if a.Agents != nil {
		ag, ok, err := a.Agents.Caller(ctx)
		if err != nil {
			return "", false, err
		}
		if ok && ag.Name != "" {
			return ag.Name, true, nil
		}
	}
	return actor, false, nil
}

// holds says actor holds or held t, the one rule every budget guard uses
// (finch's re-reviews of 2fc85e49 and 2d10f10f): its assignee while doing,
// or a name in held_by, whatever the task's state now.
func holds(t task.Task, actor string) bool {
	return actor != "" && (slices.Contains(t.HeldBy, actor) || t.State == "doing" && slices.Contains(t.Assignee, actor))
}

// personExempt says actor may set the budget of a task it holds or held: a
// person's own take, or a person on the board, and never a session hug
// verifies as an agent (an agent does not become a person by its own word,
// finch's re-review of 2d10f10f, M1).
func personExempt(s *session, t task.Task, actor string, agent bool) bool {
	if agent {
		return false
	}
	if t.Model == "human" && slices.Contains(t.Assignee, actor) {
		return true
	}
	people, _ := task.People(s.r.Dir)
	return slices.ContainsFunc(people, func(p task.Person) bool { return p.Short == actor })
}

// stoppedTasks are the open tasks actor holds or held (holds) that are over
// budget or projected over 1.5x the estimate, whatever their state and
// stage, and whether each is parked: given back (todo) or in wait, asked or
// review, or approved and landing (29zwey: its work is done and its money
// spent), or held now by someone else (actor is only in held_by: its other
// work is free, finch's re-review of 8b476285, M1). A person's own take is
// never stopped, also once given back (call 2 of that review); agent: the
// session is one hug verifies as an agent, never a person.
func (a *App) stoppedTasks(s *session, ts []task.Task, actor string, agent bool) (stopped []task.Task, parked map[string]bool) {
	parked = map[string]bool{}
	var spend []piglog.Spend
	loaded := false
	people, _ := task.People(s.r.Dir)
	for _, t := range ts {
		person := personExempt(s, t, actor, agent) || t.Model == "human" && t.State == "todo" && !agent
		if (t.State != "doing" && t.State != "todo") || person || (t.Budget == "" && t.Estimate == "") || !holds(t, actor) {
			continue
		}
		if !loaded {
			spend = a.spends(s)
			loaded = true
		}
		if report := budgetReport(t, piglog.Of(spend, t.ID), people); report["stop"] == true {
			stopped = append(stopped, t)
			if st := task.Stage(t, ts); t.State != "doing" || !slices.Contains(t.Assignee, actor) || st == "waiting" || st == "asked" || st == "review" || st == "landing" {
				parked[t.ID] = true
			}
		}
	}
	return stopped, parked
}

// stoppedMay says what a stopped holder may still do (finch's call 2,
// Jørgen 2026-12-17; 1a8gpv, crab): read anything but next, ask, wait, answer
// and file a new task on any task, and on the stopped task the record of work
// done: note, tick, strike, review, done (on any task, 29zwey), and give it back (set --state todo,
// no other field). A stop refuses new work only: take, next, edit and other
// writes wait for the answer. onStopped: the command names a stopped
// task. people add is not here: an agent's word does not make it a person;
// a bare people lists the names to ask.
func stoppedMay(cmd string, f flags, onStopped bool) bool {
	if cmd != "next" && readOnly[cmd] {
		return true
	}
	switch cmd {
	case "ask", "wait", "answer", "sync", "resume", "new":
		return true
	case "people":
		return len(f.args) == 0
	case "note", "check", "strike", "review", "done":
		// Writing down finished work is not new spending: on the stopped task
		// and on any other (29zwey). Take, next, edit and set stay refused.
		return true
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

// budgetGate stops whoever holds or held a task over its budget until
// someone else revises the budget (z64afg), in every state: given back, a
// past holder still may not tick, strike, edit, take or close it (finch's
// re-review of 2d10f10f, M2). Parking the task (give back, wait, ask, a
// review someone else asked) frees the holder's other tasks, never the
// stopped one. Never scans PiG logs on a board without a budgeted task
// someone holds or held.
func (a *App) budgetGate(ctx context.Context, s *session, ts []task.Task, cmd string, f flags) error {
	budgeted := false
	for _, t := range ts {
		budgeted = budgeted || (t.State == "doing" || t.State == "todo" && len(t.HeldBy) > 0) && (t.Budget != "" || t.Estimate != "")
	}
	if !budgeted {
		return nil
	}
	actor, agent, err := a.verifiedActor(ctx, s)
	if err != nil {
		return agentRefusal(ctx, cmd, "", err)
	}
	if actor == "" {
		return nil
	}
	stopped, parked := a.stoppedTasks(s, ts, actor, agent)
	if len(stopped) == 0 {
		return nil
	}
	// A stopped name may not make itself a person (people add), parked or
	// not: a person on the board is never stopped (finch's re-review of
	// 604bb5fd, S1, and of 2d10f10f, M1). A bare people is a read and
	// passes (stoppedMay; finch's verdict 6, S1).
	if cmd == "people" && len(f.args) > 0 {
		people, _ := task.People(s.r.Dir)
		report := budgetReport(stopped[0], piglog.Of(a.spends(s), stopped[0].ID), people)
		return &OperationError{Problem: fmt.Sprintf("%s: %s", stopped[0].ID, report["summary"]), Fix: askFix(s, stopped[0].ID, actor)}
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
	} else if stoppedMay(cmd, f, true) && (cmd != "set" || slices.Contains(target.Assignee, actor)) {
		// set --state todo gives back only a task actor holds now (finch's
		// re-review of 604bb5fd, S3).
		return nil
	}
	people, _ := task.People(s.r.Dir)
	report := budgetReport(*target, piglog.Of(a.spends(s), target.ID), people)
	return &OperationError{Problem: fmt.Sprintf("%s: %s", target.ID, report["summary"]), Fix: stopFix(s, *target, report, actor)}
}

// stopFix is askFix with the amount that lifts the stop (1a8gpv): the next
// whole dollar above both the spent money and the projection, so the budget
// someone else sets clears budgetReport's stop. No dollar sign: the line is
// pasted into a shell.
func stopFix(s *session, t task.Task, report Reply, actor string) string {
	spent, _ := report["spent"].(float64)
	projected, _ := report["projection"].(float64)
	lift, _ := report["lift"].(float64) // spent, or the projection when two ticks make it one
	amount := int64(math.Floor(lift)) + 1
	budget := "not set"
	if t.Budget != "" {
		budget = t.Budget
	}
	return fmt.Sprintf(`hug task ask %s --to %s "Spending alert: spent %.2f USD of budget %s, projection %.2f USD. To continue: hug task set %s --budget %d"`, t.ID, askTo(s, actor), spent, budget, projected, t.ID, amount)
}

// askFix names the one person to ask when the board has one besides actor
// (a stopped agent must not be told to ask itself), else NAME.
func askFix(s *session, id, actor string) string {
	return fmt.Sprintf(`hug task ask %s --to %s "Spending alert. Should I stop or continue with a revised budget?"`, id, askTo(s, actor))
}

// askTo is who decides money for a task (1a8gpv, crab): the board's
// coordinator when there is one and it is not the actor, else the board's one
// other person, else NAME.
func askTo(s *session, actor string) string {
	if c, _ := task.Coordinator(s.r.Dir); c != "" && !strings.EqualFold(c, actor) {
		return c
	}
	to := "NAME"
	people, _ := task.People(s.r.Dir)
	people = slices.DeleteFunc(slices.Clone(people), func(p task.Person) bool { return p.Short == actor })
	if len(people) == 1 {
		to = people[0].Short
	}
	return to
}

// budgetSetGuard refuses a budget change by a name that holds or held the
// task (holds), in any state: the limit is someone else's to set (Jørgen's
// call 1; finch's review of 56481f37 M2, re-reviews of 2fc85e49 M3 and
// 2d10f10f M1). A person is exempt (personExempt), a verified agent never.
func (a *App) budgetSetGuard(ctx context.Context, s *session, ts []task.Task, ref string) error {
	t, err := task.Resolve(ts, ref)
	if err != nil {
		return nil
	}
	actor, agent, err := a.verifiedActor(ctx, s)
	if err != nil {
		return agentRefusal(ctx, "set", t.ID, err)
	}
	if !holds(t, actor) || personExempt(s, t, actor, agent) {
		return nil
	}
	return &OperationError{Problem: t.ID + ": " + actor + " holds or held this task, so it cannot change its own budget; nothing changed", Fix: askFix(s, t.ID, actor)}
}

// budgetLines are the fields of t a holder may not change by any command:
// every front-matter line the stop reads that no command lets the holder
// set: estimate, budget, revised_budget, held_by, and the model and id (a
// model of human exempts, a new id leaves the spend behind; finch's
// re-reviews of 8b476285, M2, and 604bb5fd, M2).
func budgetLines(t task.Task) string {
	return t.ID + "|" + t.Model + "|" + t.Estimate + "|" + t.Budget + "|" + fmt.Sprint(t.RevisedBudget) + "|" + strings.Join(t.HeldBy, ",")
}

// afterEdit is everything that follows an editor closing on a task file,
// shared by hug task edit and the TUI's e (finch's zknz8h round-3 review: the
// TUI started the editor itself and skipped both): before is the task as it
// was, original its bytes. The guard may put original back and refuse; else
// the holders of before and after are recorded (zknz8h). The caller commits.
func (a *App) afterEdit(ctx context.Context, s *session, before task.Task, original []byte) error {
	s.s.Invalidate() // the editor changed the file
	// The file as edited, read by its path: an edited id must not
	// slip past the guard (finch's re-review of 8b476285, M2).
	edited, err := os.ReadFile(filepath.Join(s.r.Dir, before.Path))
	if err != nil {
		return err
	}
	after := task.Parse(before.Path, edited)
	if after == nil {
		return nil
	}
	if e := a.editGuard(ctx, s, before, after.Task); e != nil {
		if err := os.WriteFile(filepath.Join(s.r.Dir, before.Path), original, 0o644); err != nil {
			return err
		}
		s.s.Invalidate()
		return e
	}
	// Whoever the task as it was or as it is has doing is a holder
	// (zknz8h): written in the same commit as the edit.
	return s.s.RecordEditHolders(after.Task.ID, before)
}

// editGuard is budgetSetGuard for hug task edit (finch's re-review of
// 2d10f10f, M3): before is the task before the editor; an edit by a name
// that may not set the budget must leave the budget lines as they were,
// else the file goes back and nothing is committed.
func (a *App) editGuard(ctx context.Context, s *session, before task.Task, after task.Task) error {
	if budgetLines(before) == budgetLines(after) {
		return nil
	}
	actor, agent, err := a.verifiedActor(ctx, s)
	if err != nil {
		return agentRefusal(ctx, "edit", before.ID, err)
	}
	if !holds(before, actor) || personExempt(s, before, actor, agent) {
		return nil
	}
	return &OperationError{Problem: before.ID + ": " + actor + " holds or held this task, so its edit cannot change id, model, estimate, budget, revised_budget or held_by; the file is as it was, nothing committed", Fix: askFix(s, before.ID, actor)}
}
