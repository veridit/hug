package cli

import (
	"slices"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piginbox"
)

// handoverPrefix starts a note written with --handover, so the next session
// finds the last one by that word (tm86js).
const handoverPrefix = "handover: "

// handoverReply is what hug task note says about a session's end (tm86js).
// Under hug team run, a note written with --handover on the member's own
// doing task, stage active, leaves the restart marker with the handover flag,
// by the same code as a done; the extension then ends pig at the end of that
// turn and hug team run starts a fresh session on the same task. On a task in
// review, asked or waiting there is nothing for a fresh session to do: no
// marker, the note is kept, one line says why the session stays. A plain note
// that says "handover" gets the one line that names the flag. Outside hug team
// run every note is plain and nothing is said.
func (a *App) handoverReply(board string, t task.Task, text string, handover bool) (string, error) {
	member, ok := piginbox.TeamMember(a.getenv)
	if !ok || strings.TrimSpace(a.getenv(piginbox.RestartEnv)) == "" || !piginbox.SameBoard(a.getenv(piginbox.BoardEnv), board) {
		return "", nil
	}
	if !handover {
		if strings.Contains(strings.ToLower(text), "handover") {
			return "next: hug task note " + t.ID + ` --handover "..." ends this session and starts a fresh one`, nil
		}
		return "", nil
	}
	switch {
	case !slices.Contains(t.Assignee, member):
		return "note kept; this session stays: " + t.ID + " is not yours (" + strings.Join(t.Assignee, ", ") + "), a fresh session would have nothing to do", nil
	case t.State != "doing" || (t.Stage != "active" && t.Stage != ""):
		on := t.State
		if t.Stage != "" {
			on += "/" + t.Stage
		}
		return "note kept; this session stays: " + t.ID + " is " + on + ", not doing/active, so a fresh session would have nothing to do", nil
	}
	if _, err := piginbox.LeaveHandover(a.getenv, board, t.ID, time.Now()); err != nil {
		return "", err
	}
	return "handover noted: this session ends after this turn and hug team run starts a fresh one on " + t.ID, nil
}
