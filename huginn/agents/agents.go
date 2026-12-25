// Package agents keeps the names Antigravity conversations and PiG
// sessions chose for themselves with hug msg name (grw097), machine-wide:
// <hug data dir>/agents/NAME.json, one file per name, written under a
// lock (agents/.lock). jcode names its own sessions; they are not here.
package agents

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/veridit/hug/internal/flock"
)

// Harnesses that keep a name here.
const (
	Antigravity = "antigravity"
	Pig         = "pig"
	// Claude Code and Codex sessions (ykxvxk): named by their hook, found by
	// the process hug recorded above hug msg.
	Claude = "claude"
	Codex  = "codex"
)

// Agent is one name and who holds it.
type Agent struct {
	Name    string `json:"name"`
	Harness string `json:"harness"` // antigravity or pig
	// ID is the conversation (antigravity) or PiG session id.
	ID     string `json:"id"`
	Folder string `json:"folder,omitempty"`
	// PID is the process that runs it: agy (antigravity), hug's PiG
	// extension (pig, its inbox is keyed by it).
	PID int `json:"pid,omitempty"`
	// Transcript is agy's transcript_full.jsonl or pig's session JSONL:
	// where its open tool calls are.
	Transcript string    `json:"transcript,omitempty"`
	At         time.Time `json:"at"`
	// Given is true when hug picked the name (je6dqa): a rename clears it.
	Given bool `json:"given,omitempty"`
}

// ValidName reports whether n can be a name: 2 to 24 of a-z and 0-9, as
// jcode names its sessions.
func ValidName(n string) bool {
	if len(n) < 2 || len(n) > 24 {
		return false
	}
	for _, r := range n {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func file(dir, name string) string { return filepath.Join(dir, name+".json") }

// Lock holds the registry's lock until release.
func Lock(dir string) (release func(), err error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return flock.Acquire(filepath.Join(dir, ".lock"))
}

// Load is the holder of name.
func Load(dir, name string) (Agent, bool) {
	if !ValidName(name) {
		return Agent{}, false
	}
	b, err := os.ReadFile(file(dir, name))
	if err != nil {
		return Agent{}, false
	}
	var a Agent
	if json.Unmarshal(b, &a) != nil || a.Name != name {
		return Agent{}, false
	}
	return a, true
}

// All are every name, sorted.
func All(dir string) []Agent {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Agent
	for _, e := range ents {
		n, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		if a, ok := Load(dir, n); ok {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Of is the name conversation or session id of harness holds.
func Of(dir, harness, id string) (Agent, bool) {
	if id == "" {
		return Agent{}, false
	}
	for _, a := range All(dir) {
		if a.Harness == harness && a.ID == id {
			return a, true
		}
	}
	return Agent{}, false
}

// Save writes a as the holder of a.Name (under Lock).
func Save(dir string, a Agent) error {
	if !ValidName(a.Name) {
		return errors.New("not a name: " + a.Name)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(a, "", "  ")
	tmp, err := os.CreateTemp(dir, ".tmp-")
	if err != nil {
		return err
	}
	tmp.Chmod(0o600)
	_, err = tmp.Write(append(b, '\n'))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), file(dir, a.Name))
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// Remove takes name away (under Lock).
func Remove(dir, name string) {
	if ValidName(name) {
		os.Remove(file(dir, name))
	}
}

// Told marks that harness's id was told it has no name; false when it
// was told before. Markers older than a week go.
func Told(dir, harness, id string) bool {
	d := filepath.Join(dir, "told")
	if err := os.MkdirAll(d, 0o700); err != nil {
		return false
	}
	name := harness + "-" + strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == '.' || r < 32 {
			return '_'
		}
		return r
	}, id)
	f, err := os.OpenFile(filepath.Join(d, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	f.Close()
	if ents, err := os.ReadDir(d); err == nil {
		for _, e := range ents {
			if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 7*24*time.Hour {
				os.Remove(filepath.Join(d, e.Name()))
			}
		}
	}
	return true
}
