package main

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// jpt1cq: hug mcp gives freed memory back once it has had no request for a
// while: never while a request runs (each request restarts the wait), and
// once after the last one. Measured on a clone of Jørgen's 2.4 GB store:
// one recall left 48 MB of footprint without it, 36-38 MB with it.
func TestReleaseIdleAfterLastRequestOnly(t *testing.T) {
	var released atomic.Int32
	const wait = 20 * time.Millisecond
	mw := releaseIdle(wait, func() { released.Add(1) })
	inside := make(chan struct{})
	finish := make(chan struct{})
	h := mw(func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
		inside <- struct{}{}
		<-finish
		return nil, nil
	})
	done := make(chan struct{})
	go func() { h(context.Background(), "tools/call", nil); close(done) }()
	<-inside
	// The request runs for many waits: nothing is released under it.
	time.Sleep(10 * wait)
	if n := released.Load(); n != 0 {
		t.Fatalf("released %d times while a request was running, want 0", n)
	}
	close(finish)
	<-done
	deadline := time.Now().Add(10 * time.Second)
	for released.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(wait)
	}
	if n := released.Load(); n != 1 {
		t.Fatalf("released %d times after the last request, want 1", n)
	}
	// No request since: no more releases.
	time.Sleep(10 * wait)
	if n := released.Load(); n != 1 {
		t.Fatalf("released %d times with no request since, want 1", n)
	}
}

// The idle release gives the memory back first and then starts the project
// syncs writes queued (jpt1cq, crab 08:43): a child started after the
// release shares no large heap with hug mcp.
func TestIdleReleaseFreesThenStartsQueuedSyncs(t *testing.T) {
	var order []string
	realFree, realFlush := freeOSMemory, flushNudges
	t.Cleanup(func() { freeOSMemory, flushNudges = realFree, realFlush })
	freeOSMemory = func() { order = append(order, "free") }
	flushNudges = func() { order = append(order, "flush") }
	idleRelease()
	if strings.Join(order, ",") != "free,flush" {
		t.Fatalf("idle release did %v, want free then flush", order)
	}
}
