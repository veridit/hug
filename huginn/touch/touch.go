// Package touch records each successful hug task command that changed a
// task: time, member, session, folder, board, task, command (g7db6z).
// hug states what happened; cost per task (piglog, fg2ngt) reads these
// facts and no longer guesses touches from a command's text.
//
// One file per month, <hug data dir>/touches/YYYY-MM.jsonl, one JSON line
// per touch, for every board on the machine (the board field tells them
// apart). Recording is one O_APPEND write of a line under 1 KB, so
// concurrent hug processes append whole lines without a lock, and no
// error is ever reported: a touch never fails or slows a command. The
// first touch of a new month's file removes month files older than 13
// months; a live file is never rewritten.
package touch

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Touch is one recorded command. A field hug does not know is empty, never guessed.
type Touch struct {
	At          time.Time `json:"at"`
	Member      string    `json:"member,omitempty"`       // HUG_USER / --as: empty outside a team
	Session     string    `json:"session,omitempty"`      // PI_SESSION_ID (pig exposes it to its bash children), else the harness's own
	SessionFile string    `json:"session_file,omitempty"` // PI_SESSION_FILE
	Folder      string    `json:"folder,omitempty"`
	Board       string    `json:"board,omitempty"`
	Task        string    `json:"task"`
	Cmd         string    `json:"cmd"`
}

// KeepMonths is how many months back a month file is kept.
const KeepMonths = 13

const monthLayout = "2006-01"

func dirOf(dataDir string) string { return filepath.Join(dataDir, "touches") }

// Record appends t to its month's file under dataDir. It returns nothing:
// every error is dropped, and an empty dataDir writes nothing.
func Record(dataDir string, t Touch) {
	if dataDir == "" || t.Task == "" {
		return
	}
	t.At = t.At.UTC()
	b, err := json.Marshal(t)
	if err != nil || len(b) > 4000 {
		return
	}
	d := dirOf(dataDir)
	path := filepath.Join(d, t.At.Format(monthLayout)+".jsonl")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		// The month's first touch (or no folder yet): create it, once, and trim.
		if os.MkdirAll(d, 0o755) != nil {
			return
		}
		f, err = os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return
		}
		trim(d, t.At)
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n')) // one write: a whole line
}

// trim removes month files older than KeepMonths before now.
func trim(d string, now time.Time) {
	cutoff := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -KeepMonths, 0).Format(monthLayout)
	ents, _ := os.ReadDir(d)
	for _, e := range ents {
		name, ok := strings.CutSuffix(e.Name(), ".jsonl")
		if !ok {
			continue
		}
		if _, err := time.Parse(monthLayout, name); err == nil && name < cutoff {
			_ = os.Remove(filepath.Join(d, e.Name()))
		}
	}
}

// Read returns the touches from <= At <= to under dataDir, in time order.
// A line that is not whole JSON (a killed writer) is skipped.
func Read(dataDir string, from, to time.Time) ([]Touch, error) {
	var out []Touch
	for m := time.Date(from.UTC().Year(), from.UTC().Month(), 1, 0, 0, 0, 0, time.UTC); !m.After(to); m = m.AddDate(0, 1, 0) {
		f, err := os.Open(filepath.Join(dirOf(dataDir), m.Format(monthLayout)+".jsonl"))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 1<<20)
		for sc.Scan() {
			var t Touch
			if json.Unmarshal(sc.Bytes(), &t) != nil || t.At.Before(from) || t.At.After(to) {
				continue
			}
			out = append(out, t)
		}
		f.Close()
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}
