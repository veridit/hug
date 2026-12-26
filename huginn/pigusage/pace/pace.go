// Package pace compares how much of a limit is used with how much of its
// window has passed.
package pace

import (
	"fmt"
	"math"
	"time"
)

type Verdict int

const (
	Idle    Verdict = iota // the window has not started
	Early                  // too little of the window has passed to judge
	Under                  // heading for less than UnderAt of the limit
	OnPace                 //
	Over                   // heading past the limit before it resets
	Reached                // nothing left
)

const (
	UnderAt  = 80.0  // projected % at reset below this: use more
	OverAt   = 105.0 // projected % at reset above this: slow down
	earlyFor = 0.05  // share of the window during which small use is not judged
	earlyMax = 20.0  // ... unless this much is already used
)

// Window is one limit: Used is percent of the limit, 0-100.
type Window struct {
	Name   string        `json:"name"`
	Used   float64       `json:"used"`
	Reset  time.Time     `json:"reset"`
	Length time.Duration `json:"length"`
}

type Result struct {
	Verdict   Verdict
	Elapsed   float64       // percent of the window passed
	Left      time.Duration // until reset
	Projected float64       // percent used at reset, at the average rate so far
	RunsOut   time.Duration // Over: time until the limit is hit at that rate
	Faster    float64       // Under: rate multiple that would use exactly the limit
}

func Judge(w Window, now time.Time) Result {
	if w.Reset.IsZero() || w.Length <= 0 || !w.Reset.After(now) {
		return Result{Verdict: Idle}
	}
	r := Result{Left: w.Reset.Sub(now)}
	t := 1 - float64(r.Left)/float64(w.Length)
	t = math.Min(1, math.Max(0, t))
	r.Elapsed = t * 100
	if w.Used >= 100 {
		r.Verdict = Reached
		return r
	}
	if t < earlyFor && w.Used < earlyMax {
		r.Verdict = Early
		return r
	}
	r.Projected = w.Used / math.Max(t, 0.001)
	switch {
	case r.Projected > OverAt:
		r.Verdict = Over
		passed := float64(w.Length) * math.Max(t, 0.001)
		r.RunsOut = time.Duration(passed * (100 - w.Used) / w.Used)
	case r.Projected < UnderAt:
		r.Verdict = Under
		if w.Used > 0 {
			r.Faster = (100 - w.Used) / (1 - t) / (w.Used / t)
		}
	default:
		r.Verdict = OnPace
	}
	return r
}

// Mark points the way your rate should go: ▲ use more, ▼ slow down.
func (v Verdict) Mark() string {
	return [...]string{"·", "·", "▲", "●", "▼", "■"}[v]
}

// Advice is the one line a person acts on.
func (r Result) Advice() string {
	switch r.Verdict {
	case Idle:
		return "not started"
	case Early:
		return "too early to judge"
	case Under:
		s := fmt.Sprintf("use more: %.0f%% at reset", r.Projected)
		if r.Faster > 0 && r.Faster < 100 {
			s += fmt.Sprintf(", room for %.1fx", r.Faster)
		}
		return s
	case OnPace:
		return fmt.Sprintf("on pace: %.0f%% at reset", math.Min(100, r.Projected))
	case Over:
		return fmt.Sprintf("slow down: out in %s, %s early", Dur(r.RunsOut), Dur(r.Left-r.RunsOut))
	}
	return "limit reached"
}

func Dur(d time.Duration) string {
	m := int(d.Minutes())
	switch {
	case m >= 1440:
		return fmt.Sprintf("%dd %dh", m/1440, m%1440/60)
	case m >= 60:
		return fmt.Sprintf("%dh %dm", m/60, m%60)
	}
	return fmt.Sprintf("%dm", max(m, 0))
}

// Sample is a prepaid balance at a time.
type Sample struct {
	At      time.Time `json:"at"`
	Balance float64   `json:"balance"`
}

// Burn is spending per day over the samples; a rise is a top-up, not spending.
// It is false until a full day is covered.
func Burn(s []Sample) (float64, bool) {
	if len(s) < 2 || s[len(s)-1].At.Sub(s[0].At) < 24*time.Hour {
		return 0, false
	}
	spent := 0.0
	for i := 1; i < len(s); i++ {
		spent += math.Max(0, s[i-1].Balance-s[i].Balance)
	}
	return spent / (s[len(s)-1].At.Sub(s[0].At).Hours() / 24), true
}
