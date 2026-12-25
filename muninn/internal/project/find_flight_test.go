package project

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

// bkeg94-search: the hook asks for one folder's project from two places at
// once (the binding, the nudge). Both missed the memo and both asked git.
// One lookup per folder at a time: the second waits and takes the answer.
func TestTwoFindsOfOneFolderAtOnceAskGitOnce(t *testing.T) {
	w0 := findWaits.Load()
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
	for findWaits.Load() == w0 && !done2.Load() {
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

// The whole hook with the overlap on: the binding's find and the nudge's
// questions start together and still start 4 git processes (5dvty2's count),
// not 6, however the two interleave.
func TestTheBindingAndTheNudgeAskingTogetherStartFourGit(t *testing.T) {
	w0 := findWaits.Load()
	dir := sharingCheckout(t)
	old := Spawn
	Spawn = []string{"hug-test-never-run"}
	t.Cleanup(func() { Spawn = old })
	sharing(t, localDefault)
	forgetFinds()
	entered, release := make(chan struct{}), make(chan struct{})
	var first sync.Once
	realHook := findHook
	t.Cleanup(func() { findHook = realHook })
	findHook = func() {
		held := false
		first.Do(func() { held = true })
		if held {
			close(entered)
			<-release
		}
	}
	var n *PreparedNudge
	calls := gitStarts(t, func() {
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); Find(dir, false) }()
		<-entered
		var done atomic.Bool
		go func() { defer wg.Done(); n = PrepareNudge(dir); done.Store(true) }()
		for findWaits.Load() == w0 && !done.Load() {
			runtime.Gosched()
		}
		close(release)
		wg.Wait()
	})
	if n == nil {
		t.Fatalf("setup: no pass wanted (git: %q)", calls)
	}
	if len(calls) != 4 {
		t.Errorf("the binding and the nudge asking together started %d git processes, want 4: %q", len(calls), calls)
	}
}

// A lookup begun under an older state of the checkout must not answer a
// caller that has seen a newer one (a commit or checkout just made): the memo
// would have refused it, so the flight does too.
func TestAFindDoesNotJoinALookupBegunUnderAnOlderCheckoutState(t *testing.T) {
	w0 := findWaits.Load()
	dir := t.TempDir()
	gitInit(t, dir)
	forgetFinds()
	old, err := Find(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	forgetFinds()
	entered, release := make(chan struct{}), make(chan struct{})
	var first sync.Once
	realHook := findHook
	t.Cleanup(func() { findHook = realHook })
	findHook = func() {
		held := false
		first.Do(func() { held = true })
		if held {
			close(entered)
			<-release
		}
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); Find(dir, false) }()
	<-entered
	// The repository is replaced by another history: another project.
	if err := os.RemoveAll(filepath.Join(dir, ".git")); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "-c", "user.email=t@example.invalid", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "another root")
	var got Project
	var done atomic.Bool
	wg.Add(1)
	go func() { defer wg.Done(); got, _ = Find(dir, false); done.Store(true) }()
	for findWaits.Load() == w0 && !done.Load() {
		runtime.Gosched()
	}
	waited := findWaits.Load() != w0
	close(release)
	wg.Wait()
	if waited {
		t.Errorf("a find under a newer checkout state waited for a lookup begun under the old one")
	}
	if got.ID == "" || got.ID == old.ID {
		t.Errorf("the second find answered %q, the old project is %q: want the new one", got.ID, old.ID)
	}
}

// A lookup that panics (an MCP handler recovers) must not hand its waiter an
// empty project and no error.
func TestAWaiterOfALookupThatPanickedGetsAnError(t *testing.T) {
	w0 := findWaits.Load()
	dir := t.TempDir()
	gitInit(t, dir)
	forgetFinds()
	entered, release := make(chan struct{}), make(chan struct{})
	var first sync.Once
	realHook := findHook
	t.Cleanup(func() { findHook = realHook })
	findHook = func() {
		held := false
		first.Do(func() { held = true })
		if held {
			close(entered)
			<-release
			panic("a lookup that fails")
		}
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() { recover() }()
		Find(dir, false)
	}()
	<-entered
	var err error
	var p Project
	var done atomic.Bool
	wg.Add(1)
	go func() { defer wg.Done(); p, err = Find(dir, false); done.Store(true) }()
	for findWaits.Load() == w0 && !done.Load() {
		runtime.Gosched()
	}
	close(release)
	wg.Wait()
	if findWaits.Load() == w0 {
		t.Fatal("the second find did not wait: the test checks nothing")
	}
	if err == nil {
		t.Errorf("the waiter of a lookup that panicked got project %+v and no error", p)
	}
}
