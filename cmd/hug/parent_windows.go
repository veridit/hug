//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// watchParent calls gone once, when the process that started hug mcp has
// ended (a9tgz1). It holds a handle to that process from the start, so a
// new process that reuses its pid cannot pass for it. It reports whether it
// watches (no handle: the parent is gone already, or not ours to open).
func watchParent(gone func()) bool {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(os.Getppid()))
	if err != nil {
		return false
	}
	go func() {
		windows.WaitForSingleObject(h, windows.INFINITE)
		windows.CloseHandle(h)
		gone()
	}()
	return true
}
