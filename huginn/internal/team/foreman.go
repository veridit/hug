package team

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
)

// ForemanSilence is how long a foreman may be silent while something that
// waits on it is unanswered before it is poked (3cxk52).
const ForemanSilence = 10 * time.Minute

// Waiting is one thing that waits on the foreman: a review, a question or a
// request, since when, and the command that answers it.
type Waiting struct {
	Kind, ID, Command string
	Since             time.Time
}

// ForemanWaits lists what waits on member name, from the member's folder dir.
// hug sets it (huginn/run/team.go); nil: nothing waits.
var ForemanWaits func(name, dir string) ([]Waiting, error)

// LiveSessions lists the live sessions, in any harness, that answer to name
// (hug msg's own reading); hug sets it. nil: none are known.
var LiveSessions func(name, dir string) ([]string, error)

// refuseSecondForeman: a foreman started while another live session answers
// to the board's coordinator name is refused, naming that session (3cxk52).
func (c Config) refuseSecondForeman() error {
	co := c.coordinator()
	if co == "" || LiveSessions == nil {
		return nil
	}
	live, err := LiveSessions(co, c.Cwd)
	if err != nil || len(live) == 0 {
		return nil
	}
	name := c.Name
	if name == "" {
		name = "NAME"
	}
	return refuse("the board's coordinator "+co+" is live already: "+strings.Join(live, "; "),
		"end that session, or start this foreman under another name (a trial): hug team run foreman --name "+name+"; hug task coordinator "+name+" moves the role, and only then do reviews and requests go to the new one")
}

// foremanStep pokes a silent foreman for the oldest thing that waits on it:
// only after ForemanSilence of silence, once per state (the set of waiting
// things), never about its doing tasks.
func (w *watcher) foremanStep(now, act time.Time) {
	c := w.c
	if ForemanWaits == nil || PokeMember == nil {
		return
	}
	waits, err := ForemanWaits(c.Name, c.Cwd)
	if err != nil || len(waits) == 0 {
		w.foremanState = ""
		return
	}
	waits = append([]Waiting(nil), waits...)
	sort.SliceStable(waits, func(i, j int) bool { return waits[i].Since.Before(waits[j].Since) })
	var ids []string
	for _, x := range waits {
		ids = append(ids, x.Kind+":"+x.ID)
	}
	state := strings.Join(ids, ",")
	if state == w.foremanState {
		return // this state was poked already
	}
	last := act
	if w.foremanPoked.After(last) {
		last = w.foremanPoked
	}
	if now.Sub(last) < ForemanSilence {
		return
	}
	o := waits[0]
	text := fmt.Sprintf("hug: %d thing(s) wait on you; the oldest is %s %s, waiting since %s (%s).\nDo it now: %s", len(waits), o.Kind, o.ID, o.Since.UTC().Format("15:04Z"), now.Sub(o.Since).Round(time.Minute), o.Command)
	w.foremanState, w.foremanPoked = state, now
	if err := PokeMember(PokeSender, c.Name, c.Cwd, text); err != nil {
		fmt.Fprintf(c.Out, "hug team run: could not poke %s: %v\n", c.Name, err)
	}
}

// foremanLive is liveStep for a foreman: its doing tasks are not what it
// works on, so they are neither poked nor told; only what waits on it is.
func (w *watcher) foremanLive(now time.Time) {
	c := w.c
	var logPath string
	if SessionLog != nil {
		logPath = SessionLog()
	}
	act := lastActivity(logPath)
	if marker, ok := piginbox.ReadIdle(c.IdleMarkerPath()); ok && marker.At.After(act) {
		act = marker.At
	}
	if act.IsZero() {
		return // hug cannot see the session: not poked, the member may be working
	}
	if _, call, _ := openTool(logPath); call != "" {
		return // a tool call is open: working
	}
	w.foremanStep(now, act)
}
