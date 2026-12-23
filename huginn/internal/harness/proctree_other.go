//go:build !darwin && !linux

package harness

// Elsewhere (Windows) hug cannot read a process's CPU time: no reading.
func osProcTree(int) ([]TreeProc, bool) { return nil, false }
