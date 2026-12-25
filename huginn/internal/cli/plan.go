package cli

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
)

// PlanRow is one planned task, N its place in the board's plan (pyb4x1).
type PlanRow struct {
	N     int    `json:"n"`
	ID    string `json:"id"`
	Title string `json:"title"`
	State string `json:"state"`
	// Landing is true when the task is approved and no land note names it
	// yet (kwfnsj): the text says landing in place of its state.
	Landing  bool     `json:"landing,omitempty"`
	Assignee []string `json:"assignee,omitempty"`
}

// runPlan is hug task plan (pyb4x1): the board's one ordered plan, set by
// the foreman: the tag plan on open tasks, in rank order. hug task next
// takes from it first.
func (a *App) runPlan(s *session, f flags) (Reply, error) {
	ts, e := s.s.Tasks()
	if e != nil {
		return nil, e
	}
	ids := task.PlanIDsOf(ts)
	switch {
	case len(f.args) > 0 && (f.has("add") || f.has("drop") || f.has("after")):
		return nil, usage("plan takes a list of ids, or --add ID [--after ID], or --drop ID, not both", "hug task plan --help")
	case f.has("add") && f.has("drop"):
		return nil, usage("plan takes --add or --drop, not both", "hug task plan --help")
	case f.has("after") && !f.has("add"):
		return nil, usage("--after places an id added with --add", "hug task plan --add ID --after "+f.get("after"))
	case len(f.args) == 0 && !f.has("add") && !f.has("drop"):
		return a.planWithDefects(s, planReply(ts, ids, false), ts, ids), nil
	}
	var next []string
	msg := "hug task plan " + strings.Join(f.args, " ")
	switch {
	case f.has("add"):
		full, e := task.PlanIDs(ts, []string{f.get("add")}, "hug task plan --add")
		if e != nil {
			return nil, e
		}
		if slices.Contains(ids, full[0]) {
			return nil, &task.Error{Kind: "plan-refused", Value: full[0] + " is already in the plan", Fix: "hug task plan --drop " + full[0]}
		}
		at := len(ids)
		if f.has("after") {
			p, e := task.Resolve(ts, f.get("after"))
			if e != nil {
				return nil, e
			}
			if at = slices.Index(ids, p.ID); at < 0 {
				return nil, &task.Error{Kind: "plan-refused", Value: p.ID + " is not in the plan", Fix: "hug task plan"}
			}
			at++
		}
		next = slices.Insert(slices.Clone(ids), at, full[0])
		msg = "hug task plan --add " + full[0]
	case f.has("drop"):
		t, e := task.Resolve(ts, f.get("drop"))
		if e != nil {
			return nil, e
		}
		at := slices.Index(ids, t.ID)
		if at < 0 {
			return nil, &task.Error{Kind: "plan-refused", Value: t.ID + " is not in the plan", Fix: "hug task plan"}
		}
		next = slices.Delete(slices.Clone(ids), at, at+1)
		msg = "hug task plan --drop " + t.ID
	default:
		var e error
		if next, e = task.PlanIDs(ts, f.args, "hug task plan"); e != nil {
			return nil, e
		}
	}
	// Untag what leaves, tag what joins, then put the plan at the top of
	// the rank in its order: the last one moved to the top first, so the
	// first ends up first. Only what differs is written.
	for _, id := range ids {
		if !slices.Contains(next, id) {
			if _, e := s.s.Tag(id, task.PlanTag+"="); e != nil {
				return nil, e
			}
		}
	}
	for _, id := range next {
		if !slices.Contains(ids, id) {
			if _, e := s.s.Tag(id, task.PlanTag); e != nil {
				return nil, e
			}
		}
	}
	switch {
	case f.has("add"):
		// Only the added one moves: right after the one before it.
		if at := slices.IndexFunc(next, func(x string) bool { return !slices.Contains(ids, x) }); at > 0 {
			if _, e := s.s.Move(next[at], task.MoveOptions{After: next[at-1]}); e != nil {
				return nil, e
			}
		}
	case !f.has("drop"):
		for i := len(next) - 1; i >= 0; i-- {
			if _, e := s.s.Move(next[i], task.MoveOptions{Top: true}); e != nil {
				return nil, e
			}
		}
	}
	if e := s.commit(msg); e != nil {
		return nil, e
	}
	after, e := s.s.Tasks()
	if e != nil {
		return nil, e
	}
	return a.planWithDefects(s, planReply(after, task.PlanIDsOf(after), true), after, task.PlanIDsOf(after)), nil
}

func planReply(ts []task.Task, ids []string, changed bool) Reply {
	rows := []PlanRow{}
	for i, id := range ids {
		if t, e := task.Resolve(ts, id); e == nil {
			rows = append(rows, PlanRow{N: i + 1, ID: t.ID, Title: t.Title, State: t.State, Landing: t.State == "doing" && task.Stage(t, ts) == "landing", Assignee: t.Assignee})
		}
	}
	next := "hug task plan A B C"
	if len(rows) > 0 {
		next = "hug task next"
	}
	r := Reply{"plan": rows, "next": next}
	if changed {
		r["changed"] = true
	}
	return r
}

func writePlan(w io.Writer, rows []PlanRow) {
	if len(rows) == 0 {
		fmt.Fprintln(w, "the plan is empty: hug task next goes by priority")
		return
	}
	for _, r := range rows {
		who := ""
		if len(r.Assignee) > 0 {
			who = "  [" + strings.Join(r.Assignee, ",") + "]"
		}
		state := r.State
		if r.Landing {
			state = "landing"
		}
		fmt.Fprintf(w, "%d. %s  %s  %s%s\n", r.N, r.ID, state, r.Title, who)
	}
}

// planFirst puts the rows of planned tasks first, in plan order, each with
// "plan": its place in the whole plan; the others follow in their order.
func planFirst(rows []Reply, plan []string) []Reply {
	var first, rest []Reply
	for _, r := range rows {
		if i := slices.IndexFunc(plan, func(id string) bool { return strings.EqualFold(id, fmt.Sprint(r["id"])) }); i >= 0 {
			r["plan"] = i + 1
			first = append(first, r)
		} else {
			rest = append(rest, r)
		}
	}
	slices.SortStableFunc(first, func(x, y Reply) int { return x["plan"].(int) - y["plan"].(int) })
	return append(first, rest...)
}

// planWithDefects adds the known defects of the project's lists that are
// not in the plan (8vw5fy): open tasks only, one line each, as hug task
// next would offer them after the plan.
func (a *App) planWithDefects(s *session, r Reply, ts []task.Task, plan []string) Reply {
	listed := a.defectTasks(context.Background(), s, ts)
	if len(listed) == 0 {
		return r
	}
	var ids []string
	for id := range listed {
		if t, e := task.Resolve(ts, id); e == nil && (t.State == "todo" || t.State == "doing") && !slices.ContainsFunc(plan, func(p string) bool { return strings.EqualFold(p, t.ID) }) {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) == 0 {
		return r
	}
	slices.Sort(ids)
	var b strings.Builder
	b.WriteString("known defects not in the plan (hug task next offers them after it):\n")
	for _, id := range ids {
		t, _ := task.Resolve(ts, id)
		n := len(listed[id])
		rows := strconv.Itoa(n) + " rows"
		if n == 1 {
			rows = "1 row"
		}
		fmt.Fprintf(&b, "  %s  %s  %s\n", id, rows, t.Title)
	}
	r["defects_text"] = b.String()
	r["defects_not_in_plan"] = ids
	return r
}
