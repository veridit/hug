//go:build !linux

package piginbox

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

func systemProcs() map[int]Proc { return psProcs("-A") }

func systemProcOf(pid int) (Proc, bool) {
	p, ok := psProcs("-p", strconv.Itoa(pid))[pid]
	return p, ok
}

// psProcs are the processes ps lists with which (-A, or -p PID). lstart is
// local time in the reader's locale: LC_ALL=C and TZ=UTC make it the same
// text whoever reads it (finch's M1: a hug run with another TZ found no
// start equal and took every live run for dead).
func psProcs(which ...string) map[int]Proc {
	if runtime.GOOS == "windows" {
		return nil
	}
	cmd := exec.Command("ps", append(which, "-o", "pid=,ppid=,lstart=")...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "TZ=UTC")
	b, err := cmd.Output()
	if err != nil { // a list that may be short would take live runs for dead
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
