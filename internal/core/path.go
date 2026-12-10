// Package core is hug's presence service (y61j85, hcasbj step 1): a unix
// socket beside the store that `hug mem serve` listens on, where each hug mcp
// says hello and keeps its connection. A client alive is a connection open, so
// who is there, and when each one went away, needs no file that goes stale.
//
// It owns nothing and moves no call: every hug mcp works as before when no
// serve answers, and starts one (as a detached process) when it finds none.
package core

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// sunMax is the longest unix socket path that binds everywhere hug runs:
// macOS allows 104 bytes including the terminator, Linux 108.
const sunMax = 100

// SocketPath is where the serve in dataDir listens: serve.sock beside the
// store (mode 0600, in the data folder, 0700). A data folder whose path is too
// long for a socket (a deep HUG_HOME, a test's temp folder on macOS) gets a
// short path in /tmp instead, one per data folder and user, in a folder of the
// user's own. Empty on Windows: there the clients work direct.
func SocketPath(dataDir string) string {
	if runtime.GOOS == "windows" {
		return ""
	}
	p := filepath.Join(dataDir, "serve.sock")
	if len(p) <= sunMax {
		return p
	}
	return filepath.Join(shortDir(), fmt.Sprintf("%x", sha256.Sum256([]byte(dataDir)))[:16]+".sock")
}

// shortDir is /tmp/hug-UID, made 0700 for this user.
func shortDir() string {
	d := filepath.Join("/tmp", fmt.Sprintf("hug-%d", os.Getuid()))
	os.Mkdir(d, 0o700)
	return d
}

// LockPath is the lock a client takes to start a serve, beside the socket's
// data folder (its path need not be short).
func LockPath(dataDir string) string { return filepath.Join(dataDir, "serve.lock") }
