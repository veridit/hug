package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/huginn/touch"
	"github.com/veridit/hug/internal/datadir"
	"github.com/veridit/hug/internal/env"
)

// recordTouch writes one touch (g7db6z) when a command succeeded and changed
// a task: hug's own say, the reply's task and its changed flag, never the
// command's text or exit status. A refused command never gets here, a read
// and a command that changed nothing have no changed flag set. It never
// fails or slows a command: one append, errors dropped (huginn/touch).
func (a *App) recordTouch(args []string, reply Reply) {
	if len(args) == 0 {
		return
	}
	if changed, _ := reply["changed"].(bool); !changed {
		return
	}
	tj, _ := reply["task"].(Reply)
	id, _ := tj["id"].(string)
	if id == "" {
		return
	}
	dir := a.touchDir()
	if dir == "" {
		return
	}
	var f flags
	if len(args) > 1 {
		f, _ = parse(args[1:], allowedFlags[args[0]], "code")
	}
	cmd := args[0]
	switch {
	case cmd == "set" && f.get("state") == "todo":
		cmd = "giveback" // piglog ends a session's count here (29zwey)
	case cmd == "answer" && tj["stage"] == "landing":
		cmd = "approve" // and for the sessions that hold the task (29zwey)
	}
	t := touch.Touch{At: time.Now(), Member: a.actor(f), Task: id, Cmd: cmd, Folder: a.Cwd}
	if t.Session = strings.TrimSpace(a.getenv("PI_SESSION_ID")); t.Session != "" {
		t.SessionFile = strings.TrimSpace(a.getenv("PI_SESSION_FILE"))
	} else {
		t.Session = strings.TrimSpace(a.getenv("JCODE_SESSION_ID"))
	}
	t.Board = a.getenv(piginbox.BoardEnv)
	touch.Record(dir, t)
}

// touchDir is the hug data folder, "" in a test binary unless the test set
// HUG_HOME: a test never writes to the machine's own.
func (a *App) touchDir() string {
	if testing.Testing() && a.getenv(env.Home) == "" {
		return ""
	}
	return datadir.Dir(a.getenv)
}
