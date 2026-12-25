//go:build unix

package ingest

import "syscall"

// syncFilesystem asks the system to write every file it holds in memory.
func syncFilesystem() { syscall.Sync() }
