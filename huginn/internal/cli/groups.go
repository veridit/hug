package cli

import (
	"strings"
)

// Groups are tags now (0r39a5, Jørgen 2026-12-02 19:32Z): a task has one
// epic (structure) and any number of tags (area). The group flag on ls,
// next, search, board, new and set, and hug task mv (a task to a group),
// answer with the tag flag that does the job; mv is no command any more
// and says the same.

// groupProblem starts every refusal, so an agent sees why in one line.
const groupProblem = "groups are tags now: "

// groupRefused is the refusal for cmd with args, or nil when they name no
// group.
func groupRefused(cmd string, args []string) error {
	if cmd == "mv" {
		id, g := "ID", "NAME"
		if len(args) > 0 && !strings.HasPrefix(args[0], "--") {
			id = args[0]
		}
		if len(args) > 1 && !strings.HasPrefix(args[1], "--") {
			g = args[1]
		}
		return usage(groupProblem+"hug task mv is gone; tag the task instead", "hug task set "+id+" --tag "+g)
	}
	value, at, n, ok := groupFlag(args)
	if !ok {
		return nil
	}
	if value == "" {
		value = "NAME"
	}
	if cmd == "set" {
		id := "ID"
		if len(args) > 0 && !strings.HasPrefix(args[0], "--") {
			id = args[0]
		}
		return usage(groupProblem+"--group is gone; a task's area is a tag", "hug task set "+id+" --tag "+value)
	}
	// The same command with --label VALUE for --group VALUE.
	rest := append([]string{}, args[:at]...)
	rest = append(rest, "--label", value)
	rest = append(rest, args[at+n:]...)
	return usage(groupProblem+"--group is gone; filter or tag by --label", "hug task "+cmd+" "+shellArgs(rest))
}

// groupFlag finds --group VALUE or --group=VALUE in args: its value, its
// index and how many args it takes.
func groupFlag(args []string) (string, int, int, bool) {
	for i, a := range args {
		if a == "--" {
			return "", 0, 0, false
		}
		if v, ok := strings.CutPrefix(a, "--group="); ok {
			return v, i, 1, true
		}
		if a == "--group" {
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				return args[i+1], i, 2, true
			}
			return "", i, 1, true
		}
	}
	return "", 0, 0, false
}

// shellArgs joins args for a fix: line, quoting those the shell would
// split or read.
func shellArgs(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		if a == "" || strings.ContainsAny(a, " \t\"'$`\\!*?;&|<>()[]{}#~") {
			a = shellQuote(a)
		}
		out[i] = a
	}
	return strings.Join(out, " ")
}
