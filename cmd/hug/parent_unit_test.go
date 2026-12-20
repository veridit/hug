//go:build !windows

package main

import (
	"bufio"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// a9tgz1: hug mcp watches the process that started it, unless it was started
// detached (its parent already pid 1); gone fires once, when the parent pid
// changes: to launchd or init, or to a subreaper (finch W1).
func TestWatchParentFiresOnceWhenReparented(t *testing.T) {
	realPPID, realTick := getppid, parentTick
	t.Cleanup(func() { getppid, parentTick = realPPID, realTick })
	t.Setenv(starterEnv, "")
	parentTick = time.Millisecond
	getppid = func() int { return 1 }
	// Parent pid 1 at start (0zey06): the starter may have ended already, so
	// gone fires once, at the first tick, and the client's ping decides.
	first := make(chan struct{}, 2)
	if !watchParent(func() { first <- struct{}{} }) {
		t.Fatal("a hug mcp whose parent is pid 1 does not check its client")
	}
	select {
	case <-first:
	case <-time.After(10 * time.Second):
		t.Fatal("gone did not fire for a hug mcp whose parent is pid 1")
	}
	select {
	case <-first:
		t.Fatal("gone fired twice for a parent of pid 1")
	case <-time.After(50 * time.Millisecond):
	}
	for _, to := range []int64{1, 777} { // launchd/init, or a subreaper
		t.Setenv(starterEnv, "")
		var ppid atomic.Int64
		ppid.Store(4242)
		getppid = func() int { return int(ppid.Load()) }
		fired := make(chan struct{}, 2)
		if !watchParent(func() { fired <- struct{}{} }) {
			t.Fatal("a hug mcp with a parent does not watch it")
		}
		select {
		case <-fired:
			t.Fatal("gone fired while the parent was there")
		case <-time.After(50 * time.Millisecond):
		}
		ppid.Store(to)
		select {
		case <-fired:
		case <-time.After(10 * time.Second):
			t.Fatalf("gone did not fire when the parent changed to %d", to)
		}
		select {
		case <-fired:
			t.Fatal("gone fired twice")
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// A reload (exec of the new hug) keeps the starter its first image noted:
// after the starter ended (parent 1 now) the new image still watches it and
// fires; a starter value that is not this process's (inherited from
// elsewhere) is ignored for the real parent.
func TestWatchParentCarriedAcrossReload(t *testing.T) {
	realPPID, realTick := getppid, parentTick
	t.Cleanup(func() { getppid, parentTick = realPPID, realTick })
	parentTick = time.Millisecond
	t.Setenv(starterEnv, "4242")
	getppid = func() int { return 1 } // the starter ended before the reload
	fired := make(chan struct{}, 1)
	if !watchParent(func() { fired <- struct{}{} }) {
		t.Fatal("a reloaded hug mcp whose starter ended does not watch it")
	}
	select {
	case <-fired:
	case <-time.After(10 * time.Second):
		t.Fatal("a reloaded hug mcp did not end for its gone starter")
	}
	t.Setenv(starterEnv, "4242")
	var ppid atomic.Int64
	ppid.Store(500) // a live parent that is not the carried one
	getppid = func() int { return int(ppid.Load()) }
	if !watchParent(func() {}) {
		t.Fatal("a hug mcp with a live parent does not watch it")
	}
	if got := strings.TrimSpace(getenvStarter()); got != "500" {
		t.Fatalf("watched starter %q, want this process's parent 500", got)
	}
}

func getenvStarter() string { return os.Getenv(starterEnv) }

// parentGone, the client silent: the call in flight finishes first, then
// the input ends as at the end of stdin, and nothing reaches the server.
func TestParentGoneEndsInputAfterTheCallInFlight(t *testing.T) {
	realPing := pingWait
	t.Cleanup(func() { pingWait = realPing })
	pingWait = 10 * time.Millisecond
	r := newReloader("", io.Discard, io.Discard)
	go io.Copy(io.Discard, r.pr)
	r.mu.Lock()
	r.inflight["1"] = true
	r.mu.Unlock()
	done := make(chan struct{})
	go func() { r.parentGone(); close(done) }()
	time.Sleep(200 * time.Millisecond)
	r.inMu.Lock()
	closed := r.inClosed
	r.inMu.Unlock()
	if closed {
		t.Fatal("the input ended while a call was in flight")
	}
	r.mu.Lock()
	delete(r.inflight, "1")
	r.mu.Unlock()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the input did not end after the call in flight answered")
	}
	if r.serve([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n"), nil) {
		t.Fatal("a line reached the server after its input ended")
	}
}

// A call that never answers does not keep hug mcp: after parentDrain the
// input ends anyway, and hug mcp ends through its close after closeBound
// (finch W2, e6).
func TestParentGoneEndsDespiteACallThatNeverAnswers(t *testing.T) {
	realPing, realDrain, realBound := pingWait, parentDrain, closeBound
	t.Cleanup(func() { pingWait, parentDrain, closeBound = realPing, realDrain, realBound })
	pingWait, parentDrain, closeBound = 10*time.Millisecond, 100*time.Millisecond, 100*time.Millisecond
	out := &closeRecorder{}
	r := newReloader("", out, io.Discard)
	go io.Copy(io.Discard, r.pr)
	ended := make(chan struct{})
	r.end = func() { close(ended) }
	r.mu.Lock()
	r.inflight["1"] = true // never answers
	r.mu.Unlock()
	go r.parentGone()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("hug mcp did not end: a call that never answers held it")
	}
	r.inMu.Lock()
	defer r.inMu.Unlock()
	if !r.inClosed {
		t.Fatal("hug mcp ended without ending its input first")
	}
	if !out.closed.Load() {
		t.Fatal("hug mcp ended without closing its output (answers blocked in it would never fail)")
	}
}

// closeRecorder is an output that records being closed.
type closeRecorder struct{ closed atomic.Bool }

func (c *closeRecorder) Write(p []byte) (int, error) { return len(p), nil }
func (c *closeRecorder) Close() error                { c.closed.Store(true); return nil }

// The client answers the ping: hug mcp serves on, its input open, and the
// answer does not reach the server.
func TestParentGoneServesOnWhenClientAnswers(t *testing.T) {
	outR, outW := io.Pipe()
	r := newReloader("", outW, io.Discard)
	toServer := make(chan string, 4)
	go func() {
		sc := bufio.NewScanner(r.pr)
		for sc.Scan() {
			toServer <- sc.Text()
		}
	}()
	go func() { // the client: answers the ping it reads
		sc := bufio.NewScanner(outR)
		for sc.Scan() {
			if strings.Contains(sc.Text(), `"method":"ping"`) {
				r.serve([]byte(`{"jsonrpc":"2.0","id":"hug-starter-gone","result":{}}`+"\n"), nil)
			}
		}
	}()
	if r.parentGone() {
		t.Fatal("hug mcp ended though its client answered the ping")
	}
	r.inMu.Lock()
	closed := r.inClosed
	r.inMu.Unlock()
	if closed {
		t.Fatal("the input ended though the client answered")
	}
	select {
	case l := <-toServer:
		t.Fatalf("the ping's answer reached the server: %s", l)
	case <-time.After(100 * time.Millisecond):
	}
}

// crab 11:54/12:12: the client gets a minute to answer the ping; only the
// end-to-end tests shorten it, through HUG_MCP_TEST_PING_WAIT.
func TestPingWaitIsAMinuteUnlessATestSetsIt(t *testing.T) {
	real := pingWait
	t.Cleanup(func() { pingWait = real })
	testPingWait(func(string) string { return "" })
	if pingWait != 60*time.Second {
		t.Fatalf("pingWait %v, want 60s", pingWait)
	}
	testPingWait(func(k string) string {
		if k == "HUG_MCP_TEST_PING_WAIT" {
			return "2s"
		}
		return ""
	})
	if pingWait != 2*time.Second {
		t.Fatalf("with HUG_MCP_TEST_PING_WAIT=2s pingWait is %v", pingWait)
	}
}
