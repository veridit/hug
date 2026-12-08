//go:build !unix

package piginbox

// pidRunning is unknown here: true. PiG runs on macOS and Linux.
func pidRunning(int) bool { return true }
