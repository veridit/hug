package run

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/veridit/hug/internal/core"
	"github.com/veridit/hug/muninn/internal/config"
)

// serveSocket listens for hug mcp clients' hello (y61j85) beside whatever else
// this serve does. A serve that cannot listen says so in the hook log and goes
// on: the socket is presence only, nothing depends on it.
func serveSocket(ctx context.Context, idleExit time.Duration) {
	err := core.Serve(ctx, core.ServeOptions{DataDir: config.DataDir(), Version: Version, IdleExit: idleExit,
		Log: func(f string, a ...any) { logHook("serve: "+f, a...) }})
	switch {
	case err == nil, errors.Is(err, core.ErrAlreadyRunning):
	default:
		logHook("serve: the hello socket is not listening: %v", err)
	}
}

// serveOnDemand is hug mem serve --on-demand (finch's step 1): the socket and
// nothing else: no port, no /api/embed (hooks use whatever answers it, and this
// serve would embed with the built-in model), memory not opened. The launcher
// (no --child) starts the real one detached and exits at once, so the serve's
// parent is 1 and none of the starting hug mcp's stdio is its own.
func serveOnDemand(ctx context.Context, child bool, idleExit time.Duration) error {
	if !child {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		return spawnDetached([]string{exe, "mem", "serve", "--on-demand", "--child", "--idle-exit", idleExit.String()})
	}
	serveSocket(ctx, idleExit)
	return nil
}
