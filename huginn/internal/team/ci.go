package team

import (
	"context"
	"fmt"
	"time"

	"github.com/veridit/hug/huginn/internal/ghrun"
)

// h31csj: a member that waits on a CI run (hug task wait ID --ci RUN) is
// woken by hug team run, which is alive as long as the member's pig is. Once
// per CIPoll the watcher asks hug for the member's waiting tasks that name a
// run, asks gh whether each run has finished, and wakes the member's session
// when it has. A run hug cannot read for CIUnknownGrace is told to the
// coordinator once, so a wait that can never resolve is no new silent stall.
const (
	CIPoll         = 30 * time.Second
	CIUnknownGrace = 10 * time.Minute
)

// CIWait is a doing/waiting task of the member that waits on a CI run.
type CIWait struct{ Task, Run string }

// CIWaits lists the member's waiting tasks that name a CI run, from the
// member's folder dir. hug sets it (huginn/run/team.go); nil: no CI wakes.
var CIWaits func(name, dir string) ([]CIWait, error)

// CIWake ends the member's wait on w and tells the member's session text, as
// "ci" (harness team). hug sets it; nil: nobody is woken.
var CIWake func(name, dir string, w CIWait, text string) error

// ciRun is what gh last said of one run (pg9hn8 reads it as well, so gh is
// asked once per poll): finished, what gh said, known false when gh could not
// say, and when the run was last updated (when it finished, for a finished
// one; zero when gh did not say).
type ciRun struct {
	Finished bool
	Seen     string
	Known    bool
	At       time.Time
}

// ci asks gh whether run has finished: finished, what gh said, and known
// false when gh could not say (absent, offline, a wrong id).
func (c Config) ci(run string) (finished bool, seen string, known bool, at time.Time) {
	r, err := ghrun.View(context.Background(), c.GH, c.Cwd, run)
	if err != nil {
		return false, err.Error(), false, time.Time{}
	}
	if r.Status != "completed" {
		return false, r.Status, true, r.UpdatedAt
	}
	sha := r.HeadSha
	if len(sha) > 9 {
		sha = sha[:9]
	}
	return true, "completed: " + r.Conclusion + " on " + sha, true, r.UpdatedAt
}

// WakesFire fires the wakes that have come due (qsv5yk): hug sets it
// (huginn/run/team.go); nil: the team run fires none. It is a stat and a small
// read when nothing is pending.
var WakesFire func()

func (w *watcher) ciStep() {
	c := w.c
	now := c.now()
	if !w.lastCI.IsZero() && now.Sub(w.lastCI) < CIPoll {
		return
	}
	w.lastCI = now
	if WakesFire != nil {
		WakesFire()
	}
	if CIWaits == nil {
		return
	}
	waits, err := CIWaits(c.Name, c.Cwd)
	if err != nil {
		return
	}
	still := map[string]bool{}
	for _, cw := range waits {
		key := cw.Task + "|" + cw.Run
		still[key] = true
		fin, seen, known, at := c.ci(cw.Run)
		if w.runs == nil {
			w.runs = map[string]ciRun{}
		}
		w.runs[cw.Run] = ciRun{Finished: fin, Seen: seen, Known: known, At: at}
		if !known {
			if w.unknown == nil {
				w.unknown = map[string]time.Time{}
			}
			since, ok := w.unknown[key]
			if !ok {
				w.unknown[key], since = now, now
			}
			if now.Sub(since) >= CIUnknownGrace && !w.unknownTold[key] {
				if w.unknownTold == nil {
					w.unknownTold = map[string]bool{}
				}
				w.unknownTold[key] = true
				w.tell(fmt.Sprintf("hug team run: %s waits on CI run %s (task %s) and hug has not been able to read the run for %s: nothing will wake it.\ngh said: %s\nfix: gh run view %s", c.Name, cw.Run, cw.Task, CIUnknownGrace, seen, cw.Run))
			}
			continue
		}
		delete(w.unknown, key)
		if !fin || CIWake == nil {
			continue
		}
		if w.woken[key] {
			continue // told already; the board would not end the wait (e3x9kp)
		}
		text := fmt.Sprintf("hug: CI run %s finished (%s); your wait on it is over. Task %s: hug task show %s", cw.Run, seen, cw.Task, cw.Task)
		err := CIWake(c.Name, c.Cwd, cw, text)
		if err == nil {
			if w.woken == nil {
				w.woken = map[string]bool{}
			}
			w.woken[key] = true
		}
		if err != nil {
			fmt.Fprintf(c.Out, "hug team run: could not wake %s after CI run %s: %v\n", c.Name, cw.Run, err)
			// 1qy8cq: the pane is read by nobody for hours; the coordinator
			// hears it once per wait, however often the poll tries again.
			if !w.wakeTold[key] {
				if w.wakeTold == nil {
					w.wakeTold = map[string]bool{}
				}
				w.wakeTold[key] = true
				w.tell(fmt.Sprintf("hug team run: could not wake %s after CI run %s finished (task %s): %v\nfix: hug task show %s", c.Name, cw.Run, cw.Task, err, cw.Task))
			}
		}
	}
	for k := range w.unknown {
		if !still[k] {
			delete(w.unknown, k)
			delete(w.unknownTold, k)
		}
	}
	for k := range w.wakeTold {
		if !still[k] {
			delete(w.wakeTold, k)
		}
	}
	for k := range w.woken {
		if !still[k] {
			delete(w.woken, k)
		}
	}
}
