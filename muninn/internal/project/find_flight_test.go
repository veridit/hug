package project

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

// bkeg94-search: the hook asks for one folder's project from two places at
// once (the binding, the nudge). Both missed the memo and both asked git.
// One lookup per folder at a time: the second waits and takes the answer.
func TestTwoFindsOfOneFolderAtOnceAskGitOnce(t *testing.T) {
	dir := t.TempDir()
	gitInit(t, dir)
	forgetFinds()
	before := GitRuns.Load()
	want, err := Find(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	one := GitRuns.Load() - before
	if one == 0 {
		t.Fatal("a find asked git nothing: the test counts nothing")
	}
	forgetFinds()
	before = GitRuns.Load()

	entered, release := make(chan struct{}), make(chan struct{})
	var first sync.Once
	realHook := findHook
	t.Cleanup(func() { findHook = realHook })
	findHook = func() {
		held := false
		first.Do(func() { held = true })
		if held { // the first lookup stops here, the second runs into it
			close(entered)
			<-release
		}
	}
	var wg sync.WaitGroup
	got := make([]Project, 2)
	var done2 atomic.Bool
	wg.Add(1)
	go func() { defer wg.Done(); got[0], _ = Find(dir, false) }()
	<-entered
	wg.Add(1)
	go func() { defer wg.Done(); got[1], _ = Find(dir, false); done2.Store(true) }()
	// The second is either waiting for the first (counted) or, without the
	// single flight, already through and finished.
	for findWaits.Load() == 0 && !done2.Load() {
		runtime.Gosched()
	}
	close(release)
	wg.Wait()
	if n := GitRuns.Load() - before; n != one {
		t.Errorf("two finds at once started %d git processes, one find starts %d", n, one)
	}
	if got[0].ID != want.ID || got[1].ID != want.ID {
		t.Errorf("the finds answered %q and %q, want %q", got[0].ID, got[1].ID, want.ID)
	}
}
