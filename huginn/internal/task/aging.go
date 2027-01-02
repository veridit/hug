package task

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Aging (yh3hpt): the order is the hand-made rank, so a low task nobody
// ranks up waits for ever. One general rule, not a special queue: of every
// Every tasks taken, at least one is an old one. Derived, no new state:
// look at the last Every-1 tasks taken; when none of them had waited the
// span when it was taken, next lifts the open, unassigned task that has
// waited longest.
//
// A task waits since it was created, last given back or reopened; a note
// or a move by hand does not make it young (crab, yh3hpt). hug.toml:
//
//	[next]
//	aging_days = 7
//	aging_every = 5
//	aging_skip = ["later"]
//
// aging_every = 0 turns it off.
type Aging struct {
	Days  int
	Every int
	// Skip are tags put off on purpose: such a task is never lifted.
	Skip []string
}

// DefaultAging brings a low task up within about a week.
func DefaultAging() Aging { return Aging{Days: 7, Every: 5, Skip: []string{"later"}} }

// ReadAging is hug.toml [next]; a key left out keeps its default.
func ReadAging(root string) (Aging, error) {
	a := DefaultAging()
	b, e := os.ReadFile(configPath(root))
	if os.IsNotExist(e) {
		return a, nil
	}
	if e != nil {
		return a, e
	}
	return ParseAging(b)
}

// ParseAging is ReadAging on the text of a hug.toml.
func ParseAging(b []byte) (Aging, error) {
	a := DefaultAging()
	in := false
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			in = strings.TrimSpace(strings.Trim(line, "[]")) == "next"
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !in || !ok {
			continue
		}
		key = strings.TrimSpace(key)
		switch key {
		case "aging_days", "aging_every":
			n, err := strconv.Atoi(scalar(value))
			if err != nil || n < 0 {
				return a, &Error{Kind: "invalid-config", Value: "hug.toml [next] " + key + " = " + strings.TrimSpace(value) + ": a whole number of 0 or more", Fix: "set " + key + " = " + map[string]string{"aging_days": "7", "aging_every": "5"}[key] + " in [next] of " + ConfigName}
			}
			if key == "aging_days" {
				a.Days = n
			} else {
				a.Every = n
			}
		case "aging_skip":
			a.Skip = nil
			for _, v := range strings.Split(strings.Trim(strings.TrimSpace(value), "[]"), ",") {
				if v = scalar(v); v != "" {
					a.Skip = append(a.Skip, v)
				}
			}
		}
	}
	return a, nil
}

func agingStamp(s string) (time.Time, bool) {
	s = strings.Trim(strings.TrimSpace(s), `"'`)
	if t, ok := ParseStamp(s); ok {
		return t, true
	}
	if t, e := time.ParseInLocation("2006-01-02", s, Zone()); e == nil {
		return t, true
	}
	return time.Time{}, false
}

var (
	takeLine    = lazy(`^- (\d{4}-\d\d-\d\dT\d\d:\d\d(?:Z|[+-]\d\d:\d\d)?) todo\S* -> doing\S* \(take`)
	restartLine = lazy(`^- (\d{4}-\d\d-\d\dT\d\d:\d\d(?:Z|[+-]\d\d:\d\d)?) (?:doing\S* -> todo\S* \(give back|(?:done|dropped)\S* -> todo\S* \(reopen)`)
)

// readWaiting fills WaitSince, TakenAt and TakenWaited from the file's
// created day and History: the clock restarts at a give back and a reopen; a take records how long the task had waited.
func readWaiting(t *Task, history []string) {
	// What is cached stays as written: a zoneless stamp is read in the zone
	// of the reader (Zone), so no value here depends on the zone of the
	// process that parsed the file (ss51aj); compare with StampCmp.
	since, ok := agingStamp(t.Created)
	if ok {
		t.WaitSince = strings.Trim(strings.TrimSpace(t.Created), `"'`)
		if len(t.WaitSince) == len("2006-01-02") {
			t.WaitSince += "T00:00"
		}
	}
	for _, l := range history {
		l = strings.TrimRight(l, "\r\n")
		if m := restartLine().FindStringSubmatch(l); m != nil {
			t.WaitSince = m[1]
			since, ok = agingStamp(m[1])
		} else if m := takeLine().FindStringSubmatch(l); m != nil {
			t.TakenAt, t.TakenWaited = m[1], 0
			if at, good := agingStamp(m[1]); ok && good && at.After(since) {
				t.TakenWaited = int(at.Sub(since) / time.Minute)
			}
		}
	}
}

// Lift is the aging rule, a pure function of the tasks and now: the task
// next puts first, how many whole days it has waited, and whether there is
// one. eligible says what next would otherwise pick (open, unassigned, not
// blocked, the filters); only those are lifted.
func Lift(ts []Task, a Aging, now time.Time, eligible func(Task) bool) (Task, int, bool) {
	if a.Every <= 0 || a.Days <= 0 {
		return Task{}, 0, false
	}
	span := time.Duration(a.Days) * 24 * time.Hour
	var taken []Task
	for _, t := range ts {
		if t.TakenAt != "" {
			taken = append(taken, t)
		}
	}
	sort.SliceStable(taken, func(i, j int) bool {
		if c := StampCmp(taken[i].TakenAt, taken[j].TakenAt); c != 0 {
			return c > 0
		}
		return taken[i].ID < taken[j].ID
	})
	if len(taken) > a.Every-1 {
		taken = taken[:a.Every-1]
	}
	for _, t := range taken {
		if time.Duration(t.TakenWaited)*time.Minute >= span {
			return Task{}, 0, false
		}
	}
	var best Task
	var bestWait time.Duration
	found := false
	for _, t := range ts {
		if t.State != "todo" || !eligible(t) {
			continue
		}
		skip := false
		for _, l := range a.Skip {
			skip = skip || contains(t.Labels, l)
		}
		since, ok := agingStamp(t.WaitSince)
		if skip || !ok {
			continue
		}
		if w := now.Sub(since); w >= span && (!found || w > bestWait) {
			best, bestWait, found = t, w, true
		}
	}
	return best, int(bestWait / (24 * time.Hour)), found
}

// LiftedLine is what next says when age lifted its pick.
// It stays first until the task is taken, so it says the way out.
func LiftedLine(id string, days int, a Aging) string {
	return fmt.Sprintf("lifted: waited %d days; none of the last %d taken had; to leave it: hug task set %s --tag later", days, a.Every-1, id)
}
