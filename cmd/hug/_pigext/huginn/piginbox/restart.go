package piginbox

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A team member run by `hug team run` (snn616) starts a fresh fork of its
// role's base when a task ends. pig lets an extension shut its session down
// but not switch it (ctx.NewSession is command-only), so the extension writes
// this marker and shuts pig down, and the supervisor reads the marker and
// forks again. The handover is the task's notes in hug, never this session.

// RestartEnv names the marker file. Only `hug team run` sets it: a session
// without it is never shut down by hug.
const RestartEnv = "HUG_TEAM_RESTART"

// Restart is what the extension leaves for the supervisor.
type Restart struct {
	Member string    `json:"member"`
	Task   string    `json:"task"`
	At     time.Time `json:"at"`
}

// WriteRestart leaves the marker at path.
func WriteRestart(path string, r Restart) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(r)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// TakeRestart reads and removes the marker at path: ok is false when there is
// none (the member's pig ended without a finished task: the person quit).
func TakeRestart(path string) (Restart, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Restart{}, false
	}
	os.Remove(path)
	var r Restart
	if json.Unmarshal(b, &r) != nil {
		return Restart{}, false
	}
	return r, true
}

// LeaveRestart is what hug does when `hug task done ID` succeeded (the CLI
// and the task_done tool alike): under `hug team run` (HUG_TEAM_RESTART names
// the marker) and for a team member (HUG_USER), it leaves the marker at the
// end of that command. hug says the task is done, so nothing is inferred from
// a bash exit status or a command line. It reports whether it left one.
func LeaveRestart(getenv func(string) string, task string, now time.Time) (bool, error) {
	path := strings.TrimSpace(getenv(RestartEnv))
	member, ok := TeamMember(getenv)
	if path == "" || !ok || task == "" {
		return false, nil
	}
	return true, WriteRestart(path, Restart{Member: member, Task: task, At: now.UTC()})
}

// RestartPending reports whether hug left a marker at path: the extension
// ends pig at the end of the run that finds one. A marker that is not valid
// JSON is not one.
func RestartPending(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var r Restart
	return json.Unmarshal(b, &r) == nil && r.Task != ""
}
