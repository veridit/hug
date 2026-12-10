package main

import (
	"context"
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

// mcpMemoryLimit is hug mcp's soft memory limit (jpt1cq).
const mcpMemoryLimit = 64 << 20

// limitMemory gives hug mcp a soft memory limit, unless GOMEMLIMIT is set:
// the runtime applied that one at start, and it wins. Under the limit Go
// collects before the heap doubles and hands back what it freed, so what a
// call grew does not stay for the rest of the session (on a clone of a
// 2.4 GB store, 30 s after one memory_remember: 186-221 MB without it,
// 53-72 MB with it, recall latency unchanged). It is soft: a call that
// needs more gets it; 16 MiB made recall 57% slower, 64 MiB did not.
func limitMemory(getenv func(string) string) {
	if getenv("GOMEMLIMIT") != "" {
		return
	}
	debug.SetMemoryLimit(mcpMemoryLimit)
}
