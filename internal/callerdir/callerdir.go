// Package callerdir is the folder an MCP caller works in (5kn3n7).
//
// One hug mcp serves the sessions of one jcode server, and those sessions
// work in many folders: the server's own working directory is wherever its
// first session opened, so it says nothing about the caller. A tool that
// acts on "this project" takes the caller's directory with each call
// (task_take's cwd, x1t1t1; the memory tools; task_new next, dtrad8) and
// checks it here. Only a per-session hook may trust its own directory.
package callerdir

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Error is a refused directory: what is wrong, and the call that fixes it.
type Error struct{ Problem, Fix string }

func (e *Error) Error() string { return e.Problem + "\nfix: " + e.Fix }

// Missing is the refusal for a call without a directory. why says what the
// directory is for; example is the tool call with cwd set, as the agent
// would write it (e.g. `memory_remember with cwd set to ...`).
func Missing(why, example string) *Error {
	return &Error{
		Problem: "no cwd given: say which folder you work in, " + why + " (one hug mcp serves sessions from many folders, so its own folder says nothing about yours)",
		Fix:     example,
	}
}

// Check returns dir cleaned, once it is an absolute path to an existing
// folder. tool names the call in the fix ("memory_remember"). An empty dir
// is not checked here: each tool says what it does without one (Missing).
func Check(dir, tool string) (string, error) {
	dir = strings.TrimSpace(dir)
	fix := tool + " with cwd set to the absolute path of your working directory (pwd)"
	if !filepath.IsAbs(dir) {
		return "", &Error{Problem: "cwd must be an absolute path, got " + strconv.Quote(dir), Fix: fix}
	}
	dir = filepath.Clean(dir)
	st, err := os.Stat(dir)
	if err != nil {
		return "", &Error{Problem: "cwd " + strconv.Quote(dir) + " cannot be read: " + err.Error(), Fix: fix}
	}
	if !st.IsDir() {
		return "", &Error{Problem: "cwd " + strconv.Quote(dir) + " is a file, not a folder", Fix: fix}
	}
	return dir, nil
}
