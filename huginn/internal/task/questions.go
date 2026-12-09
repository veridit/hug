package task

import (
	"regexp"
)

// The release notes hug writes on a ticket (g9dg32): "shipped in TAG
// (SHA)". The questions hug once raised from them in lint (at3qep:
// landed-unchecked, shipped-not-done, checks-all-hold, todo-has-commit,
// doing-idle) left lint with fxd9xd (Jørgen 2026-12-08 21:57Z): lint checks
// that task files are correct, and what those questions asked the owner is
// the step take and next --mine list for a stale task (stale.go).
var shippedLine = regexp.MustCompile(`(?m)^shipped in (\S+) \(([0-9a-f]{7,40})\)`)
