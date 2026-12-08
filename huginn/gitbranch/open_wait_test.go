package gitbranch

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/internal/flock"
)

// 8d9nne, the other side of TestOpenWhileARebaseEnds: git's apply backend
// detaches HEAD before it writes rebase-apply, so a board can be detached
// with no rebase state while hug's rebase lock is held. Open must wait for
// hug's rebase to end, not call the board stale. It returns only after the
// lock is let go: a slow machine makes it later, never earlier.
func TestOpenWaitsForHugRebaseLock(t *testing.T) {
	root, _ := fixture(t, false)
	r := openRepo(t, root, "hug/tasks", ".hug/tasks")
	writeFile(t, r, "f.md", "base\n")
	must(t, r.Commit(nil, "base"))
	dir, _, e := gitDir(r.Dir)
	must(t, e)
	release, e := flock.Acquire(filepath.Join(dir, rebaseMarker+".lock"))
	must(t, e)
	command(t, r.Dir, "checkout", "-q", "--detach")

	type result struct {
		r *Repository
		e error
	}
	done := make(chan result, 1)
	go func() {
		got, e := Open(root, "hug/tasks", ".hug/tasks", WithIdentity("Test", "test@example.invalid"))
		done <- result{got, e}
	}()
	select {
	case got := <-done:
		release()
		t.Fatalf("Open returned while hug's rebase lock was held: %v", got.e)
	case <-time.After(300 * time.Millisecond):
	}
	command(t, r.Dir, "checkout", "-q", "hug/tasks")
	release()
	got := <-done
	if got.e != nil {
		t.Fatalf("Open after hug's rebase ended: %v", got.e)
	}
	if !within(got.r.Dir, r.Dir) || !within(r.Dir, got.r.Dir) {
		t.Fatalf("Open after hug's rebase ended: board at %s, want %s", got.r.Dir, r.Dir)
	}
}
