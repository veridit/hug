//go:build !windows

package main

import (
	"os"
	"strconv"
	"time"
)

// parentTick is how often hug mcp looks whether its app is still there.
var parentTick = 5 * time.Second

// starterEnv carries the starter's pid across a reload's exec.
const starterEnv = "HUG_MCP_STARTER"

// getppid is os.Getppid (tests replace it).
var getppid = os.Getppid

// watchParent calls gone once, when the process that started hug mcp has
// ended (a9tgz1): hug mcp is then reparented (to launchd, init or a
// subreaper), so its parent pid changes. A hug mcp whose parent is already
// pid 1 at start was started by pid 1 (a container) or its starter ended
// before it looked (0zey06): the two cannot be told by the pid, so gone
// fires once at the first tick and the client decides, by answering
// parentGone's ping or not. It reports whether it watches.
func watchParent(gone func()) bool {
	start := getppid()
	// A hug mcp that reloaded (an exec of the new hug, mbdfzs) is the same
	// process: it watches the starter its first image noted, even if that
	// starter ended before the reload (then its parent is 1 already).
	if c, err := strconv.Atoi(os.Getenv(starterEnv)); err == nil && c > 1 && (start == c || start == 1) {
		start = c
	}
	tick, ppid := parentTick, getppid // fixed for this watch (tests change them)
	if start <= 1 {
		go func() {
			time.Sleep(tick)
			gone()
		}()
		return true
	}
	os.Setenv(starterEnv, strconv.Itoa(start)) // carried across a reload's exec
	go func() {
		for {
			time.Sleep(tick)
			if ppid() != start {
				gone()
				return
			}
		}
	}()
	return true
}
