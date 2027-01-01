package cli

import (
	"errors"
	"os/exec"
	"strconv"
	"strings"
)

// editorFailed is the error of an editor that did not end well (vj1wrm): the
// command, how it ended (its own message is on the terminal above: stderr is
// the caller's), what became of the task file, and a way on.
func (a *App) editorFailed(id string, words []string, changed bool, err error) error {
	cmd := strings.Join(words, " ")
	problem := cmd + " could not be run: " + err.Error()
	var x *exec.ExitError
	if errors.As(err, &x) {
		how := "exit " + strconv.Itoa(x.ExitCode())
		if x.ExitCode() < 0 {
			how = x.String() // "signal: killed": there is no exit code
		}
		problem = cmd + " failed (" + how + "); its own message is above"
	}
	state := "the task file was not changed"
	if changed {
		state = "the task file was changed and is kept (checked and committed)"
	}
	return usage(problem+"; "+state, "EDITOR=vi hug task edit "+id+"   (or run "+cmd+" in a terminal to see why it fails)")
}
