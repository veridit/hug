//go:build !windows

package tui

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// readableWithin says whether f has bytes to read within d.
func readableWithin(f *os.File, d time.Duration) bool {
	fd := int(f.Fd())
	deadline := time.Now().Add(d)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return false
		}
		var set unix.FdSet
		set.Set(fd)
		tv := unix.NsecToTimeval(int64(left))
		n, err := unix.Select(fd+1, &set, nil, nil, &tv)
		if err == unix.EINTR {
			continue
		}
		return err == nil && n > 0
	}
}
