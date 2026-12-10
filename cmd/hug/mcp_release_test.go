package main

import (
	"context"
	"runtime"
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

// crab 09:20: a call that starts while the Go heap is above releaseAbove
// (the last call's garbage, calls less than idleWait apart) gives memory
// back before its handler runs, so no child it starts shares that heap; a
// call on a small heap does not pay for it.
func TestCallStartsWithReleaseWhenHeapLarge(t *testing.T) {
	realFree, realHeap := freeOSMemory, heapObjects
	t.Cleanup(func() { freeOSMemory, heapObjects = realFree, realHeap })
	var events []string
	freeOSMemory = func() { events = append(events, "release") }
	mw := releaseIdle(time.Hour, func() {})
	h := mw(func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
		events = append(events, "handler")
		return nil, nil
	})
	for _, c := range []struct {
		heap uint64
		want string
	}{{releaseAbove + 1, "release,handler"}, {releaseAbove, "handler"}, {8 << 20, "handler"}} {
		events = nil
		heapObjects = func() uint64 { return c.heap }
		h(context.Background(), "tools/call", nil)
		if got := strings.Join(events, ","); got != c.want {
			t.Errorf("heap %d bytes: %s, want %s", c.heap, got, c.want)
		}
	}
}

// finch's review of efe7149b (R2): the real heapObjects reads the heap (a
// misspelt metric name reads nothing): it rises by about what is allocated
// and kept. It counts garbage not yet collected too, so the test collects
// first (garbage an earlier test left would otherwise be collected between
// the readings, finch's review of 02e443b1) and keeps the 64 MiB alive
// until the second reading.
func TestHeapObjectsReadsTheHeap(t *testing.T) {
	runtime.GC()
	before := heapObjects()
	kept := make([][]byte, 0, 64)
	for i := 0; i < 64; i++ {
		kept = append(kept, make([]byte, 1<<20))
	}
	after := heapObjects()
	runtime.KeepAlive(kept)
	if rise := int64(after) - int64(before); rise < 48<<20 || rise > 128<<20 {
		t.Fatalf("heap objects rose by %d bytes after 64 MiB was allocated and kept, want about 64 MiB (%d -> %d)", rise, before, after)
	}
}
