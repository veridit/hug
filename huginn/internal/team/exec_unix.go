//go:build !windows

package team

import (
	"os"
	"syscall"
)

// execPig replaces this process with pig, in dir: the member's session is
// interactive and nothing of hug stays above it.
func execPig(pig string, args []string, dir string, env []string) error {
	if err := os.Chdir(dir); err != nil {
		return refuse("cannot enter "+dir+": "+err.Error(), "hug team fork ROLE --cwd an-existing-worktree")
	}
	return syscall.Exec(pig, append([]string{pig}, args...), env)
}

// pidAlive: a process with this pid exists (a process of another user too).
func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

// execSelf replaces this process with the installed hug (b5xz4c); the pid stays,
// so the live file of the run stays true.
func execSelf(path string, args, env []string) error {
	return syscall.Exec(path, append([]string{"hug"}, args...), env)
}
