package piginbox

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// A member that ends a turn with its task doing and active, and no wait,
// question or review, is waiting for nobody (h31csj: plover2 wrote a
// handover and stopped with CI running; its pig stayed alive, so the run's
// end message never fired). The extension sees every turn end, hug team run
// does not, so the extension leaves this marker and the run tells the
// coordinator once the marker has stood for IdleGrace.

// IdleEnv names the idle marker file. Only `hug team run` sets it.
const IdleEnv = "HUG_TEAM_IDLE"

// IdleGrace is how long the marker stands before hug team run tells the
// coordinator: a member woken by its own wait or an incoming message inside
// it starts a turn, which removes the marker, and nothing is said.
const IdleGrace = 5 * time.Minute

// Idle is what the extension leaves: who is idle, with which active task, since when.
type Idle struct {
	Member string    `json:"member"`
	Task   string    `json:"task"`
	At     time.Time `json:"at"`
}

// WriteIdle leaves the marker at path.
func WriteIdle(path string, i Idle) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(i)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ReadIdle reads the marker; ok is false for none, garbage, or one without a task.
func ReadIdle(path string) (Idle, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Idle{}, false
	}
	var i Idle
	if json.Unmarshal(b, &i) != nil || i.Task == "" {
		return Idle{}, false
	}
	return i, true
}

// ClearIdle removes the marker (a turn starts, or the task now waits). No path: nothing.
func ClearIdle(path string) {
	if path != "" {
		os.Remove(path)
	}
}

// ActiveTask is the first task in the output of `hug task ls --state doing
// --jsonl` whose stage is active: no wait, question or review holds it. "" when none.
func ActiveTask(out []byte) string {
	for _, line := range splitLines(out) {
		var row struct {
			ID    string `json:"id"`
			Stage string `json:"stage"`
		}
		if json.Unmarshal([]byte(line), &row) == nil && row.ID != "" && row.Stage == "active" {
			return row.ID
		}
	}
	return ""
}

func splitLines(b []byte) []string {
	var out []string
	start := 0
	for i, c := range b {
		if c == '\n' {
			out = append(out, string(b[start:i]))
			start = i + 1
		}
	}
	return append(out, string(b[start:]))
}

// MarkIdle decides at an agent_end: busy (work follows: a retry or a queued
// message) leaves the marker as it is, the next end decides; otherwise an
// active doing task in doing (hug task ls output) leaves the marker, and none
// removes one an earlier end left. It reports whether it left a marker.
func MarkIdle(path, member string, busy bool, doing []byte, now time.Time) bool {
	if path == "" || busy {
		return false
	}
	task := ActiveTask(doing)
	if task == "" {
		ClearIdle(path)
		return false
	}
	return WriteIdle(path, Idle{Member: member, Task: task, At: now.UTC()}) == nil
}
