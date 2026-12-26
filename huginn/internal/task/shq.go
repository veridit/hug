package task

import "github.com/veridit/hug/internal/shellquote"

// shq is text as one quoted word of a command a person pastes (hyexyj).
func shq(s string) string { return shellquote.Quote(shellquote.Current(), s) }
