//go:build !windows

package flock

import (
	"os"

	"golang.org/x/sys/unix"
)

func lock(f *os.File) error { _, err := take(f, false, true); return err }

func tryLock(f *os.File) (bool, error) { return take(f, false, false) }

// take locks f, shared or exclusive, waiting or not. held is false, with
// no error, when it does not wait and another open file holds a lock that
// conflicts.
func take(f *os.File, shared, wait bool) (held bool, err error) {
	how := unix.LOCK_EX
	if shared {
		how = unix.LOCK_SH
	}
	if !wait {
		how |= unix.LOCK_NB
	}
	for {
		err := unix.Flock(int(f.Fd()), how)
		switch err {
		case nil:
			return true, nil
		case unix.EWOULDBLOCK:
			if !wait {
				return false, nil
			}
		case unix.EINTR:
			continue
		}
		return false, err
	}
}

func unlock(f *os.File) error {
	for {
		err := unix.Flock(int(f.Fd()), unix.LOCK_UN)
		if err != unix.EINTR {
			return err
		}
	}
}
