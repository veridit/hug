//go:build unix

package piginbox

import (
	"errors"
	"syscall"
)

func pidRunning(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
