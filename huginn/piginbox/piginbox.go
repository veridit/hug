// Package piginbox is how hug hands a message to a PiG session (1n8qd7).
// hug (huginn/internal/harness) writes; hug's PiG extension (pig/hug)
// reads. It depends on nothing else in hug, so the extension's module can
// import it.
package piginbox

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Delivery to a PiG session (1n8qd7). PiG has no daemon to ask: hug's PiG
// extension (pig/hug in this repo), loaded in a pig run whose HUG_USER is
// NAME, says it is there with a presence file and watches an inbox folder
// of its own; it hands what lands there to its session with
// sendUserMessage. Under the PiG agent folder (~/.pig/agent):
//
//	hug/live/NAME/PID.json   the presence: pid, session id, cwd, start
//	hug/inbox/PID/ITEM.json  what hug hands to that process: item, message
//
// The extension claims ITEM.json by renaming it ITEM.json.taken (one
// process takes it, once), sends it, then writes ITEM.json.done (the
// session id) or ITEM.json.err (why not). hug waits for one of them; an
// item nobody claimed in time hug takes back, and says so.

// Presence is one live pig run with hug's extension, as its presence
// file says. PID is the extension's process (pig starts and ends it with
// the run): its inbox is keyed by it.
type Presence struct {
	PID     int       `json:"pid"`
	Session string    `json:"session"`
	Name    string    `json:"name"`
	Cwd     string    `json:"cwd,omitempty"`
	Started time.Time `json:"started"`
	// PPID is the pig process (the extension's parent): an ancestor of
	// every shell and hug mcp the run starts (grw097). SessionFile is
	// the run's session JSONL, where its open tool calls are.
	PPID        int    `json:"ppid,omitempty"`
	SessionFile string `json:"sessionFile,omitempty"`
	// PigStart and RunnerStart are when the pig process and the
	// extension's own process started (Procs), so a later process that
	// takes either pid is not taken for them (0971dm).
	PigStart    string `json:"pigStart,omitempty"`
	RunnerStart string `json:"runnerStart,omitempty"`
	Dir         string `json:"-"` // the PiG agent folder it is in
	// ExtensionGone: hug's extension in this run stopped (pig runs its
	// Go extensions in one process, which can end on its own: 0971dm)
	// while the pig run goes on. The run is still there, so it can be
	// verified and messages filed for it; nothing is pushed to it.
	ExtensionGone bool `json:"-"`
}

// liveness says what is left of run p: its extension runs (live), only its
// pig runs (gone: the extension stopped in a pig run that goes on), or
// neither (dead). procs is read once, when a record needs it. A record
// written before the start times keeps the old rule: its extension's pid.
func liveness(p Presence, procs func() map[int]Proc) (live, gone bool) {
	if p.RunnerStart == "" {
		return pidRunning(p.PID), false
	}
	all := procs()
	if all == nil {
		return pidRunning(p.PID), false
	}
	if r, ok := all[p.PID]; ok && r.Start == p.RunnerStart && (p.PPID == 0 || r.PPID == p.PPID) {
		return true, false
	}
	if g, ok := all[p.PPID]; ok && p.PigStart != "" && g.Start == p.PigStart {
		return false, true
	}
	return false, false
}

// onceProcs is Procs, read at most once.
func onceProcs() func() map[int]Proc {
	var all map[int]Proc
	read := false
	return func() map[int]Proc {
		if !read {
			all, read = Procs(), true
		}
		return all
	}
}

// readPresences are the records in dir, live and gone; dead ones are
// removed.
func readPresences(d, dir string, procs func() map[int]Proc) []Presence {
	var out []Presence
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		var p Presence
		if err != nil || json.Unmarshal(b, &p) != nil || p.PID <= 0 {
			continue
		}
		live, gone := liveness(p, procs)
		if !live && !gone {
			os.Remove(filepath.Join(dir, e.Name()))
			continue
		}
		p.Dir, p.ExtensionGone = d, gone
		out = append(out, p)
	}
	return out
}

// Every pig run with hug's extension says it is there, named or not
// (grw097), so hug msg can tell who runs it:
//
//	hug/runs/PID.json   the run's presence (Name: HUG_USER, may be "")
//
// A name the run gives itself (hug msg name) adds hug/live/NAME/PID.json.

func runsDir(agentDir string) string { return filepath.Join(agentDir, "hug", "runs") }

// RegisterRun writes p's run presence under agentDir; remove takes it
// away.
func RegisterRun(agentDir string, p Presence) (remove func(), err error) {
	dir := runsDir(agentDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	replaced(agentDir, dir, p, true)
	b, _ := json.Marshal(p)
	f := filepath.Join(dir, strconv.Itoa(p.PID)+".json")
	if err := writeAtomic(f, b); err != nil {
		return nil, err
	}
	restoreNames(agentDir, p)
	return func() { os.Remove(f) }, nil
}

// Runs are the pig runs in dirs, named or not, the newest first: live ones,
// and ones whose extension stopped while their pig goes on (ExtensionGone).
// A run whose pig is gone is removed.
func Runs(dirs []string) []Presence {
	var out []Presence
	procs := onceProcs()
	for _, d := range dirs {
		out = append(out, readPresences(d, runsDir(d), procs)...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Started.After(out[j].Started) })
	return out
}

// RunOf is the live run of PiG session session in dirs.
func RunOf(dirs []string, session string) (Presence, bool) {
	if session == "" {
		return Presence{}, false
	}
	var gone *Presence
	for _, p := range Runs(dirs) {
		if p.Session != session {
			continue
		}
		if !p.ExtensionGone {
			return p, true
		}
		if gone == nil {
			g := p
			gone = &g
		}
	}
	if gone != nil {
		return *gone, true // its extension stopped: no live record of the session
	}
	return Presence{}, false
}

// Name gives run p the name name, so hug delivers to it under that name
// (live/NAME/PID.json); old, a name hug gave it before, is taken away.
func Name(p Presence, old, name string) error {
	if old = strings.ToLower(strings.TrimSpace(old)); old != "" && old != strings.ToLower(name) {
		os.Remove(filepath.Join(pigLiveDir(p.Dir, old), strconv.Itoa(p.PID)+".json"))
	}
	p.Name = name
	_, err := Register(p.Dir, p)
	return err
}

// Unname takes every name of pig process pid under agentDir away: its run
// ends. A name the session gave itself belongs to the session, not to this
// extension's life (5cmkj5): each is parked, with the pig and session it was
// given in, and the next run of that session in that pig (a /reload) gets it
// back (RegisterRun). Parked names of a pig that is gone are dropped there.
func Unname(agentDir string, pid int) {
	live := filepath.Join(agentDir, "hug", "live")
	ents, _ := os.ReadDir(live)
	for _, e := range ents {
		f := filepath.Join(live, e.Name(), strconv.Itoa(pid)+".json")
		if b, err := os.ReadFile(f); err == nil {
			var p Presence
			if json.Unmarshal(b, &p) == nil && p.Name != "" && p.Session != "" && p.PPID > 0 && p.PigStart != "" {
				dir := parkedDir(agentDir)
				if os.MkdirAll(dir, 0o700) == nil {
					writeAtomic(filepath.Join(dir, e.Name()+"-"+strconv.Itoa(pid)+".json"), b)
				}
			}
		}
		os.Remove(f)
	}
}

func parkedDir(agentDir string) string { return filepath.Join(agentDir, "hug", "parked") }

// heldByAnother says whether a live run that is not p (another session, or
// another pig's run of it) carries name under agentDir.
func heldByAnother(agentDir, name string, p Presence) bool {
	for _, h := range Named([]string{agentDir}, name) {
		if !h.ExtensionGone && h.PID != p.PID && (h.Session != p.Session || h.PPID != p.PPID) {
			return true
		}
	}
	return false
}

// restoreNames gives run p the parked names of its own session in its own
// pig, and drops the parked names of pigs that are gone.
func restoreNames(agentDir string, p Presence) {
	dir := parkedDir(agentDir)
	ents, _ := os.ReadDir(dir)
	if len(ents) == 0 {
		return
	}
	procs := Procs()
	for _, e := range ents {
		f := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(f)
		var old Presence
		if err != nil || json.Unmarshal(b, &old) != nil {
			os.Remove(f)
			continue
		}
		if procs != nil {
			if pg, ok := procs[old.PPID]; !ok || pg.Start != old.PigStart {
				os.Remove(f) // its pig is gone
				continue
			}
		}
		if old.Session != p.Session || old.PPID != p.PPID || old.PigStart != p.PigStart || old.PID == p.PID {
			continue
		}
		os.Remove(f)
		// Another live session may hold the name by now (after a /new and a
		// much later /resume, or an extension that was down for hours): then
		// the name stays with it and the parked one is dropped, or both would
		// get its messages.
		if heldByAnother(agentDir, old.Name, p) {
			continue
		}
		q := p
		q.Name = old.Name
		Register(agentDir, q)
	}
}

// pigItem is one inbox file: the item hug tracks (opaque here) and the
// message the session gets.
type pigItem struct {
	Item    any    `json:"item"`
	Message string `json:"message"`
}

func pigLiveDir(agentDir, name string) string {
	return filepath.Join(agentDir, "hug", "live", safeName(strings.ToLower(strings.TrimSpace(name))))
}

// InboxDir is the inbox of pig process pid under agentDir.
func InboxDir(agentDir string, pid int) string {
	return filepath.Join(agentDir, "hug", "inbox", strconv.Itoa(pid))
}

// AgentDirs are the PiG agent folders on this machine, as PiG picks
// its own (PIG_CODING_AGENT_DIR, else $PIG_HOME/agent, else
// $XDG_CONFIG_HOME/pig/agent, else ~/.pig/agent): every one that exists.
func AgentDirs(getenv func(string) string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(d string) {
		if d == "" {
			return
		}
		d = filepath.Clean(d)
		if seen[d] {
			return
		}
		seen[d] = true
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			out = append(out, d)
		}
	}
	add(getenv("PIG_CODING_AGENT_DIR"))
	if h := getenv("PIG_HOME"); h != "" {
		add(filepath.Join(h, "agent"))
	}
	if x := getenv("XDG_CONFIG_HOME"); x != "" {
		add(filepath.Join(x, "pig", "agent"))
	}
	if home := getenv("HOME"); home != "" {
		add(filepath.Join(home, ".pig", "agent"))
	} else if home, err := os.UserHomeDir(); err == nil {
		add(filepath.Join(home, ".pig", "agent"))
	}
	return out
}

// Register writes p's presence under agentDir; remove takes it away.
func Register(agentDir string, p Presence) (remove func(), err error) {
	dir := pigLiveDir(agentDir, p.Name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	replaced(agentDir, dir, p, false)
	b, _ := json.Marshal(p)
	f := filepath.Join(dir, strconv.Itoa(p.PID)+".json")
	if err := writeAtomic(f, b); err != nil {
		return nil, err
	}
	return func() { os.Remove(f) }, nil
}

// Named are the live pig runs called name in dirs, the newest
// first. A presence whose process is gone is removed.
func Named(dirs []string, name string) []Presence {
	var out []Presence
	procs := onceProcs()
	for _, d := range dirs {
		out = append(out, readPresences(d, pigLiveDir(d, name), procs)...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Started.After(out[j].Started) })
	return out
}

// Deliver hands message (with item, for the record) to the one live pig
// run called name in dirs that works in the board's repository (in, given
// the folder its extension records: 1kgdex, 85a5ht's rule), as file
// file.json, and waits up to wait for its extension to say it sent it.
// Every run of the name counts; two in the repository are refused, never
// guessed, and one in another repository never gets it. found is false
// when no pig run is called name (nothing to say then); otherwise it
// returns the PiG session that took it and how (via), or why not.
func Deliver(dirs []string, name, file, message string, item any, wait time.Duration, in func(cwd string) bool) (found bool, session, via, reason string) {
	ps := Named(dirs, name)
	if len(ps) == 0 {
		return false, "", "", ""
	}
	var here, elsewhere []Presence
	for _, p := range ps {
		if in(p.Cwd) {
			here = append(here, p)
		} else {
			elsewhere = append(elsewhere, p)
		}
	}
	switch {
	case len(here) > 1:
		var ss []string
		for _, p := range here {
			ss = append(ss, p.Session)
		}
		return true, "", "", "two live PiG sessions named " + name + " in the board's repository (" + strings.Join(ss, ", ") + "): hug cannot tell which, so neither got it"
	case len(here) == 1:
		session, via, reason = DeliverTo(here[0], name, file, message, item, wait)
		return true, session, via, reason
	}
	var at []string
	for _, p := range elsewhere {
		f := p.Cwd
		if f == "" {
			f = "a folder hug's extension did not record"
		}
		at = append(at, p.Session+" in "+f)
	}
	return true, "", "", name + "'s PiG session " + strings.Join(at, ", ") + " works in another repository, which never gets the board's items"
}

// DeliverTo hands message to pig run p (name is what to call it in a
// reason), as Deliver does: the PiG session that took it and how, or why
// not.
func DeliverTo(p Presence, name, file, message string, item any, wait time.Duration) (session, via, reason string) {
	_, session, via, reason = deliverTo(p, name, file, message, item, wait)
	return session, via, reason
}

// deliverTo is DeliverTo's body; found is always true.
func deliverTo(p Presence, name, file, message string, item any, wait time.Duration) (found bool, session, via, reason string) {
	who := name + "'s PiG session " + p.Session + " (hug's PiG extension, pid " + strconv.Itoa(p.PID) + ")"
	if p.ExtensionGone {
		return true, "", "", GoneReason(name, p)
	}
	inbox := InboxDir(p.Dir, p.PID)
	if err := os.MkdirAll(inbox, 0o700); err != nil {
		return true, "", "", "cannot write " + who + "'s hug inbox: " + err.Error()
	}
	b, _ := json.Marshal(pigItem{Item: item, Message: message})
	f := filepath.Join(inbox, safeName(file)+".json")
	os.Remove(f + ".done")
	os.Remove(f + ".err")
	if err := writeAtomic(f, b); err != nil {
		return true, "", "", "cannot write " + who + "'s hug inbox: " + err.Error()
	}
	result := func() (bool, string, string) {
		if b, err := os.ReadFile(f + ".done"); err == nil {
			os.Remove(f + ".done")
			return true, strings.TrimSpace(string(b)), ""
		}
		if b, err := os.ReadFile(f + ".err"); err == nil {
			os.Remove(f + ".err")
			return true, "", who + " could not take it: " + strings.TrimSpace(string(b))
		}
		return false, "", ""
	}
	end := time.Now().Add(wait)
	for {
		if ok, sid, why := result(); ok {
			if why != "" {
				return true, "", "", why
			}
			if sid == "" {
				sid = p.Session
			}
			return true, sid, "hug's PiG extension, pid " + strconv.Itoa(p.PID), ""
		}
		if time.Now().After(end) {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	// Not answered: take it back unless the extension has claimed it.
	if err := os.Remove(f); err == nil || !errors.Is(err, os.ErrNotExist) {
		return true, "", "", who + " did not take it within " + wait.String()
	}
	// Claimed: the send is under way; give it as long again.
	for end = time.Now().Add(wait); time.Now().Before(end); time.Sleep(25 * time.Millisecond) {
		if ok, sid, why := result(); ok {
			if why != "" {
				return true, "", "", why
			}
			if sid == "" {
				sid = p.Session
			}
			return true, sid, "hug's PiG extension, pid " + strconv.Itoa(p.PID), ""
		}
	}
	return true, "", "", who + " took it but did not say it sent it within " + (2 * wait).String()
}

// Take is the extension's side: it claims each item in the inbox
// of pig process pid under agentDir, hands its message to send, and
// writes what happened for hug (the session id, or the error). It
// returns how many it sent.
func Take(agentDir string, pid int, session string, send func(message string) error) int {
	inbox := InboxDir(agentDir, pid)
	ents, err := os.ReadDir(inbox)
	if err != nil {
		return 0
	}
	sent := 0
	for _, e := range ents {
		n := e.Name()
		if strings.HasPrefix(n, ".") || !strings.HasSuffix(n, ".json") {
			continue
		}
		f := filepath.Join(inbox, n)
		if os.Rename(f, f+".taken") != nil {
			continue // hug took it back
		}
		b, err := os.ReadFile(f + ".taken")
		var pi pigItem
		if err == nil {
			err = json.Unmarshal(b, &pi)
		}
		if err == nil && strings.TrimSpace(pi.Message) == "" {
			err = errors.New("the item has no message")
		}
		if err == nil {
			err = send(pi.Message)
		}
		if err != nil {
			writeAtomic(f+".err", []byte(err.Error()))
		} else {
			writeAtomic(f+".done", []byte(session))
			sent++
		}
		os.Remove(f + ".taken")
	}
	return sent
}

// writeAtomic writes b to f through a dot file beside it.
func writeAtomic(f string, b []byte) error {
	tmp := filepath.Join(filepath.Dir(f), "."+filepath.Base(f)+".tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f)
}

func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == '.' {
			return '_'
		}
		return r
	}, s)
}

// replaced removes, from dir, the records an earlier extension of p's pig
// left (a /reload starts hug's extension again in the same pig, as a new
// process: finch's H2), and hands what waits in their inboxes to p's. The
// same pig is the same pid AND start (finch's M3): a record of a dead pig
// whose pid a new pig took is removed and hands over nothing. With names
// (RegisterRun), a name the old extension's run had (hug msg name) goes to
// p's (finch's M2): the name is the pig's, not its extension process's.
func replaced(agentDir, dir string, p Presence, names bool) {
	if p.PPID <= 0 {
		return
	}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") || e.Name() == strconv.Itoa(p.PID)+".json" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		var old Presence
		if err != nil || json.Unmarshal(b, &old) != nil || old.PPID != p.PPID || old.PID == p.PID {
			continue
		}
		samePig := p.PigStart != "" && old.PigStart == p.PigStart
		if !samePig && (p.PigStart == "" || old.PigStart == "") {
			continue // cannot tell: the record keeps the old rule
		}
		os.Remove(filepath.Join(dir, e.Name()))
		if !samePig {
			continue // a dead pig's record: nothing of it is p's
		}
		from, to := InboxDir(agentDir, old.PID), InboxDir(agentDir, p.PID)
		items, _ := os.ReadDir(from)
		if len(items) > 0 {
			os.MkdirAll(to, 0o700)
		}
		for _, it := range items {
			os.Rename(filepath.Join(from, it.Name()), filepath.Join(to, it.Name()))
		}
		os.Remove(from)
		if names {
			rename(agentDir, old.PID, p)
		}
	}
}

// rename moves every name of extension process pid under agentDir to run
// p (live/NAME/PID.json becomes live/NAME/P.json, with p's fields).
func rename(agentDir string, pid int, p Presence) {
	live := filepath.Join(agentDir, "hug", "live")
	ents, _ := os.ReadDir(live)
	for _, e := range ents {
		f := filepath.Join(live, e.Name(), strconv.Itoa(pid)+".json")
		b, err := os.ReadFile(f)
		var old Presence
		if err != nil || json.Unmarshal(b, &old) != nil {
			continue
		}
		n := p
		if n.Name = old.Name; n.Name == "" {
			n.Name = e.Name()
		}
		nb, _ := json.Marshal(n)
		if writeAtomic(filepath.Join(live, e.Name(), strconv.Itoa(p.PID)+".json"), nb) == nil {
			os.Remove(f)
		}
	}
}

// GoneReason is why nothing is pushed to run p, whose extension stopped
// while its pig goes on, with what restores it: a person types /reload in
// that pig, or the session is started again (finch's H4: the run cannot be
// told itself, nothing reaches it).
func GoneReason(name string, p Presence) string {
	who := "PiG session " + p.Session
	if name != "" {
		who = name + "'s " + who
	}
	return who + ": hug's PiG extension stopped in that pig (pid " + strconv.Itoa(p.PPID) + "), which runs on, so nothing reaches it until /reload is typed in it (or it is started again: pig --session " + p.Session + ")"
}

// Stopped is the run of pig process pig in dirs whose hug extension stopped
// while pig runs on (0971dm), so the session can be told on its next hug
// tool result (finch's H4). Cheap while the extension runs: one process
// is looked at (ProcOf); the system's process list is read only when no
// extension of pig's runs.
func Stopped(dirs []string, pig int) (Presence, bool) {
	mine := false
	for _, d := range dirs {
		ents, _ := os.ReadDir(runsDir(d))
		for _, e := range ents {
			if strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") {
				continue // a write under way (writeAtomic's dot file), not a record
			}
			b, err := os.ReadFile(filepath.Join(runsDir(d), e.Name()))
			var p Presence
			if err != nil || json.Unmarshal(b, &p) != nil || p.PPID != pig || p.PID <= 0 {
				continue
			}
			if pidRunning(p.PID) {
				// Its pid runs: the extension, unless another process
				// took the pid since (finch's S1). One process looked at.
				if p.RunnerStart == "" {
					return Presence{}, false
				}
				if r, ok := ProcOf(p.PID); !ok || (r.Start == p.RunnerStart && r.PPID == pig) {
					return Presence{}, false
				}
			}
			mine = true
		}
	}
	if !mine {
		return Presence{}, false
	}
	for _, p := range Runs(dirs) {
		if p.PPID == pig && p.ExtensionGone {
			return p, true
		}
	}
	return Presence{}, false
}

// NamedRuns are every live pig run that has a name in dirs, under
// live/NAME (a name hug gave it or it gave itself), the newest first. Its
// hug/runs record says "" when it took the name after it started (7q13bz).
func NamedRuns(dirs []string) []Presence {
	var out []Presence
	procs := onceProcs()
	for _, d := range dirs {
		ents, _ := os.ReadDir(filepath.Join(d, "hug", "live"))
		for _, e := range ents {
			if e.IsDir() {
				out = append(out, readPresences(d, filepath.Join(d, "hug", "live", e.Name()), procs)...)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Started.After(out[j].Started) })
	return out
}
