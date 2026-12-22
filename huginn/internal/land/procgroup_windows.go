//go:build windows

package land

import "os/exec"

// ownGroup: the local macOS run is for a Mac; elsewhere there is nothing to
// do, cancelling kills the process.
func ownGroup(cmd *exec.Cmd) {}
