//go:build windows

package flock

import (
	"os"

	"golang.org/x/sys/windows"
)

func lock(f *os.File) error { _, err := take(f, false, true); return err }

func tryLock(f *os.File) (bool, error) { return take(f, false, false) }

// take locks f, shared or exclusive, waiting or not (see flock_unix.go).
func take(f *os.File, shared, wait bool) (bool, error) {
	var how uint32
	if !shared {
		how |= windows.LOCKFILE_EXCLUSIVE_LOCK
	}
	if !wait {
		how |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	ol := new(windows.Overlapped)
	err := windows.LockFileEx(windows.Handle(f.Fd()), how, 0, 1, 0, ol)
	if !wait && (err == windows.ERROR_LOCK_VIOLATION || err == windows.ERROR_IO_PENDING) {
		return false, nil
	}
	return err == nil, err
}

func unlock(f *os.File) error {
	ol := new(windows.Overlapped)
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, ol)
}
