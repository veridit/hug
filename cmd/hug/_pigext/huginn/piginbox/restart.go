package piginbox

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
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

// doneCommand finds `hug task done ID` where a shell would run it: at the
// start of the command or after ; & | ( , optionally behind NAME=value words.
// A grep or echo that only names the command does not match.
var doneCommand = regexp.MustCompile(`(?:^|[;&|(\n])\s*(?:[A-Za-z_][A-Za-z0-9_]*=\S*\s+)*hug\s+task\s+done\s+([a-z0-9]{6})\b`)

// TaskDone reports the task a finished tool call marked done: bash running
// `hug task done ID`, or the task_done MCP tool. The caller checks that the
// call succeeded.
func TaskDone(toolName string, input map[string]any) (id string, ok bool) {
	switch {
	case toolName == "bash":
		cmd, _ := input["command"].(string)
		if m := doneCommand.FindStringSubmatch(cmd); m != nil {
			return m[1], true
		}
	case strings.HasSuffix(toolName, "task_done"):
		id, _ := input["id"].(string)
		return id, id != ""
	}
	return "", false
}
