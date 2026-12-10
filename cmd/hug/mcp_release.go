package main

import (
	"context"
	muninn "github.com/veridit/hug/muninn/run"
	"runtime/debug"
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
