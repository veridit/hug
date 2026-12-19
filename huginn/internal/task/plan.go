package task

import (
	"slices"
	"strings"
)

// The board's plan (pyb4x1, jhf 2026-12-19): the foreman's ordered list is
// the tag "plan" on open tasks, in their filename rank order. hug task plan
// tags and moves; a task that closes loses the tag; next, ls and the TUI
// read "tagged plan, in rank order". No list in hug.toml.

// PlanTag marks a task as planned. It is a system tag (IsSystemTag).
const PlanTag = "plan"

// IsSystemTag says whether hug owns the tag name: it means something to
// hug, so lint never calls it unlisted. The one place that lists them.
func IsSystemTag(name string) bool { return name == PlanTag }

// Planned says whether t carries the plan tag.
func Planned(t Task) bool { return slices.Contains(t.Labels, PlanTag) }

// PlanOf is the open planned tasks in rank order, the plan.
func PlanOf(tasks []Task) []Task {
	var out []Task
	for _, t := range tasks {
		if Planned(t) && !Closed(t, tasks) {
			out = append(out, t)
		}
	}
	Sort(out)
	return out
}

// PlanIDsOf is the ids of PlanOf.
func PlanIDsOf(tasks []Task) []string {
	var out []string
	for _, t := range PlanOf(tasks) {
		out = append(out, t.ID)
	}
	return out
}

// withoutPlanTag is labels less the plan tag.
func withoutPlanTag(labels []string) []string {
	out := []string{}
	for _, l := range labels {
		if l != PlanTag {
			out = append(out, l)
		}
	}
	return out
}

// PlanIDs checks ids for a new plan: every one must be a task, open, and
// listed once. It returns the full ids. Refused whole, with the same
// command minus the offending ids (crab 2026-12-19).
func PlanIDs(tasks []Task, refs []string, cmd string) ([]string, error) {
	var ids, bad []string
	var why []string
	seen := map[string]bool{}
	for _, ref := range refs {
		t, e := Resolve(tasks, ref)
		switch {
		case e != nil:
			bad, why = append(bad, ref), append(why, ref+" is not a task")
		case Closed(t, tasks):
			bad, why = append(bad, ref), append(why, t.ID+" is "+closedWord(t))
		case seen[t.ID]:
			bad, why = append(bad, ref), append(why, t.ID+" is listed twice")
		default:
			seen[t.ID] = true
			ids = append(ids, t.ID)
		}
	}
	if len(bad) == 0 {
		return ids, nil
	}
	fix := cmd
	for _, id := range ids {
		fix += " " + id
	}
	return nil, &Error{Kind: "plan-refused", Value: strings.Join(why, "; "), Fix: strings.TrimSpace(fix)}
}

func closedWord(t Task) string {
	if t.State == "done" || t.State == "dropped" {
		return t.State
	}
	return "closed"
}
