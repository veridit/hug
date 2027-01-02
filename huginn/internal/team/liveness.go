package team

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/internal/cond"
)

// pg9hn8: one rule for each doing task of the member, once a minute (the
// watcher's liveStep), from signals hug already has, no model call:
//
//	working       the pig session log grew in the last StallGrace, or a tool call
//	              is open in it (busy: told once at HangGrace, see below)
//	live wait     every recorded wait is checked and one still pends: a CI run gh
//	              says is not completed, a condition hug checks that is not met,
//	              a date not reached, a question or review not yet answered
//	stalled       the rest, since max(last activity, when the last wait resolved)
//
// A tool call that works is not a hang (8hbzkf): with the processes under the
// member's pig readable (Config.Tree), the silence that counts is time in which
// no process of the tree used CPU (more than 1% of the time between two looks),
// started or ended and the log did not grow, on awake time: a look adds at most
// one LivePoll, so a Mac that slept adds one look, not the sleep. Told once, with
// what the tree waits in. Without a reading the rule is the wall time since the
// log last grew.
//
// A stalled member is poked (piginbox.Poker: PokeCap per unchanged state),
// then the coordinator is told once. A tool call open and the log silent for
// HangGrace is a hang: the coordinator is told once, naming the tool; the
// member is busy, so it is not poked. A wait hug cannot see pending (the run
// has completed, the date has passed, nothing is named) is no wait, however
// long the task still records it.

// StallGrace is how long a member may be silent, with nothing pending, before
// it is stalled: the same five minutes the idle notice (h31csj) always used.
const StallGrace = piginbox.IdleGrace

// HangGrace is how long a log may stay silent with a tool call open before the
// coordinator is told.
const HangGrace = 15 * time.Minute

// DeadGrace is how long a turn that has not ended may go with no activity in
// its log, and no tool call open, before it is a dead turn (ez1c9h): the model
// stream died. It is HangGrace: the same silence a tool call gets.
const DeadGrace = HangGrace

// RestartCap is how many times a task's member is restarted in RestartWindow.
const (
	RestartCap    = 2
	RestartWindow = time.Hour
)

// BlindGrace is how long a pig may run before hug says it cannot see its
// session: the log is written when the first turn starts.
const BlindGrace = 2 * time.Minute

// LivePoll is how often the classifier looks.
const LivePoll = time.Minute

// DoingRows lists the member's doing tasks as hug task ls --state doing
// --mine --jsonl prints them, from the member's folder dir.
var DoingRows func(name, dir string) ([]byte, error)

// SessionLog is the path of the member's pig session log ("" when unknown).
var SessionLog func() string

// StopPig stops the member's pig so that hug team run can start it again on
// its session log (ez1c9h).
var StopPig = stopPig

// PokeSender is who a poke is from: the member reads that hug team run poked.
const PokeSender = "hug team run"

// PokeMember sends text to the member's session, from sender.
var PokeMember func(sender, name, dir, text string) error

type liveState struct {
	last      time.Time
	pokers    map[string]*piginbox.Poker
	lastPoke  map[string]time.Time
	told      map[string]bool        // task: the coordinator was told of this stall
	blindTold bool                   // the coordinator was told hug cannot see the session
	hangTold  map[string]bool        // tool call id
	restarts  map[string][]time.Time // task: when its member's pig was restarted (ez1c9h)
	restartAt time.Time              // the last restart: its quiet is not a dead turn
	capTold   map[string]bool        // task: the coordinator was told restarts stopped
	tool      toolWatch              // the open tool call's processes (8hbzkf)
}

type liveRow struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Stage   string `json:"stage"`
	Waiting struct {
		On    string `json:"on"`
		Until string `json:"until"`
	} `json:"waiting"`
	Waits []struct {
		Text string `json:"text"`
		Met  bool   `json:"met"`
	} `json:"waits"`
}

func (w *watcher) liveStep() {
	c := w.c
	if DoingRows == nil && !c.foreman {
		return
	}
	now := c.now()
	st := &w.live
	if !st.last.IsZero() && now.Sub(st.last) < LivePoll {
		return
	}
	st.last = now
	if c.foreman {
		w.noteSession("")
		w.foremanLive(now)
		return
	}
	rows, err := w.doingRows()
	if err != nil {
		return
	}
	var logPath string
	if SessionLog != nil {
		logPath = SessionLog()
	}
	w.noteSessionAt(logPath, firstDoingID(rows))
	logAt := lastActivity(logPath)
	marker, hasMarker := piginbox.ReadIdle(c.IdleMarkerPath())
	// Without a log hug cannot see a turn: the member is working unless its
	// turn-end marker stands.
	act := logAt
	if hasMarker && marker.At.After(act) {
		act = marker.At
	}
	blind := act.IsZero()
	if !blind {
		st.blindTold = false
	}
	tool, call, callAt := openTool(logPath)
	silent, idleIn, watched := now.Sub(logAt), "", false
	if call != "" && !logAt.IsZero() {
		if q, in, ok := w.silence(call, callAt, logAt, now); ok {
			silent, idleIn, watched = q, in, true
		}
	} else {
		st.tool = toolWatch{}
	}
	for _, line := range strings.Split(string(rows), "\n") {
		var row liveRow
		if json.Unmarshal([]byte(line), &row) != nil || row.ID == "" {
			continue
		}
		if row.Stage != "active" && row.Stage != "waiting" {
			continue // a question or a review is a live wait: a person answers it
		}
		id := row.ID
		if call != "" && !logAt.IsZero() && silent >= HangGrace {
			if st.hangTold == nil {
				st.hangTold = map[string]bool{}
			}
			if !st.hangTold[call] {
				st.hangTold[call] = true
				if watched {
					w.tell(fmt.Sprintf("hug team run: %s has a tool call open (%s) and nothing under it has worked for %s, working on %s: it may be hung; %s.\nfix: hug task show %s", c.Name, tool, silent.Round(time.Minute), id, idleIn, id))
				} else {
					w.tell(fmt.Sprintf("hug team run: %s has a tool call open and its session log has not grown for %s (%s), working on %s: it may be hung.\nfix: hug task show %s", c.Name, now.Sub(logAt).Round(time.Minute), tool, id, id))
				}
			}
			delete(st.told, id)
			continue
		}
		last := act
		if p := st.lastPoke[id]; p.After(last) {
			last = p
		}
		if blind {
			// A wait counts only while hug can see it, and so does work: with no
			// log and no marker hug cannot tell. Told once per episode; not
			// poked, the member may be working.
			if c.rs != nil && now.Sub(c.rs.startedAt()) < BlindGrace {
				continue // the pig has only just started: its log is not written yet
			}
			if !st.blindTold {
				st.blindTold = true
				w.tell(fmt.Sprintf("hug team run: cannot see %s's session (no pig log found, no turn-end marker); hug cannot tell whether it works on %s.\nfix: hug team ls", c.Name, id))
			}
			continue
		}
		if call == "" && row.Stage == "active" && !(hasMarker && marker.At.After(logAt)) {
			// ez1c9h: the turn has not ended, no tool call is open, and nothing
			// new in the log for DeadGrace: the model stream died.
			quiet := logAt
			if st.restartAt.After(quiet) {
				quiet = st.restartAt
			}
			if now.Sub(quiet) >= DeadGrace && w.deadTurn(id, logPath, logAt, now) {
				continue
			}
		}
		if call != "" {
			delete(st.told, id) // working: a later stall is a new episode
			continue
		}
		since := last
		var dead string
		if row.Stage == "waiting" {
			live, resolved, why := w.waits(row, now)
			if live {
				delete(st.told, id)
				continue
			}
			dead = why
			if resolved.After(since) {
				since = resolved
			}
		}
		if now.Sub(since) < StallGrace {
			if now.Sub(last) < StallGrace {
				delete(st.told, id) // working: a later stall is a new episode
			}
			continue
		}
		// The poke is built from rows read now: review_cover and review_tip come
		// from git, which a commit changes without writing a board file, so the
		// memo (doingRows) may be old. Only a stall that is due gets here.
		if fresh, err := DoingRows(c.Name, c.Cwd); err == nil {
			rows = fresh
			for _, l := range strings.Split(string(fresh), "\n") {
				var fr liveRow
				if json.Unmarshal([]byte(l), &fr) == nil && fr.ID == id {
					line = l
				}
			}
		}
		w.stalled(id, line, rows, dead, now, since)
	}
}

// deadTurn stops the member's pig and asks Run to start it again on the same
// session log, at most RestartCap times per task per RestartWindow; past that
// the coordinator is told once and nothing more is done. It reports whether it
// handled the member (false: this run cannot restart, the stalled path goes on).
func (w *watcher) deadTurn(id, logPath string, logAt, now time.Time) bool {
	c := w.c
	st := &w.live
	if c.rs == nil || StopPig == nil || logPath == "" {
		return false
	}
	if st.restarts == nil {
		st.restarts, st.capTold = map[string][]time.Time{}, map[string]bool{}
	}
	var in []time.Time
	for _, t := range st.restarts[id] {
		if now.Sub(t) < RestartWindow {
			in = append(in, t)
		}
	}
	st.restarts[id] = in
	at := logAt.UTC().Format("15:04Z")
	if len(in) >= RestartCap {
		if !st.capTold[id] {
			st.capTold[id] = true
			w.tell(fmt.Sprintf("hug team run: %s's model stream died again on %s (no output since %s) after %d restarts in the last hour; no more restarts.\nfix: hug task show %s", c.Name, id, at, len(in), id))
		}
		return true
	}
	c.rs.set(&restartReq{session: logPath, msg: fmt.Sprintf("hug team run: your model stream died at %s (no output since); continue %s from where you were.", at, id)})
	if err := StopPig(); err != nil {
		c.rs.set(nil)
		fmt.Fprintf(c.Out, "hug team run: could not stop %s's pig: %v\n", c.Name, err)
		return false
	}
	st.restarts[id] = append(in, now)
	st.restartAt = now
	delete(st.capTold, id)
	w.tell(fmt.Sprintf("hug team run: %s's model stream died on %s (no output since %s): stopped its pig and started it again on its session log (restart %d of %d this hour).\nfix: hug task show %s", c.Name, id, at, len(in)+1, RestartCap, id))
	return true
}

// lastActivity is when the session log last had an entry that is not a usage
// kind=cache_warm line, read from the tail of the log: pig writes those while a
// dead stream sits there, and they bump the mtime. A log whose tail has no
// timestamped entry at all falls back to the mtime; one whose tail is only
// cache_warm lines is as old as the oldest of them. Zero when there is no log.
func lastActivity(path string) time.Time {
	if path == "" {
		return time.Time{}
	}
	f, err := os.Open(path)
	if err != nil {
		return time.Time{}
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return time.Time{}
	}
	const tailBytes = 256 << 10
	if fi.Size() > tailBytes {
		f.Seek(fi.Size()-tailBytes, io.SeekStart)
	}
	b, _ := io.ReadAll(f)
	var act, warm time.Time
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64<<10), tailBytes+1)
	for sc.Scan() {
		var l struct {
			Type      string `json:"type"`
			Kind      string `json:"kind"`
			Timestamp string `json:"timestamp"`
		}
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, l.Timestamp)
		if err != nil {
			continue
		}
		if l.Type == "usage" && l.Kind == "cache_warm" {
			if warm.IsZero() || t.Before(warm) {
				warm = t
			}
			continue
		}
		if t.After(act) {
			act = t
		}
	}
	switch {
	case !act.IsZero():
		return act
	case !warm.IsZero():
		return warm
	}
	return fi.ModTime()
}

// waits checks each recorded wait of a waiting task: whether any still
// pends, when the last that ended did, and what ended. A run gh cannot read
// pends (ciStep tells the coordinator of it after CIUnknownGrace); hug checks
// its own conditions itself.
func (w *watcher) waits(row liveRow, now time.Time) (live bool, resolved time.Time, why string) {
	var ended []string
	for _, wt := range row.Waits {
		cd, err := cond.Parse(wt.Text)
		if err == nil && cd.Kind == cond.CI {
			r, ok := w.runs[cd.Ref]
			if !ok || !r.Known || !r.Finished {
				live = true
				continue
			}
			ended = append(ended, "CI run "+cd.Ref+" finished ("+r.Seen+")")
			if r.At.After(resolved) {
				resolved = r.At
			}
			continue
		}
		if !wt.Met {
			live = true
			continue
		}
		ended = append(ended, wt.Text)
	}
	if u := strings.TrimSpace(row.Waiting.Until); u != "" {
		if d, err := time.ParseInLocation("2006-01-02", u, task.Zone()); err == nil {
			if now.Before(d) {
				live = true
			} else {
				ended = append(ended, "the date "+u+" has come")
				if d.After(resolved) {
					resolved = d
				}
			}
		}
	}
	// "the next release" is the wait hug writes for a landed task and the
	// release ends (task.LandWaitOn, afterrelease.go): live, not forgotten
	// (env0x9).
	if strings.EqualFold(strings.TrimSpace(row.Waiting.On), task.LandWaitOn) {
		live = true
	}
	if live {
		return true, resolved, ""
	}
	if len(ended) == 0 {
		return false, resolved, "the wait names nothing hug can see pending (no CI run, condition or date)"
	}
	return false, resolved, strings.Join(ended, "; ")
}

// stalled pokes the member, PokeCap times per unchanged state, then tells the
// coordinator once for as long as the member stays stalled.
func (w *watcher) stalled(id, line string, rows []byte, dead string, now, since time.Time) {
	c := w.c
	st := &w.live
	if st.pokers == nil {
		st.pokers, st.lastPoke, st.told = map[string]*piginbox.Poker{}, map[string]time.Time{}, map[string]bool{}
	}
	p := st.pokers[id]
	if p == nil {
		p = &piginbox.Poker{}
		st.pokers[id] = p
	}
	text, capped := p.Poke([]byte(line), piginbox.TaskHead(c.Cwd, rows), dead)
	if text != "" && PokeMember != nil {
		st.lastPoke[id] = now
		if err := PokeMember(PokeSender, c.Name, c.Cwd, text); err != nil {
			fmt.Fprintf(c.Out, "hug team run: could not poke %s: %v\n", c.Name, err)
			capped = true
		} else {
			return
		}
	}
	if !capped || st.told[id] {
		return
	}
	st.told[id] = true
	what := "nothing recorded will wake it"
	if dead != "" {
		what = "its wait is over: " + dead
	}
	w.tell(fmt.Sprintf("hug team run: %s has been idle for %s with %s still doing (%s) and the pokes are used up or have nothing to say.\nfix: hug task show %s", c.Name, now.Sub(since).Round(time.Minute), id, what, id))
}

// openTool is the newest tool call in the tail of the pig session log that has
// no result yet: its name (with the first line of a bash command) and id.
func openTool(path string) (name, id string, at time.Time) {
	if path == "" {
		return "", "", time.Time{}
	}
	f, err := os.Open(path)
	if err != nil {
		return "", "", time.Time{}
	}
	defer f.Close()
	const tailBytes = 256 << 10
	if fi, err := f.Stat(); err == nil && fi.Size() > tailBytes {
		f.Seek(fi.Size()-tailBytes, io.SeekStart)
	}
	b, _ := io.ReadAll(f)
	type call struct {
		id, name string
		at       time.Time // the log entry's timestamp: when the call was written
	}
	var calls []call
	answered := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64<<10), tailBytes+1)
	for sc.Scan() {
		var l struct {
			Timestamp string `json:"timestamp"`
			Message   struct {
				Role       string `json:"role"`
				ToolCallID string `json:"toolCallId"`
				Content    []struct {
					Type      string         `json:"type"`
					ID        string         `json:"id"`
					Name      string         `json:"name"`
					Arguments map[string]any `json:"arguments"`
				} `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		switch l.Message.Role {
		case "assistant":
			for _, cc := range l.Message.Content {
				if cc.Type == "toolCall" && cc.ID != "" {
					n := cc.Name
					if cmd, ok := cc.Arguments["command"].(string); ok {
						if i := strings.IndexByte(cmd, '\n'); i >= 0 {
							cmd = cmd[:i]
						}
						if len(cmd) > 80 {
							cmd = cmd[:80] + "..."
						}
						n += ": " + cmd
					}
					ts, _ := time.Parse(time.RFC3339Nano, l.Timestamp)
					calls = append(calls, call{cc.ID, n, ts})
				}
			}
		case "toolResult":
			answered[l.Message.ToolCallID] = true
		}
	}
	for i := len(calls) - 1; i >= 0; i-- {
		if !answered[calls[i].id] {
			return calls[i].name, calls[i].id, calls[i].at
		}
	}
	return "", "", time.Time{}
}

// noteSession keeps what a restart needs: the pig's session log, in the run
// (for a resume marker) and in the record (for a start after the run is gone).
func (w *watcher) noteSession(task string) {
	if SessionLog == nil {
		return
	}
	w.noteSessionAt(SessionLog(), task)
}

func (w *watcher) noteSessionAt(path, task string) {
	if path == "" || (path == w.sess && task == w.sessTask) {
		return
	}
	w.sess, w.sessTask = path, task
	if w.c.rs != nil {
		w.c.rs.setSession(path)
	}
	w.c.writeSessionRecord(w.c.Name, path, task)
}
