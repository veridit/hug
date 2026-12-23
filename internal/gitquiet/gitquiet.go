// Package gitquiet turns off git's automatic maintenance for a test binary.
//
// After a commit, merge or fetch git starts `git maintenance run --auto
// --detach` (git 2.54): a process that outlives the command and can still
// write under .git (repack, pack-objects, multi-pack-index, worktree prune)
// when the test that made the repository ends. t.TempDir's cleanup then
// fails with "unlinkat .../.git: directory not empty" (hnax43), or the prune
// removes .git/worktrees/NAME while a `git worktree add` fills it (ybbfsa).
//
// Test fixtures only: hug never sets this for a user's repository.
package gitquiet

import (
	"fmt"
	"os"
)

// Setenv sets maintenance.auto=false and gc.auto=0 through GIT_CONFIG_COUNT
// for this process and every process it starts, after any GIT_CONFIG_COUNT
// entries already in the environment. Call it from TestMain before m.Run;
// internal/gitquiet's audit test fails for a test package that runs git
// without it. A fixture remote's receive-pack reads only the remote's own
// config: set maintenance.auto=false there with git config.
func Setenv() {
	n := 0
	if s, ok := os.LookupEnv("GIT_CONFIG_COUNT"); ok {
		fmt.Sscan(s, &n)
	}
	for _, kv := range [][2]string{{"maintenance.auto", "false"}, {"gc.auto", "0"}} {
		os.Setenv(fmt.Sprintf("GIT_CONFIG_KEY_%d", n), kv[0])
		os.Setenv(fmt.Sprintf("GIT_CONFIG_VALUE_%d", n), kv[1])
		n++
	}
	os.Setenv("GIT_CONFIG_COUNT", fmt.Sprint(n))
}
