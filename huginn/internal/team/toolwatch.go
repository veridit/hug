package team

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/harness"
)

// workShare is how much of the time between two looks the processes of a tool
// call must have used, in CPU, to be working: 1%, above the noise of a poll
// loop's shell and sleep.
const workShare = 100

// cmdCut is how many characters of a command hug says.
const cmdCut = 100

// toolWatch is what the last look saw of the open tool call's processes.
type toolWatch struct {
	call   string
	logAt  time.Time
	lookAt time.Time
	seen   bool          // a look has set cpu
	cpu    time.Duration // the tree's CPU time at that look
	quiet  time.Duration
}

// tree reads the processes below the member's pig: c.Tree, or the system's.
func (c Config) tree(root int) ([]harness.TreeProc, bool) {
	if c.Tree != nil {
		return c.Tree(root)
	}
	return harness.ProcTree(root)
}

// silence is for how long the open tool call has been silent, on awake time,
// and what its processes wait in: ok is false when the tree cannot be read
// (no pig, Windows), and the caller judges by the log alone. Each look adds at
// most LivePoll, so a clock that jumped (the Mac slept) adds one look.
func (w *watcher) silence(call string, callAt, logAt, now time.Time) (quiet time.Duration, idleIn string, ok bool) {
	tw := &w.live.tool
	root := PigPID()
	if root == 0 {
		*tw = toolWatch{}
		return 0, "", false
	}
	tree, ok := w.c.tree(root)
	if !ok {
		*tw = toolWatch{}
		return 0, "", false
	}
	if callAt.IsZero() {
		callAt = logAt
	}
	tree, named := toolTree(tree, root, callAt)
	var cpu time.Duration
	for _, p := range tree {
		cpu += p.CPU
	}
	switch {
	case !tw.seen || tw.call != call || !tw.logAt.Equal(logAt):
		// The first look at this silence: the log's own age, at most one look.
		tw.quiet = min(max(now.Sub(logAt), 0), LivePoll)
	default:
		d := min(max(now.Sub(tw.lookAt), 0), LivePoll)
		if cpu-tw.cpu > d/workShare {
			tw.quiet = 0
		} else {
			tw.quiet += d
		}
	}
	tw.call, tw.logAt, tw.lookAt, tw.seen, tw.cpu = call, logAt, now, true, cpu
	return tw.quiet, waitingIn(tree, named, tw.quiet), true
}

// toolTree is the part of the pig's tree that is the tool call: the subtrees
// of the pig's own children that started when the call was written or later.
// The pig has children that are not the call (a Go cell runner, MCP servers
// with children of their own) and they were there before it. With none that
// started so late, the whole tree, and named is false: no command is named.
//
// A child ending moves its CPU time to its parent (TreeProc.CPU), so the sum
// over the tree moves only up while a poll loop's sleeps come and go; and a
// process that starts counts by the CPU it has used.
func toolTree(tree []harness.TreeProc, root int, callAt time.Time) (sel []harness.TreeProc, named bool) {
	kids := map[int][]int{}
	for i, p := range tree {
		kids[p.Ppid] = append(kids[p.Ppid], i)
	}
	var queue []int
	for _, i := range kids[root] {
		if harness.StartedFrom(tree[i].Start, callAt) {
			queue = append(queue, i)
		}
	}
	if len(queue) == 0 {
		return tree, false
	}
	seen := map[int]bool{}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		if seen[i] {
			continue
		}
		seen[i] = true
		sel = append(sel, tree[i])
		queue = append(queue, kids[tree[i].Pid]...)
	}
	return sel, true
}

// waitingIn says how long the tree has idled and in what: the leaf, the
// deepest process (the newest of equals), and the command it hangs under.
func waitingIn(tree []harness.TreeProc, named bool, quiet time.Duration) string {
	out := fmt.Sprintf("idle for %dm", int(quiet.Minutes()))
	if !named {
		return out
	}
	byPid := map[int]harness.TreeProc{}
	for _, p := range tree {
		byPid[p.Pid] = p
	}
	depth := func(p harness.TreeProc) int {
		n := 0
		for seen := 0; seen <= len(tree); seen++ {
			par, ok := byPid[p.Ppid]
			if !ok {
				break
			}
			p, n = par, n+1
		}
		return n
	}
	var leaf *harness.TreeProc
	best := -1
	for i := range tree {
		d := depth(tree[i])
		if d > best || d == best && tree[i].Pid > leaf.Pid {
			leaf, best = &tree[i], d
		}
	}
	if leaf == nil || len(leaf.Args) == 0 {
		return out
	}
	out += " in: " + cut(command(leaf.Args))
	if par, ok := byPid[leaf.Ppid]; ok && len(par.Args) > 0 {
		out += " (under: " + cut(command(par.Args)) + ")"
	}
	return out
}

func command(args []string) string {
	a := append([]string(nil), args...)
	if len(a) > 0 {
		a[0] = filepath.Base(a[0])
		if a[0] == "." || a[0] == "/" {
			a[0] = args[0]
		}
	}
	return strings.Join(a, " ")
}

func cut(s string) string {
	if r := []rune(s); len(r) > cmdCut {
		return string(r[:cmdCut])
	}
	return s
}
