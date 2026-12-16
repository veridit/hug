//go:build linux

package piginbox

import (
	"os"
	"strconv"
	"strings"
)

func systemProcs() map[int]Proc {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	out := map[int]Proc{}
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		if p, ok := statProc(pid); ok {
			out[pid] = p
		}
	}
	return out
}

func systemProcOf(pid int) (Proc, bool) { return statProc(pid) }

// statProc reads /proc/PID/stat: the parent, and the start in clock ticks
// since boot (the same whoever reads it).
func statProc(pid int) (Proc, bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return Proc{}, false
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return Proc{}, false
	}
	f := strings.Fields(s[i+1:]) // state ppid ... starttime is the 20th after ')'
	if len(f) < 20 {
		return Proc{}, false
	}
	ppid, _ := strconv.Atoi(f[1])
	return Proc{PPID: ppid, Start: f[19]}, true
}
