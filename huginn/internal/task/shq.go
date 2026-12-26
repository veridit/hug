package task

import "github.com/veridit/hug/internal/shellquote"

// shq is text as one quoted word of a command a person pastes (hyexyj).
func shq(s string) string { return shellquote.Quote(shellquote.Current(), s) }

// shw is text as one word of a command a person pastes: bare when no shell
// reads anything in it, quoted when one does (d3kqnt).
func shw(s string) string { return shellquote.Word(shellquote.Current(), s) }
