//go:build !windows

package main

import (
	"io"
	"sync/atomic"
	"testing"
	"time"
)

// a9tgz1: hug mcp watches the app that started it, unless it was started
// detached (its parent already pid 1); gone fires once, when the parent pid
// changes (the app ended, hug mcp reparented).
func TestWatchParentFiresOnceWhenReparented(t *testing.T) {
	realPPID, realTick := getppid, parentTick
	t.Cleanup(func() { getppid, parentTick = realPPID, realTick })
	parentTick = time.Millisecond
	getppid = func() int { return 1 }
	if watchParent(func() { t.Error("a detached hug mcp was ended") }) {
		t.Fatal("a hug mcp started detached (parent pid 1) watches its parent")
	}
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
	ppid.Store(1) // the app ended: reparented
	select {
	case <-fired:
	case <-time.After(10 * time.Second):
		t.Fatal("gone did not fire after the parent ended")
	}
	select {
	case <-fired:
		t.Fatal("gone fired twice")
	case <-time.After(50 * time.Millisecond):
	}
}

// parentGone lets the call in flight finish, then ends the server's input
// as the end of stdin does; nothing reaches the server after that.
func TestParentGoneEndsInputAfterTheCallInFlight(t *testing.T) {
	r := newReloader("", io.Discard, io.Discard)
	go io.Copy(io.Discard, r.pr) // the server reading its input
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
	delete(r.inflight, "1") // its answer went out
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
