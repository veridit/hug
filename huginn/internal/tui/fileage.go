package tui

import (
	"sync/atomic"

	"github.com/veridit/hug/huginn/internal/task"
)

// fileAge is when a task file was added to hug/tasks and when it last
// changed, as unix seconds (65kjn8).
type fileAge struct{ added, changed int64 }

// ageLog knows file ages, read from git off the UI thread (stub).
type ageLog struct {
	known atomic.Pointer[map[string]fileAge]
}

// latest is the ages as of the last read.
func (a *ageLog) latest() map[string]fileAge {
	if a == nil {
		return nil
	}
	if at := a.known.Load(); at != nil {
		return *at
	}
	return nil
}

// readFileAges reads the age of every task file under root from git (stub).
func readFileAges(root string) map[string]fileAge { return nil }

// fileAgeOf is the age of t's file name, when git has it.
func (m model) fileAgeOf(t task.Task, name string) (fileAge, bool) {
	return fileAge{}, false
}
