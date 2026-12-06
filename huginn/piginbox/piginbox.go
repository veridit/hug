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
	Dir     string    `json:"-"` // the PiG agent folder it is in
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
	for _, d := range dirs {
		live := pigLiveDir(d, name)
		ents, err := os.ReadDir(live)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			b, err := os.ReadFile(filepath.Join(live, e.Name()))
			var p Presence
			if err != nil || json.Unmarshal(b, &p) != nil || p.PID <= 0 {
				continue
			}
			if !pidRunning(p.PID) {
				os.Remove(filepath.Join(live, e.Name()))
				continue
			}
			p.Dir = d
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Started.After(out[j].Started) })
	return out
}

// Deliver hands message (with item, for the record) to the newest live
// pig run called name in dirs, as file file.json, and waits up to wait
// for its extension to say it sent it. found is false when no pig run is
// called name (nothing to say then); otherwise it returns the PiG session
// that took it and how (via), or why not.
func Deliver(dirs []string, name, file, message string, item any, wait time.Duration) (found bool, session, via, reason string) {
	ps := Named(dirs, name)
	if len(ps) == 0 {
		return false, "", "", ""
	}
	p := ps[0]
	who := name + "'s PiG session " + p.Session + " (hug's PiG extension, pid " + strconv.Itoa(p.PID) + ")"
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
