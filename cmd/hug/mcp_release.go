package main

import (
	"context"
	muninn "github.com/veridit/hug/muninn/run"
	"runtime/debug"
	"runtime/metrics"
	"sync"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// releaseIdle gives the memory a request freed back to the system once the
// server has had no request for wait (jpt1cq). Go returns freed heap to the
// system only slowly by itself: a hug mcp kept ~10 MB of freed heap a
// minute after one recall, and a hug mcp lives for a whole agent session,
// idle almost all of it. Each request restarts the wait.
func releaseIdle(wait time.Duration, release func()) sdk.Middleware {
	var mu sync.Mutex
	var timer *time.Timer
	inFlight := 0
	return func(next sdk.MethodHandler) sdk.MethodHandler {
		return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
			// A call that starts while the last one's garbage is still on
			// the heap (calls less than wait apart) gives it back first: a
			// child process the call starts (git, ps) would keep it in hug
			// mcp's footprint (jpt1cq, crab 09:20).
			if heapObjects() > releaseAbove {
				freeOSMemory()
			}
			mu.Lock()
			inFlight++
			if timer != nil {
				timer.Stop()
			}
			mu.Unlock()
			res, err := next(ctx, method, req)
			mu.Lock()
			inFlight--
			if inFlight == 0 {
				timer = time.AfterFunc(wait, release)
			}
			mu.Unlock()
			return res, err
		}
	}
}

// idleWait is how long hug mcp waits after its last request before it
// gives freed memory back.
const idleWait = 5 * time.Second

var freeOSMemory = debug.FreeOSMemory

// flushNudges starts the project syncs writes queued (muninn.FlushNudges).
var flushNudges = muninn.FlushNudges

// idleRelease is what hug mcp does once idle: give the memory back, then
// start the project syncs writes queued, so no child shares a large heap
// with hug mcp (jpt1cq).
func idleRelease() {
	freeOSMemory()
	flushNudges()
}

// releaseAbove is the Go heap (objects, live and not yet collected) above
// which a call starts by giving memory back. Measured (Go 1.26, Apple M,
// /tmp/hugmem/relcost): debug.FreeOSMemory takes 1.5 ms with ~20 MB of heap
// objects and 44 ms with ~390 MB, what a remember leaves on Jørgen's 2.4 GB
// store; an idle hug mcp holds 7-8 MB and one after a recall ~16 MB, so a
// recall's call is not slowed and a remember's garbage never outlives the
// next call's start.
const releaseAbove = 32 << 20

// heapObjects is the Go heap's objects, live and not yet collected
// (runtime/metrics, ~0.3 µs a read).
var heapObjects = func() uint64 {
	s := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	metrics.Read(s)
	if s[0].Value.Kind() != metrics.KindUint64 {
		return 0
	}
	return s[0].Value.Uint64()
}
