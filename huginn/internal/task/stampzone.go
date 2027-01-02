package task

import (
	"time"

	bstamp "github.com/veridit/hug/internal/stamp"
)

// ss51aj: the board's time lives in internal/stamp, shared with muninn; these
// are its names inside task.

// StampLayout is the form hug writes a stamp in.
const StampLayout = bstamp.Layout

// Zone is the time zone of the machine now (bstamp.Zone).
func Zone() *time.Location { return bstamp.Zone() }

// ParseStamp is the one reader of a stamp (bstamp.Parse).
func ParseStamp(s string) (time.Time, bool) { return bstamp.Parse(s) }

// StampText is the stamp a moment is written as.
func StampText(at time.Time) string { return bstamp.Text(at) }

// NormStamp is a stamp in the written form (bstamp.Norm).
func NormStamp(s string) string { return bstamp.Norm(s) }

// StampLocal is a stamp shown in Zone() (bstamp.Local).
func StampLocal(s string) string { return bstamp.Local(s) }

// StampCmp compares two stamps by moment (bstamp.Cmp).
func StampCmp(a, b string) int { return bstamp.Cmp(a, b) }

// StampBefore says whether stamp a is an earlier moment than b.
func StampBefore(a, b string) bool { return bstamp.Before(a, b) }
