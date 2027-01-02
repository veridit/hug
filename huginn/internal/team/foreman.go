package team

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/internal/names"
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

// coordinatorLive is the board's coordinator and its live sessions in any
// harness (LiveSessions), "" and nil when there is none or the lookup is
// unavailable. hug team ls and the picker read the foreman through it, as
// hug team run foreman does.
func (c Config) coordinatorLive() (string, []string) {
	co := c.coordinator()
	if co == "" || LiveSessions == nil {
		return "", nil
	}
	live, err := LiveSessions(co, c.Cwd)
	if err != nil {
		return "", nil
	}
	return co, live
}

// foremanName settles the name a foreman runs as (3cxk52). With no --name it
// is the board's coordinator name: hug team run foreman is the whole start
// command. A name that is another's is a trial: it starts, and the returned
// line says who still gets the reviews and requests. The one refusal: running
// AS the coordinator's name while a live session has it; its fix line is a
// command that starts (a free name).
func (c Config) foremanName() (name, trial string, err error) {
	co := c.coordinator()
	name = c.Name
	if name == "" {
		name = co
	}
	if co == "" || name == "" {
		return name, "", nil
	}
	if !strings.EqualFold(name, co) {
		return name, name + " is not the coordinator (" + co + " is): reviews and requests still go to " + co + "; hug task coordinator " + name + " moves the role", nil
	}
	who, live := c.foremanRunning()
	if who == "" {
		return name, "", nil
	}

	free := "NAME"
	held, last := c.heldNames(nil)
	rnd := c.Rand
	if rnd == nil {
		rnd = rand.New(rand.NewSource(c.now().UnixNano()))
	}
	if n, perr := names.Pick(held, last, c.now().Add(-NameWindow).UTC().Truncate(24*time.Hour), rnd); perr == nil {
		free = n
	}
	return "", "", refuse(foremanBusy(who, live)+" ("+strings.Join(live, "; ")+"), and this foreman would run as "+co,
		"end that session, or start this foreman under another name (a trial): hug team run foreman --name "+free+"   (reviews and requests still go to "+co+" until hug task coordinator "+free+")")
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
	if err != nil {
		return // no news: the state stands, one failed read is no new state
	}
	if len(waits) == 0 {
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
	text := fmt.Sprintf("hug: %d thing(s) wait on you; the oldest is %s %s%s.\nDo it now: %s", len(waits), o.Kind, o.ID, waitingSince(o.Since, now), o.Command)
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

// MarkHandoverRead writes the History line "handover read by NAME" on task
// (9er4ew); hug sets it. nil: nothing is written.
var MarkHandoverRead func(name, dir, task string) error

// waitingSince is ", waiting since 20:34 (18m0s)" in the zone of the machine
// now; a time still to come (a clock or a zone read wrong) is left out, never
// shown as waiting since, nor as a negative age (ss51aj).
func waitingSince(since, now time.Time) string {
	if since.IsZero() || since.After(now) {
		return ""
	}
	return fmt.Sprintf(", waiting since %s (%s)", since.In(task.Zone()).Format("15:04"), now.Sub(since).Round(time.Minute))
}
