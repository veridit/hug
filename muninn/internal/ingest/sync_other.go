//go:build !unix

package ingest

// syncFilesystem: no whole-filesystem sync here; the files were written by
// rename and are flushed by the system.
func syncFilesystem() {}
