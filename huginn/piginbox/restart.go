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

// BoardEnv names the board the run serves: the git common dir of the
// repository `hug team run` started in. A done on any other board (a test's
// store, a scratch repo) leaves no marker, though both variables reach it.
const BoardEnv = "HUG_TEAM_BOARD"

// SameBoard reports whether two board paths are the same folder.
func SameBoard(a, b string) bool {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	norm := func(p string) string {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			p = r
		}
		return filepath.Clean(p)
	}
	return norm(a) == norm(b)
}

// Restart is what the extension leaves for the supervisor.
type Restart struct {
	Member string    `json:"member"`
	Task   string    `json:"task"`
	At     time.Time `json:"at"`
	// Handover: the member wrote hug task note ID --handover and stopped with
	// the task still doing (tm86js): hug team run starts a fresh session on the
	// same task, not the next one.
	Handover bool `json:"handover,omitempty"`
	// Resume: hug team restart asked for this pig to end at the end of the turn
	// and start again on its own session log (ak2mas). It has no task.
	Resume bool `json:"resume,omitempty"`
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
	if json.Unmarshal(b, &r) != nil || (r.Task == "" && !r.Resume) {
		return Restart{}, false
	}
	return r, true
}

// LeaveRestart is what hug does when `hug task done ID` succeeded (the CLI
// and the task_done tool alike): under `hug team run` (HUG_TEAM_RESTART names
// the marker) and for a team member (HUG_USER), it leaves the marker at the
// end of that command. hug says the task is done, so nothing is inferred from
// a bash exit status or a command line. It reports whether it left one.
//
// board is the board this done wrote to; the marker is left only when it is
// the board the run serves (HUG_TEAM_BOARD).
func LeaveRestart(getenv func(string) string, board, task string, now time.Time) (bool, error) {
	return leave(getenv, board, task, now, false)
}

func leave(getenv func(string) string, board, task string, now time.Time, handover bool) (bool, error) {
	path := strings.TrimSpace(getenv(RestartEnv))
	member, ok := TeamMember(getenv)
	if path == "" || !ok || task == "" || !SameBoard(getenv(BoardEnv), board) {
		return false, nil
	}
	return true, WriteRestart(path, Restart{Member: member, Task: task, At: now.UTC(), Handover: handover})
}

// LeaveHandover is LeaveRestart for hug task note ID --handover (tm86js): the
// same marker with Handover set.
func LeaveHandover(getenv func(string) string, board, task string, now time.Time) (bool, error) {
	return leave(getenv, board, task, now, true)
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
	return json.Unmarshal(b, &r) == nil && (r.Task != "" || r.Resume)
}

// ResumeEnv names the resume marker file (ak2mas). hug team run tells every
// member's pig, the foreman's too: a foreman's done restarts nothing, so it is
// told no RestartEnv, but hug team restart must still end its pig.
const ResumeEnv = "HUG_TEAM_RESUME"

// LeaveResume is what hug team restart does: it leaves the resume marker at
// resume, unless one stands or a done's or handover's marker stands at
// restart, which wins (that start is already fresh). already says that
// nothing was written because one was on its way.
func LeaveResume(resume, restart, member string, now time.Time) (already bool, err error) {
	if RestartPending(resume) || RestartPending(restart) {
		return true, nil
	}
	return false, WriteRestart(resume, Restart{Member: member, At: now.UTC(), Resume: true})
}

// EndNow decides at an agent_end whether pig ends: hug left the marker and no
// work follows (busy: a retry, or a queued message such as one hug's inbox
// steered in). The marker stays in its file, so when busy the next end
// decides and waiting costs nothing.
func EndNow(path string, busy bool) bool {
	return !busy && path != "" && RestartPending(path)
}
