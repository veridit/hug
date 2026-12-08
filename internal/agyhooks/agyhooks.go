// Package agyhooks is hug's entry in Antigravity's hooks.json (sqrsna):
// the named hook "hug", one handler `<hug> mem hook antigravity` on
// SessionStart, PreInvocation and Stop (flat lists) and PostToolUse
// (grouped, matcher run_command|call_mcp_tool). hug apps, hug setup, hug
// upgrade --machine and hug mem install antigravity all use it. Every other
// hook, and every other handler in "hug", stays.
package agyhooks

import "errors"

// Path is the global hooks.json for the agy CLI, the IDE and the app.
func Path(home string) string { return "" }

// Inspect says whether hooks.json at path runs bin's hook on every event
// hug needs: ok, missing (no hug handler, or no file in an existing
// ~/.gemini/config), stale (some events, or another hug), absent (no
// ~/.gemini/config: Antigravity is not set up), error (not valid JSON).
func Inspect(path, bin string) (status, detail string) { return "absent", "not built" }

// Edit installs (or, with install false, removes) hug's handlers in
// hooks.json at path, running command. It writes nothing when nothing
// changes; otherwise it keeps a backup of the file before (backup, "" for
// a new file). dry: say, do not write.
func Edit(path, command string, install, dry bool) (changed bool, backup string, err error) {
	return false, "", errors.New("not built")
}
