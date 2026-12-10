//go:build !windows

package main

import (
	"os"
	"time"
)

// parentTick is how often hug mcp looks whether its app is still there.
var parentTick = 5 * time.Second

// getppid is os.Getppid (tests replace it).
var getppid = os.Getppid

// watchParent calls gone once, when the process that started hug mcp has
// ended (a9tgz1): hug mcp is then reparented (to launchd, init or a
// subreaper), so its parent pid changes. A hug mcp whose parent is already
// pid 1 at start was started detached on purpose and is not watched. It
// reports whether it watches.
func watchParent(gone func()) bool {
	start := getppid()
	if start <= 1 {
		return false
	}
	go func() {
		for {
			time.Sleep(parentTick)
			if getppid() != start {
				gone()
				return
			}
		}
	}()
	return true
}
