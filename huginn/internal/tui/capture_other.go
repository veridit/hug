//go:build !linux && !darwin

package tui

import (
	"io"
	"os/exec"
)

// runCapturingStderr: where there is no pty (Windows) the editor keeps the
// real stderr and hug captures nothing.
func runCapturingStderr(cmd *exec.Cmd, errOut io.Writer) (string, error) {
	cmd.Stderr = errOut
	return "", cmd.Run()
}
