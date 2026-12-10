//go:build !darwin && !linux

package core

import "net"

// peerPID: no way to ask on this system; clients' own pids are shown unverified.
func peerPID(*net.UnixConn) int { return 0 }
