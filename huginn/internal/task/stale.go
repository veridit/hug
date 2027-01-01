package task

import (
	"strconv"
	"strings"
	"time"
)

// Stale tasks (fxd9xd, Jørgen 2026-12-08 21:51Z): a doing task its holder
// has not touched for StaleAfter blocks the holder's next take. hug moves
// none of them: take and next --mine list each with its one step, and the
// holder decides (done, act on the answer, ask, note or give it back).
//
// Stale: doing, held by the taker, nothing on it by the holder (note,
// check, a hug write naming it, a commit on main naming it) for
// StaleAfter. Not stale: a question open to a person (the person holds
// it), review (the reviewer holds it), a dated wait whose day is still
// ahead (the holder chose the day), an epic one of whose children was
// touched within StaleAfter. Stages active, waiting and depends count
// (crab's ruling 2026-12-09 Q1).
//
// The board-state lint codes (doing-idle, checks-all-hold, shipped-not-done,
// landed-unchecked, todo-has-commit, stale-owner) left lint for this
// (Jørgen 21:57Z): what they asked the owner is now the step below.

// StaleAfter is how long a doing task may go without its holder's work
// before it blocks the holder's next take.
var StaleAfter = 24 * time.Hour

// Stale is one stale task of a holder and its one step: Why is what hug
// read (every check holds, NAME answered, check N is NAME's, nothing), Fix
// the one command.
type Stale struct {
	Task  Task
	Since time.Time
	Why   string
	Fix   string
}

// Line is the task's line in a refusal or next --mine: "ID (title)
// untouched 3 days: why".
func (s Stale) Line(now time.Time) string {
	return s.Task.ID + " (" + oneLineShort(s.Task.Title, 60) + ") untouched " + ago(now.Sub(s.Since)) + ": " + s.Why
}

// StaleHeader opens a stale list: who holds how many, and that hug moves
// none of them.
func StaleHeader(who string, n int) string {
	tasks := "doing tasks"
	if n == 1 {
		tasks = "doing task"
	}
	return who + " holds " + strconv.Itoa(n) + " " + tasks + " untouched for " + ago(StaleAfter) + " or more; decide on each first, hug moves none of them"
}

// StaleAgo is StaleAfter as a refusal says it: "24 hours".
func StaleAgo() string { return ago(StaleAfter) }

// ago is d in hours under two days, else in days.
func ago(d time.Duration) string {
	if h := int(d.Hours()); h < 48 {
		if h == 1 {
			return "1 hour"
		}
		return strconv.Itoa(h) + " hours"
	}
	return strconv.Itoa(int(d.Hours()/24)) + " days"
}

// lastSeen is when t was last worked: its doing_since or the newest touch
// in last, whichever is later; ok is false when doing_since is unreadable.
func lastSeen(t Task, last map[string]time.Time) (time.Time, bool) {
	since, err := time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(t.Fields["doing_since"]), time.Local)
	if err != nil {
		return time.Time{}, false
	}
	if l, ok := last[t.ID]; ok && l.After(since) {
		since = l
	}
	return since, true
}

// finished reports whether every check of t holds (ticked or struck),
// every child is done or dropped, and nothing holds done back (an open
// dependency or board condition): hug task done would go through.
func finished(t Task, ts []Task, kids map[string][]Task) bool {
	if len(t.Acceptance) == 0 || !allSettled(t) || len(Blocked(t, ts)) > 0 || len(Unmet(t, ts, true)) > 0 {
		return false
	}
	for _, c := range kids[strings.ToLower(t.ID)] {
		if c.State != "done" && c.State != "dropped" {
			return false
		}
	}
	return true
}

// StaleTasks are who's stale doing tasks on the board ts, oldest first.
// last maps a task id to its holder's newest touch (WorkTouched); nil
// means git could not say, and nothing is stale. c gives the steps
// (people for the ask step, the coordinator for review).
func StaleTasks(ts []Task, who string, last map[string]time.Time, c StepConfig, now time.Time) []Stale {
	who = strings.TrimSpace(who)
	if last == nil || who == "" {
		return nil
	}
	kids := ChildIndex(ts)
	var out []Stale
	for _, t := range ts {
		// A person's take (model human) is theirs to pace: the gate is
		// for agents (fxd9xd goal), and a person's own commits never
		// count as touched (WorkTouched), as OwnerFindings skips them.
		if t.State != "doing" || !IsAssignee(t, who) || t.Model == "human" || HasOpenQuestion(t) || ownHolds(t, "review") {
			continue
		}
		if until, _, ok := DatedWait(t.Fields); ok && until > now.Format("2006-01-02") {
			continue
		}
		seen, ok := lastSeen(t, last)
		if !ok || now.Sub(seen) < StaleAfter {
			continue
		}
		// An epic is worked through its children (Q5): touched while one
		// of them was touched within StaleAfter (its holder's work, or a
		// take); its step is its first stale child's (doing, untouched),
		// else its own. A todo child nobody holds gives no step.
		step, busy := t, false
		for _, k := range kids[strings.ToLower(t.ID)] {
			if k.State == "done" || k.State == "dropped" {
				continue
			}
			if l, ok := last[k.ID]; ok && now.Sub(l) < StaleAfter {
				busy = true
			}
			if k.State != "doing" {
				continue
			}
			if s, ok := lastSeen(k, last); ok && now.Sub(s) < StaleAfter {
				busy = true
			} else if ok && step.ID == t.ID && !HasOpenQuestion(k) && !ownHolds(k, "review") {
				step = k
			}
		}
		if busy {
			continue
		}
		why, fix := staleStep(step, ts, kids, c, last)
		if step.ID != t.ID {
			why = "its child " + step.ID + ": " + why
		}
		out = append(out, Stale{Task: t, Since: seen, Why: why, Fix: fix})
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Since.Before(out[j-1].Since); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// staleStep is the one step on a stale task, in order: every check holds
// (done, or review by the coordinator); a person answered and the holder
// has not written on it since (act on it); an open check is a person's
// with no question to them (tick it when they confirmed it on the parent,
// else ask); else say where it stands or give it back. last is the
// holder's newest work per task (StaleTasks).
func staleStep(t Task, ts []Task, kids map[string][]Task, c StepConfig, last map[string]time.Time) (why, fix string) {
	if a := t.Amend; a != nil && finished(t, ts, kids) {
		return a.By + " answered " + a.Verdict() + " on " + a.At[:min(10, len(a.At))] + " and nothing was changed since; change what it asks", StepOf(t, c).Next
	}
	if finished(t, ts, kids) {
		return "every check holds", StepOf(t, c).Next
	}
	if a, ok := personAnswer(t, c.People); ok && !actedOn(t, a, last) {
		return a.By + " answered " + a.At[:min(10, len(a.At))] + " " + strconv.Quote(oneLineShort(a.Text, 100)) + "; act on it", "hug task note " + t.ID + ` "what I did on ` + a.By + `'s answer"`
	}
	if st := StepOf(t, c); st.Kind == StepAsk {
		q, _ := personCheck(t, c.People)
		if p, n, a, ok := parentConfirmed(t, q, ts, last); ok {
			day := a.At[:min(10, len(a.At))]
			return "check " + strconv.Itoa(q.Check) + " is " + q.For + "'s; " + a.By + " confirmed it on parent " + p + " check " + strconv.Itoa(n) + " (" + day + ")",
				"hug task check " + t.ID + " " + strconv.Itoa(q.Check) + ` "` + a.By + " on " + p + " check " + strconv.Itoa(n) + ", " + day + `"`
		}
		return "check " + strconv.Itoa(q.Check) + " is " + q.For + "'s (" + strconv.Quote(oneLineShort(q.What, 80)) + ") and no question is open to " + q.For, st.Next
	}
	return "nothing on it says what is left; say where it stands, or give it back: hug task set " + t.ID + " --state todo", "hug task note " + t.ID + ` "where it stands"`
}

// minuteAfter reports whether at falls in a later minute than the
// board stamp ("2006-01-02T15:04", local); false when stamp is
// unreadable. A board stamp has minutes only, so the same minute is not
// after it.
func minuteAfter(at time.Time, stamp string) bool {
	s, err := time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(stamp), time.Local)
	return err == nil && !at.Before(s.Add(time.Minute))
}

// actedOn reports whether t's holder wrote on t after the person's answer
// a (edevmf, ta6fy6: crab noted at 13:02 on jhf's 10:23 answer): newest
// work in a later minute than the answer and than doing_since. The take
// reads the answer ("NAME read the answer: hug task take ID"); it does not
// act on it.
func actedOn(t Task, a Resolution, last map[string]time.Time) bool {
	l, ok := last[t.ID]
	return ok && minuteAfter(l, a.At) && minuteAfter(l, t.Fields["doing_since"])
}

// parentConfirmed finds q's confirmation on t's parent (edevmf, crab's
// ruling 21:43Z; Jørgen: don't ask the same question in two tickets): a
// ticked check N of the parent with a question on it (ask --check N)
// answered by q's person (personCheck: a [people] name) in a later
// minute than t was last seen. Only when q is t's one open check (crab
// 21:48Z): with two or more, which one the parent covered is a guess, so
// they are asked. It returns the parent's id, N and the answer.
func parentConfirmed(t Task, q Question, ts []Task, last map[string]time.Time) (string, int, Resolution, bool) {
	p, err := ResolveDependency(ts, t.Parent)
	if t.Parent == "" || err != nil || openChecks(t) != 1 {
		return "", 0, Resolution{}, false
	}
	seen, ok := lastSeen(t, last)
	if !ok {
		return "", 0, Resolution{}, false
	}
	for _, pq := range p.Questions {
		a := pq.Answer
		if a == nil || pq.Check < 1 || pq.Check > len(p.Acceptance) || !p.Acceptance[pq.Check-1].Checked || !SameName(a.By, q.For) {
			continue
		}
		if at, err := time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(a.At), time.Local); err == nil && !at.Before(seen.Truncate(time.Minute).Add(time.Minute)) {
			return p.ID, pq.Check, *a, true
		}
	}
	return "", 0, Resolution{}, false
}

// openChecks counts t's checks neither ticked nor struck.
func openChecks(t Task) int {
	n := 0
	for _, a := range t.Acceptance {
		if !a.Settled() {
			n++
		}
	}
	return n
}

// personAnswer is the newest answer a person in people gave to a question
// on t.
func personAnswer(t Task, people []Person) (Resolution, bool) {
	var best Resolution
	for _, q := range t.Questions {
		if a := q.Answer; a != nil && a.At >= best.At {
			if _, ok := PersonByName(people, a.By); ok {
				best = *a
			}
		}
	}
	return best, best.By != ""
}

// WorkTouched maps each task id to the newest commit that is its holder's
// work (fxd9xd, crab's ruling 2026-12-09), from git log lines
// "UNIXTIME<TAB>SUBJECT<TAB>MODEL": on the task branch hug's own write
// "hug task VERB ID ..." (note, check, strike, ask, wait, set, ...), on
// main a subject naming the id (SubjectIDs, or a leading "ID:"). A commit
// that only changed the file (a rebalance: "hug task new OTHER" changed
// 408 files on 2026-12-08, ta6fy6 among them) is not the holder's work,
// nor is a person's write (Model: human: an answer, a request).
func WorkTouched(lines []string) map[string]time.Time {
	out := map[string]time.Time{}
	mark := func(id string, at time.Time) {
		if at.After(out[id]) {
			out[id] = at
		}
	}
	for _, l := range lines {
		parts := strings.Split(l, "\t")
		if len(parts) < 2 {
			continue
		}
		sec, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		if err != nil || sec <= 0 {
			continue
		}
		if len(parts) > 2 && strings.EqualFold(strings.TrimSpace(parts[2]), "human") {
			continue
		}
		at := time.Unix(sec, 0)
		subject := parts[1]
		if f := strings.Fields(subject); len(f) >= 4 && f[0] == "hug" && f[1] == "task" {
			if verbWord(f[2]) && idWord().MatchString(f[3]) {
				mark(f[3], at)
			}
			continue
		}
		for _, id := range SubjectIDs(subject) {
			mark(id, at)
		}
		if head, _, ok := strings.Cut(subject, ":"); ok && idWord().MatchString(head) {
			mark(head, at)
		}
	}
	return out
}

// verbWord: a hug task verb (lowercase letters), not "deduce:" or
// "handover:", which are hug's own passes.
func verbWord(w string) bool {
	if w == "" {
		return false
	}
	for _, r := range w {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}
