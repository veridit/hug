package cli

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// Stale tasks block new work (fxd9xd, Jørgen 2026-12-08 21:51Z): take
// refuses while the taker holds a doing task its holder has not touched
// for task.StaleAfter, listing each with its one step; next --mine lists
// them first. hug moves none of them. The rule is task.StaleTasks; what
// counts as touched is task.WorkTouched over the task branch and main.

// staleOf are who's stale doing tasks on the board. skipped is git's
// reason when it could not read the task branch's history: then hug cannot
// say what is stale, and nothing is.
func (s *session) staleOf(ctx context.Context, cwd, who string) (st []task.Stale, skipped string, err error) {
	ts, e := s.s.Tasks()
	if e != nil {
		return nil, "", e
	}
	held := false
	for _, t := range ts {
		held = held || t.State == "doing" && task.IsAssignee(t, who)
	}
	if !held {
		return nil, "", nil
	}
	last, why := workTouched(ctx, s.r.Dir, cwd, who, ts)
	if last == nil {
		return nil, why, nil
	}
	return task.StaleTasks(ts, who, last, task.StepConfigOf(s.r.Dir), task.Now()), "", nil
}

// staleSkipped is take's warning when git could not read the history, so
// the stale check did not run (fxd9xd design section 2: take warns, it
// does not refuse), and its fix: who's doing tasks, to decide on them.
func staleSkipped(who, why string) (warning, fix string) {
	return "stale check skipped: git could not read the task branch's history (" + why + "), so hug cannot say which of " + who + "'s doing tasks are untouched for " + strconv.Itoa(int(task.StaleAfter.Hours())) + " hours; the take went through",
		"hug task ls --state doing --mine --as " + who
}

// staleError is take's refusal: exit 3, one line per stale task (the
// waiting lines) and one fix: line each.
func staleError(ref, who string, st []task.Stale) *task.Error {
	lines, fixes := staleLines(st)
	return &task.Error{Kind: "stale", ID: ref, Value: task.StaleHeader(who, len(st)), Fix: fixes[0], Fixes: fixes, Waiting: lines}
}

// staleLines are the stale tasks' lines and fixes, in order. An epic
// whose step is its child's shares that fix, so each fix shows once.
func staleLines(st []task.Stale) (lines, fixes []string) {
	now := task.Now()
	seen := map[string]bool{}
	for _, x := range st {
		lines = append(lines, x.Line(now))
		if !seen[x.Fix] {
			seen[x.Fix] = true
			fixes = append(fixes, x.Fix)
		}
	}
	return lines, fixes
}

// staleReply is next --mine's reply with stale tasks: the header, then per
// task its line and its fix, the first fix as next:.
func staleReply(who string, st []task.Stale) Reply {
	now := task.Now()
	rows := make([]Reply, len(st))
	text := []string{task.StaleHeader(who, len(st)) + ":"}
	for i, x := range st {
		rows[i] = Reply{"id": x.Task.ID, "line": x.Line(now), "fix": x.Fix}
		text = append(text, x.Line(now), "fix: "+x.Fix)
	}
	return Reply{"stale": rows, "message": strings.Join(text, "\n"), "next": st[0].Fix}
}

// staleGate refuses the take of ref by who while who holds stale tasks,
// unless ref is already who's doing task (a repeated take adds nothing).
// When git cannot read the history it does not refuse: warning and fix
// say the check was skipped (staleSkipped).
func (a *App) staleGate(ctx context.Context, s *session, ref string, who taker) (warning, fix string, err error) {
	name := who.Name
	if name == "" {
		name, _ = task.SplitModel(who.Model)
	}
	if d, err := s.s.Get(ref); err == nil && d.Task.State == "doing" && task.IsAssignee(d.Task, name) {
		return "", "", nil
	}
	// 9psaxv: finished work is closed, not held back: a todo task with every
	// check ticked adds no new work. The way is still take, then done
	// (Jørgen: done comes only from doing).
	if d, err := s.s.Get(ref); err == nil && d.Task.State == "todo" && task.AllSettled(d.Task) {
		return "", "", nil
	}
	st, skipped, e := s.staleOf(ctx, a.Cwd, name)
	if e != nil {
		return "", "", e
	}
	if skipped != "" {
		warning, fix = staleSkipped(name, skipped)
		return warning, fix, nil
	}
	if len(st) == 0 {
		return "", "", nil
	}
	id := ref
	if d, err := s.s.Get(ref); err == nil {
		id = d.Task.ID
	}
	return "", "", staleError(id, name, st)
}

// goneOwners is the coordinator's next when doing tasks have owners with
// no live harness session (stale-owner left lint, fxd9xd: a step of the
// coordinator, Jørgen 2026-12-08 21:57Z): one line per task (OwnerFindings)
// and the fix, hug task sync when it hands them over, else taking the
// assignee. Nil when there are none or hug cannot see sessions.
func (s *session) goneOwners(a *App, coordinator string) Reply {
	ts, e := s.s.Tasks()
	if e != nil {
		return nil
	}
	people, _ := task.People(s.r.Dir)
	live := s.liveness(a)
	fs := task.OwnerFindings(live, ts, time.Now(), people...)
	if len(fs) == 0 {
		return nil
	}
	handed := map[string]bool{}
	for _, h := range task.PlanHandover(live, ts, coordinator, time.Now(), people...) {
		handed[h.ID] = true
	}
	text := []string{coordinator + ", as coordinator: " + plural(len(fs), "doing task has", "doing tasks have") + " an owner with no live session; hug moves none of them by itself:"}
	rows := make([]Reply, len(fs))
	for i, f := range fs {
		id, _ := task.IDOf(f.Path)
		fix := f.Fix
		if handed[id] {
			fix = "hug task sync"
		}
		rows[i] = Reply{"id": id, "line": f.Problem, "fix": fix}
		text = append(text, f.Problem, "fix: "+fix)
	}
	return Reply{"gone_owners": rows, "message": strings.Join(text, "\n"), "next": rows[0]["fix"].(string)}
}
