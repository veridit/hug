//go:build windows

package tui

import (
	"os"
	"time"
)

// Windows never asks (newAnswerReader), so nothing waits for more.
func readableWithin(*os.File, time.Duration) bool { return false }
