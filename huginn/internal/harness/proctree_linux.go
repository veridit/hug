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
	start := func(pid int) time.Time { t, _ := osProcStart(pid); return t }
	args := func(pid int) []string {
		b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
		if err != nil {
			return nil
		}
		return strings.Split(strings.TrimRight(string(b), "\x00"), "\x00")
	}
	return treeOf(all, root, cpu, start, args), true
}

// statOf is the parent and the CPU time (utime + stime, fields 14 and 15, and
// cutime + cstime, 16 and 17: the children it has waited for) in /proc/PID/stat, read from after the command's closing parenthesis.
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
	f := strings.Fields(s[i+1:]) // field 3 (state) first: ppid is f[1], utime f[11] .. cstime f[14]
	if len(f) < 15 {
		return 0, 0, false
	}
	ppid, _ = strconv.Atoi(f[1])
	var ticks int64
	for _, i := range []int{11, 12, 13, 14} {
		n, err := strconv.ParseInt(f[i], 10, 64)
		if err != nil {
			return 0, 0, false
		}
		ticks += n
	}
	return ppid, time.Duration(ticks) * clockTick, true
}
