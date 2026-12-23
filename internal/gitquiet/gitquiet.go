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
	"os/exec"
	"testing"

	"github.com/veridit/hug/internal/gitbin"
)

// settings are the two entries, in the order they are numbered.
var settings = [][2]string{{"maintenance.auto", "false"}, {"gc.auto", "0"}}

// Setenv sets maintenance.auto=false and gc.auto=0 through GIT_CONFIG_COUNT
// for this process and every process it starts, after any GIT_CONFIG_COUNT
// entries already in the environment. Call it from TestMain before m.Run;
// internal/gitquiet's audit test fails for a test package that runs git
// without it. It does not reach a fixture remote: receive-pack reads only
// the remote's own config, so call Remote on each bare repository a test
// pushes to.
func Setenv() {
	n := 0
	if s, ok := os.LookupEnv("GIT_CONFIG_COUNT"); ok {
		fmt.Sscan(s, &n)
	}
	for _, kv := range settings {
		os.Setenv(fmt.Sprintf("GIT_CONFIG_KEY_%d", n), kv[0])
		os.Setenv(fmt.Sprintf("GIT_CONFIG_VALUE_%d", n), kv[1])
		n++
	}
	os.Setenv("GIT_CONFIG_COUNT", fmt.Sprint(n))
}

// Env is exactly the two settings, numbered from zero, as KEY=VALUE for a
// child started with an explicit Env: append gitquiet.Env()... to it. It
// never copies the caller's GIT_CONFIG_* entries (a value may be a
// credential), so it replaces any the child would have had.
func Env() []string {
	out := []string{fmt.Sprintf("GIT_CONFIG_COUNT=%d", len(settings))}
	for i, kv := range settings {
		out = append(out, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", i, kv[0]), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", i, kv[1]))
	}
	return out
}

// Remote sets the two settings in a fixture remote's own config (a bare
// repository a test pushes to): receive-pack starts `git maintenance run
// --auto` after a push and reads only that config, not the environment.
func Remote(t testing.TB, bare string) {
	t.Helper()
	for _, kv := range settings {
		if out, err := exec.Command(gitbin.Path(), "-C", bare, "config", kv[0], kv[1]).CombinedOutput(); err != nil {
			t.Fatalf("git config %s %s in %s: %v\n%s", kv[0], kv[1], bare, err, out)
		}
	}
}
