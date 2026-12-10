package core

import (
	"net"
	"syscall"
)

// peerPID is the pid of the process on the other end of c, 0 when unknown.
func peerPID(c *net.UnixConn) int {
	raw, err := c.SyscallConn()
	if err != nil {
		return 0
	}
	pid := 0
	raw.Control(func(fd uintptr) {
		// SOL_LOCAL = 0, LOCAL_PEERPID = 2
		if p, err := syscall.GetsockoptInt(int(fd), 0, 2); err == nil {
			pid = p
		}
	})
	return pid
}
