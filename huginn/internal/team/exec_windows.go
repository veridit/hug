//go:build windows

package team

import (
	"errors"
	"os"
	"os/exec"
)

// execPig runs pig with this terminal and waits: Windows cannot replace a process.
func execPig(pig string, args []string, dir string, env []string) error {
	cmd := exec.Command(pig, args...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// pidAlive: Windows' FindProcess fails when no such process exists.
func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	p.Release()
	return true
}

// execSelf: Windows cannot replace a process, so the run stays on its hug and
// says so (b5xz4c).
func execSelf(path string, args, env []string) error {
	return errors.New("Windows cannot replace a running hug")
}
