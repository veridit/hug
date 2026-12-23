package harness

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// clockTick is a clock tick of /proc/PID/stat: 100 a second on every Linux
// hug supports (USER_HZ, fixed by the kernel's ABI).
const clockTick = 10 * time.Millisecond

func osProcTree(root int) ([]TreeProc, bool) {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil, false
	}
	var all []rawProc
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		if ppid, _, ok := statOf(pid); ok {
			all = append(all, rawProc{pid, ppid})
		}
	}
	if len(all) == 0 {
		return nil, false
	}
	cpu := func(pid int) (time.Duration, bool) { _, c, ok := statOf(pid); return c, ok }
	args := func(pid int) []string {
		b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
		if err != nil {
			return nil
		}
		return strings.Split(strings.TrimRight(string(b), "\x00"), "\x00")
	}
	return treeOf(all, root, cpu, args), true
}

// statOf is the parent and the CPU time (utime + stime, fields 14 and 15) in
// /proc/PID/stat, read from after the command's closing parenthesis.
func statOf(pid int) (ppid int, cpu time.Duration, ok bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, 0, false
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return 0, 0, false
	}
	f := strings.Fields(s[i+1:]) // field 3 (state) first: ppid is f[1], utime f[11], stime f[12]
	if len(f) < 13 {
		return 0, 0, false
	}
	ppid, _ = strconv.Atoi(f[1])
	u, e1 := strconv.ParseInt(f[11], 10, 64)
	sy, e2 := strconv.ParseInt(f[12], 10, 64)
	if e1 != nil || e2 != nil {
		return 0, 0, false
	}
	return ppid, time.Duration(u+sy) * clockTick, true
}
