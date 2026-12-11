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
