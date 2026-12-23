package harness

import (
	"sort"
	"time"
)

// A TreeProc is one process under a root: its place in the tree, the CPU time
// (user and system) it has used so far, its command line and when it started
// (zero when the system does not say) (8hbzkf).
//
// CPU is the process's own time plus that of the children it has waited for
// (cutime and cstime on Linux, ri_child_user_time and ri_child_system_time on
// macOS): a child that ends moves its time to its parent, so the sum over a
// tree only grows while anything in it works, however short each child lives.
type TreeProc struct {
	Pid, Ppid int
	CPU       time.Duration
	Start     time.Time
	Args      []string
}

// StartedFrom reports whether a process that started at start belongs to
// something that began at t: it started no earlier than t less the grain of
// the clocks (startGrain). An unknown start (zero) belongs.
func StartedFrom(start, t time.Time) bool {
	return start.IsZero() || !start.Before(t.Add(-startGrain))
}

// ProcTree lists the processes below root, root itself left out, each with
// its CPU time: sysctl on macOS and /proc on Linux, one read of the process
// table and one per process in the tree, never a ps per process. ok is false
// when the system does not say (Windows, a table it cannot read): the caller
// then keeps its old rule. A variable so that tests inject the reader.
var ProcTree = osProcTree

type rawProc struct{ pid, ppid int }

// below are the descendants of root in all, children before their children,
// by pid within a level; root is not among them.
func below(all []rawProc, root int) []rawProc {
	kids := map[int][]rawProc{}
	for _, p := range all {
		if p.pid != p.ppid {
			kids[p.ppid] = append(kids[p.ppid], p)
		}
	}
	var out []rawProc
	seen := map[int]bool{root: true}
	level := []int{root}
	for len(level) > 0 {
		var next []int
		for _, pid := range level {
			ks := kids[pid]
			sort.Slice(ks, func(i, j int) bool { return ks[i].pid < ks[j].pid })
			for _, k := range ks {
				if !seen[k.pid] {
					seen[k.pid] = true
					out = append(out, k)
					next = append(next, k.pid)
				}
			}
		}
		level = next
	}
	return out
}

// treeOf reads the CPU time and command of each process below root; a process
// that ended between the list and the read is left out.
func treeOf(all []rawProc, root int, cpu func(int) (time.Duration, bool), start func(int) time.Time, args func(int) []string) []TreeProc {
	var out []TreeProc
	for _, p := range below(all, root) {
		c, ok := cpu(p.pid)
		if !ok {
			continue
		}
		out = append(out, TreeProc{Pid: p.pid, Ppid: p.ppid, CPU: c, Start: start(p.pid), Args: args(p.pid)})
	}
	return out
}
