//go:build !linux

package piginbox

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

func systemProcs() map[int]Proc {
	if runtime.GOOS == "windows" {
		return nil
	}
	cmd := exec.Command("ps", "-A", "-o", "pid=,ppid=,lstart=")
	cmd.Env = append(os.Environ(), "LC_ALL=C") // the same start text whatever the caller's locale
	b, err := cmd.Output()
	if err != nil {
		return nil
	}
	out := map[int]Proc{}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 != nil || err2 != nil {
			continue
		}
		out[pid] = Proc{PPID: ppid, Start: strings.Join(f[2:], " ")}
	}
	return out
}
