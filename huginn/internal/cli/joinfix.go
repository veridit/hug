package cli

import "github.com/veridit/hug/internal/shellquote"

// joinFix is the fix: line that runs each command only when the one before it
// succeeded, in the shell it is pasted into (ycsy7f): && in POSIX shells, an
// if on $? in PowerShell, whose 5.1 has no &&.
func joinFix(cmds ...string) string { return shellquote.Join(shellquote.Current(), cmds...) }
