package msg

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// qsv5yk: a wake is a message with a due time. It is filed in the repo's
// post office like any message (the branch is the truth), kept out of the
// inbox until due, and listed by hug msg wakes. The machine that set it
// also writes one small file in hug's data dir (Env.WakeFile) naming each
// pending wake: the mcp's timer, the team run's step and a hug call look at
// that file only (a stat, then a small read) and open the post office when
// something is due. The claim is a receipt, receipt/ID/wake.json: a post
// office never rewrites a file, so of two firers, or a firer and a cancel,
// one files it and the other is refused. The claim comes before the push:
// a push that fails leaves the message filed and unread, in the inbox.

// wakePath is the receipt that settles a wake: fired or cancelled.
func wakePath(id string) string { return "receipt/" + id + "/wake.json" }

type wakeReceipt struct {
	Kind string `json:"kind"` // fired or cancelled
	At   string `json:"at"`
	Due  string `json:"due,omitempty"`
}

type wakeEntry struct {
	ID      string `json:"id"`
	Repo    string `json:"repo"` // the repository's git dir: its post office
	Name    string `json:"name"`
	Due     string `json:"due"`
	Problem string `json:"problem,omitempty"`    // why it can never fire: the timers leave it, hug msg wakes tries again
	LastErr string `json:"last_error,omitempty"` // why the last try failed for a passing reason: still due, tried at the next poll
}

type wakeFile struct {
	Wakes []wakeEntry `json:"wakes"`
}

// parseAt reads --at: YYYY-MM-DD HH:MM (local), an RFC 3339 time, or +DURATION
// from now (+5m, +2h). It must be after now.
func parseAt(s string, now time.Time) (time.Time, error) {
	s = strings.TrimSpace(s)
	var t time.Time
	var err error
	switch {
	case strings.HasPrefix(s, "+"):
		var d time.Duration
		if d, err = time.ParseDuration(s[1:]); err == nil {
			t = now.Add(d)
		}
	case strings.Contains(s, "T"):
		t, err = time.Parse(time.RFC3339, s)
	default:
		t, err = time.ParseInLocation("2006-01-02 15:04", s, time.Local)
	}
	if err != nil {
		return time.Time{}, usage("--at takes a time, not "+fmt.Sprintf("%q", s), `hug msg send TO "text" --at "2026-12-26 09:00"  (or +5m, +2h, or an RFC 3339 time)`)
	}
	if !t.After(now) {
		return time.Time{}, usage("--at "+s+" is not in the future", `hug msg send TO "text" --at +5m`)
	}
	return t.UTC().Truncate(time.Second), nil
}

// withWakeFile runs f on the pending wakes under a lock file; f returns
// whether to write them back. A missing WakeFile is an empty list.
func (e Env) withWakeFile(f func(*wakeFile) bool) error {
	if e.WakeFile == "" {
		return fmt.Errorf("no data folder to keep pending wakes in")
	}
	if err := os.MkdirAll(filepath.Dir(e.WakeFile), 0o755); err != nil {
		return err
	}
	lock := e.WakeFile + ".lock"
	for i := 0; ; i++ {
		l, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			l.Close()
			break
		}
		if st, serr := os.Stat(lock); serr == nil && time.Since(st.ModTime()) > 10*time.Second {
			os.Remove(lock) // a crashed writer's
			continue
		}
		if i > 2000 {
			return fmt.Errorf("the pending-wakes file is locked: %s", lock)
		}
		time.Sleep(time.Millisecond)
	}
	defer os.Remove(lock)
	var wf wakeFile
	if b, err := os.ReadFile(e.WakeFile); err == nil {
		json.Unmarshal(b, &wf)
	}
	if !f(&wf) {
		return nil
	}
	b, _ := json.MarshalIndent(wf, "", "  ")
	tmp := e.WakeFile + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, e.WakeFile)
}

func (e Env) noteWake(o Office, m Message) error {
	return e.withWakeFile(func(wf *wakeFile) bool {
		for _, w := range wf.Wakes {
			if w.ID == m.ID {
				return false
			}
		}
		wf.Wakes = append(wf.Wakes, wakeEntry{ID: m.ID, Repo: o.GitDir, Name: m.To.Name, Due: m.Due})
		return true
	})
}

// hidden reports whether message m stays out of the inbox: a wake not yet
// due, or one cancelled (wr is its wake receipt, nil when it has none).
func (e Env) hidden(m Message, wr *wakeReceipt) bool {
	if m.Due == "" {
		return false
	}
	if due, err := time.Parse(time.RFC3339, m.Due); err == nil && due.After(e.Now()) {
		return true
	}
	return wr != nil && wr.Kind == "cancelled"
}

// wakeReceipts reads, in one git call, the wake receipts of the wakes among
// ms that have one (have: the receipt paths of the office). No wake with a
// receipt among them: no call.
func wakeReceipts(o Office, ms []Message, have map[string]bool) map[string]*wakeReceipt {
	var paths []string
	for _, m := range ms {
		if m.Due != "" && have[wakePath(m.ID)] {
			paths = append(paths, wakePath(m.ID))
		}
	}
	out := map[string]*wakeReceipt{}
	for p, b := range o.readPaths(paths) {
		var r wakeReceipt
		if json.Unmarshal(b, &r) == nil {
			out[strings.Split(p, "/")[1]] = &r
		}
	}
	return out
}

// wakeNote says what a wake was: "wake set by crab for 2026-12-26 09:00,
// fired 11:42 (2 h 42 min late)". Not late (under two minutes): no word.
func wakeNote(m Message, r wakeReceipt) string {
	by := m.From.Name
	if by == "" {
		by = m.From.Session
	}
	due, _ := time.Parse(time.RFC3339, m.Due)
	s := "wake set by " + by + " for " + due.Local().Format("2006-01-02 15:04")
	if at, err := time.Parse(time.RFC3339, r.At); err == nil && r.Kind == "fired" {
		if l := lateWords(at.Sub(due)); l != "" {
			s += ", fired " + at.Local().Format("15:04") + " (" + l + ")"
		}
	}
	return s
}

func printWakes(out io.Writer, ws []Reply, r Reply) {
	if len(ws) == 0 {
		fmt.Fprintln(out, "no pending wakes")
	}
	for _, w := range ws {
		due, _ := time.Parse(time.RFC3339, fmt.Sprint(w["due"]))
		text := strings.Join(strings.Fields(fmt.Sprint(w["text"])), " ")
		if len([]rune(text)) > 60 {
			text = string([]rune(text)[:60]) + "…"
		}
		fmt.Fprintf(out, "%s  %s  to %s  by %s  %s  %s\n", w["id"], due.Local().Format("2006-01-02 15:04"), w["to"], w["from"], w["state"], text)
	}
	if ps, ok := r["problems"].([]string); ok {
		for _, p := range ps {
			fmt.Fprintln(out, "problem: "+p)
		}
	}
}

// lateWords is how late a wake is: "" when under two minutes.
func lateWords(late time.Duration) string {
	if late < 2*time.Minute {
		return ""
	}
	h, m := int(late.Hours()), int(late.Minutes())%60
	if h == 0 {
		return fmt.Sprintf("%d min late", m)
	}
	return fmt.Sprintf("%d h %d min late", h, m)
}

// FireDue fires every wake that has come due, for every repository the
// pending file names, whichever folder this process runs in. It returns how
// many it fired. Nothing pending, or nothing due: no git process.
func (e Env) FireDue() int {
	if e.WakeFile == "" {
		return 0
	}
	now := e.Now()
	if !WakesDue(e.WakeFile, now) {
		return 0
	}
	var due []wakeEntry
	e.withWakeFile(func(wf *wakeFile) bool {
		for _, w := range wf.Wakes {
			if t, err := time.Parse(time.RFC3339, w.Due); err == nil && !t.After(now) && w.Problem == "" {
				due = append(due, w)
			}
		}
		return false
	})
	fired := 0
	settled := map[string]bool{}
	problems := map[string]string{}
	passings := map[string]string{}
	for _, w := range due {
		ok, done, problem, passing := e.fire(now, w)
		if ok {
			fired++
		}
		if done {
			settled[w.ID] = true
		} else if problem != "" {
			problems[w.ID] = problem
		} else if passing != "" {
			passings[w.ID] = passing
		}
	}
	if len(settled) > 0 || len(problems) > 0 || len(passings) > 0 {
		e.withWakeFile(func(wf *wakeFile) bool {
			out := wf.Wakes[:0]
			for _, w := range wf.Wakes {
				if settled[w.ID] {
					continue
				}
				if p, ok := problems[w.ID]; ok {
					w.Problem = p
				}
				if p, ok := passings[w.ID]; ok {
					w.LastErr = p
				}
				out = append(out, w)
			}
			wf.Wakes = out
			return true
		})
	}
	return fired
}

// fire claims and pushes one due wake. done: the entry leaves the file
// (fired by us or settled by someone else); problem: why it stays.
func (e Env) fire(now time.Time, w wakeEntry) (fired, done bool, problem, passing string) {
	if _, err := os.Stat(w.Repo); err != nil {
		return false, false, "the repository's post office " + w.Repo + " cannot be read: " + err.Error(), ""
	}
	o := Office{Level: Repo, GitDir: w.Repo}
	if _, err := o.read(wakePath(w.ID)); err == nil {
		return false, true, "", ""
	}
	body, err := o.read("msg/" + w.ID + ".json")
	var m Message
	if err != nil || json.Unmarshal(body, &m) != nil {
		return false, false, "the wake " + w.ID + " is not on the branch hug/messages of " + w.Repo, ""
	}
	rb, _ := json.MarshalIndent(wakeReceipt{Kind: "fired", At: now.UTC().Format(time.RFC3339), Due: m.Due}, "", "  ")
	err = nil
	if e.beforeClaim != nil {
		err = e.beforeClaim()
	}
	if err == nil {
		err = o.add("hug msg wake "+m.ID+" fired", map[string][]byte{wakePath(m.ID): append(rb, '\n')})
	}
	if err != nil {
		if _, rerr := o.read(wakePath(m.ID)); rerr == nil {
			return false, true, "", "" // lost the claim: another firer, or a cancel
		}
		// Git busy, a lock, a lost race that left no receipt: the wake stays
		// due and the next poll tries again; hug msg wakes shows the error.
		return false, false, "", "could not claim the wake: " + err.Error()
	}
	rec := wakeReceipt{Kind: "fired", At: now.UTC().Format(time.RFC3339), Due: m.Due}
	pm := m
	pm.To = e.wakeTarget(o, m)
	pm.Text = wakeNote(m, rec) + ": " + m.Text
	sk := &sink{}
	to := pm.To
	if to.Harness == hTeam {
		if e.markWaiting(sk, o, pm) == nil {
			if mk := e.waitingMarker(w.Repo, to.Name); mk != "" {
				os.MkdirAll(filepath.Dir(mk), 0o755)
				os.WriteFile(mk, []byte(m.ID+"\n"), 0o644)
			}
		}
		return true, true, "", ""
	}
	// Read between due and fired (up to one poll): not pushed again.
	for _, p := range o.list("receipt/" + m.ID) {
		if strings.Contains(p, "/read-") {
			return true, true, "", ""
		}
	}
	if tried, ok, _, reason := e.push(pm); tried {
		if ok {
			b, _ := json.MarshalIndent(Receipt{ID: m.ID, At: now.UTC().Format(time.RFC3339), Kind: "delivered", Reader: to}, "", "  ")
			sk.add(o, "hug msg delivered "+m.ID+" to "+to.Name, map[string][]byte{deliveredPath(m.ID, to): append(b, '\n')})
		} else if to.Harness == hAgy && strings.HasPrefix(reason, noServerPrefix) {
			e.markWaiting(sk, o, pm)
		}
	}
	return true, true, "", ""
}

// wakeTarget is who a wake goes to when it fires: the session of the name
// in the wake's repository now, by the rule hug msg send NAME uses, so a
// member restarted since the wake was set (hug team run gives a new session
// after every task) is found. None, or two: the party recorded at set time
// (a push to it fails, and the wake stays filed for the name's next turn).
func (e Env) wakeTarget(o Office, m Message) Party {
	// Looked at from where the sender stood, else the addressee, else the
	// repository's own folder (a member's worktree is gone after hug land).
	folders := []string{m.From.Folder, m.To.Folder}
	if filepath.Base(o.GitDir) == ".git" {
		folders = append(folders, filepath.Dir(o.GitDir))
	}
	for _, folder := range folders {
		if folder == "" {
			continue
		}
		p, err := locate(canonical(folder))
		if err != nil || p.GitDir != o.GitDir {
			continue
		}
		to, tp, err := e.resolve(me{Party: m.From, at: p}, m.To.Name)
		if err != nil || tp.GitDir != o.GitDir {
			return m.To
		}
		return to
	}
	return m.To
}

// WakesDue reports whether the pending file names a wake whose time has
// come: a stat and a small read, no git. The mcp's timer, the team run's
// step and every hug call ask this before anything else.
func WakesDue(file string, now time.Time) bool {
	b, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	var wf wakeFile
	if json.Unmarshal(b, &wf) != nil {
		return false
	}
	for _, w := range wf.Wakes {
		if t, err := time.Parse(time.RFC3339, w.Due); err == nil && !t.After(now) && w.Problem == "" {
			return true
		}
	}
	return false
}

// RunWakes is the timer of an mcp: on every tick it asks the pending file
// (light is an Env with only WakeFile and Now: cheap to build) and, only when
// something is due, builds the full Env and fires, for whichever repositories
// the file names, not this process's folder. It ends with ctx.
func RunWakes(ctx context.Context, tick <-chan time.Time, light Env, full func() Env) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick:
			if WakesDue(light.WakeFile, light.Now()) {
				full().FireDue()
			}
		}
	}
}

// WakeLoop is RunWakes for an Env that is already built.
func (e Env) WakeLoop(ctx context.Context, tick <-chan time.Time) {
	RunWakes(ctx, tick, e, func() Env { return e })
}

// cancelWake settles wake id as cancelled, unless it was fired first.
func (e Env) cancelWake(c me, id string) (Reply, error) {
	m, o, err := e.find(c, id)
	if err != nil {
		// A wake whose repository is gone cannot be cancelled on its branch:
		// it leaves the pending file, which is all that fires it.
		removed := false
		e.withWakeFile(func(wf *wakeFile) bool {
			out := wf.Wakes[:0]
			for _, w := range wf.Wakes {
				if w.ID == id && w.Problem != "" {
					removed = true
					continue
				}
				out = append(out, w)
			}
			wf.Wakes = out
			return removed
		})
		if removed {
			return Reply{"id": id, "message": "removed wake " + id + " from the pending file: its post office could not be read, so nothing was recorded there", "next": "hug msg wakes"}, nil
		}
		return nil, err
	}
	if m.Due == "" {
		return nil, refuse(id+" is not a wake: it has no due time", "hug msg wakes")
	}
	rb, _ := json.MarshalIndent(wakeReceipt{Kind: "cancelled", At: e.Now().UTC().Format(time.RFC3339), Due: m.Due}, "", "  ")
	if err := o.add("hug msg wake "+id+" cancelled", map[string][]byte{wakePath(id): append(rb, '\n')}); err != nil {
		b, _ := o.read(wakePath(id))
		var r wakeReceipt
		json.Unmarshal(b, &r)
		if r.Kind == "fired" {
			return nil, refuse("wake "+id+" already fired at "+r.At+": it cannot be cancelled", "hug msg read "+id)
		}
		if r.Kind == "cancelled" {
			return Reply{"id": id, "message": "wake " + id + " was cancelled already", "next": "hug msg wakes"}, nil
		}
		return nil, refuse("could not cancel the wake: "+err.Error(), "hug msg wakes --cancel "+id)
	}
	e.withWakeFile(func(wf *wakeFile) bool {
		out := wf.Wakes[:0]
		for _, w := range wf.Wakes {
			if w.ID != id {
				out = append(out, w)
			}
		}
		wf.Wakes = out
		return true
	})
	return Reply{"id": id, "message": "cancelled wake " + id, "next": "hug msg wakes"}, nil
}

// wakes lists c's wakes of this board that have not fired (all: the fired
// and cancelled too), and repairs the pending file from the branch.
func (e Env) wakes(c me, all bool) (Reply, error) {
	// The one place a wake that could not fire is tried again: the timers
	// leave it alone once it has a problem.
	e.withWakeFile(func(wf *wakeFile) bool {
		changed := false
		for i := range wf.Wakes {
			if wf.Wakes[i].Problem != "" {
				wf.Wakes[i].Problem, changed = "", true
			}
		}
		return changed
	})
	e.FireDue()
	out := []Reply{}
	type row struct {
		due string
		r   Reply
	}
	var rows []row
	var pending []wakeEntry
	for _, o := range e.offices(c.at) {
		if o.Level != Repo {
			continue
		}
		files := o.readAll("msg")
		for _, b := range files {
			var m Message
			if json.Unmarshal(b, &m) != nil || m.Due == "" || !(sentBy(c, m) || e.mine(c, m)) {
				continue
			}
			state := "pending"
			if rb, err := o.read(wakePath(m.ID)); err == nil {
				var r wakeReceipt
				json.Unmarshal(rb, &r)
				state = r.Kind + " " + r.At
			}
			if state == "pending" {
				pending = append(pending, wakeEntry{ID: m.ID, Repo: o.GitDir, Name: m.To.Name, Due: m.Due})
			} else if !all {
				continue
			}
			row := Reply{"id": m.ID, "to": m.To.Name, "from": m.From.Name, "due": m.Due, "state": state, "text": m.Text}
			rows = append(rows, struct {
				due string
				r   Reply
			}{m.Due, row})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].due < rows[j].due })
	for _, r := range rows {
		out = append(out, r.r)
	}
	var problems []string
	e.withWakeFile(func(wf *wakeFile) bool {
		changed := false
		have := map[string]*wakeEntry{}
		for i := range wf.Wakes {
			have[wf.Wakes[i].ID] = &wf.Wakes[i]
		}
		for _, p := range pending {
			if have[p.ID] == nil {
				wf.Wakes = append(wf.Wakes, p)
				changed = true
			}
		}
		for i := range wf.Wakes {
			if wf.Wakes[i].Problem != "" {
				problems = append(problems, wf.Wakes[i].ID+": "+wf.Wakes[i].Problem)
			}
			if wf.Wakes[i].LastErr != "" {
				problems = append(problems, wf.Wakes[i].ID+": last try failed, it is tried again at the next poll: "+wf.Wakes[i].LastErr)
			}
		}
		return changed
	})
	r := Reply{"wakes": out, "next": "hug msg send NAME --at TIME \"text\""}
	if len(problems) > 0 {
		r["problems"] = problems
	}
	return r, nil
}

// filedWake is the reply of a send --at: the message is filed and nothing
// is pushed; the pending file names it for whoever looks at the time.
func (e Env) filedWake(o *outgoing) Reply {
	m := o.m
	due, _ := time.Parse(time.RFC3339, m.Due)
	r := Reply{"id": m.ID, "office": string(o.office.Level), "post_office": o.office.GitDir, "from": o.c.Party, "to": o.to, "due": m.Due,
		"message": "wake " + m.ID + " set for " + o.to.Name + " at " + due.Local().Format("2006-01-02 15:04") + ": filed, and pushed to " + o.to.Name + " when it is due",
		"next":    "hug msg wakes"}
	if err := e.noteWake(o.office, m); err != nil {
		r["note"] = "the machine-local list of pending wakes could not be written (" + err.Error() + "): hug msg wakes repairs it"
	}
	return r
}
