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
		b, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		if err != nil {
			continue
		}
		s := string(b)
		i := strings.LastIndexByte(s, ')')
		if i < 0 {
			continue
		}
		f := strings.Fields(s[i+1:]) // state ppid ... starttime is the 20th after ')'
		if len(f) < 20 {
			continue
		}
		ppid, _ := strconv.Atoi(f[1])
		out[pid] = Proc{PPID: ppid, Start: f[19]}
	}
	return out
}
