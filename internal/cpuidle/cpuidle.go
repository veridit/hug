// Package cpuidle reads the share of CPU that is idle, the one measure
// scripts/pretest and the tmux tests' guard wait on (r1vgmr). The macOS load
// average counts threads waiting on I/O and says nothing about free CPU.
package cpuidle

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// MinIdle is the idle share, in percent, at or above which heavy tests run.
const MinIdle = 20.0

// Read is the idle share in percent (0 to 100) over the last second or so.
// HUG_CPU_IDLE stands in for it. macOS: top's second sample; Linux: two
// /proc/stat readings a second apart.
func Read() (float64, error) {
	if v := os.Getenv("HUG_CPU_IDLE"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 || f > 100 {
			return 0, fmt.Errorf("HUG_CPU_IDLE=%q is not a percent from 0 to 100\nfix: HUG_CPU_IDLE=45 (or unset it)", v)
		}
		return f, nil
	}
	switch runtime.GOOS {
	case "darwin":
		out, err := exec.Command("top", "-l", "2", "-n", "0").Output()
		if err != nil {
			return 0, fmt.Errorf("top -l 2 -n 0 failed: %v\nfix: top -l 2 -n 0   (read its error), or set HUG_CPU_IDLE=N", err)
		}
		return parseTop(string(out))
	case "linux":
		first, err := os.ReadFile("/proc/stat")
		if err != nil {
			return 0, err
		}
		time.Sleep(time.Second)
		second, err := os.ReadFile("/proc/stat")
		if err != nil {
			return 0, err
		}
		return parseProcStat(string(first), string(second))
	}
	return 0, fmt.Errorf("no idle CPU reading on %s\nfix: set HUG_CPU_IDLE=N (the idle percent)", runtime.GOOS)
}

var topIdle = regexp.MustCompile(`CPU usage:.*?([0-9]+(?:[.,][0-9]+)?)% idle`)

// parseTop takes the last "CPU usage" line of top -l 2: the first sample is the
// average since boot, the second the interval just measured.
func parseTop(out string) (float64, error) {
	m := topIdle.FindAllStringSubmatch(out, -1)
	if len(m) == 0 {
		return 0, fmt.Errorf("no 'CPU usage' line in top's output\nfix: top -l 2 -n 0   (read its output), or set HUG_CPU_IDLE=N")
	}
	return strconv.ParseFloat(strings.ReplaceAll(m[len(m)-1][1], ",", "."), 64)
}

// cpuTicks is the aggregate "cpu" line of /proc/stat: idle (idle + iowait) and total.
func cpuTicks(s string) (idle, total float64, err error) {
	for _, line := range strings.Split(s, "\n") {
		f := strings.Fields(line)
		if len(f) < 5 || f[0] != "cpu" {
			continue
		}
		for i, w := range f[1:] {
			if i >= 8 { // guest columns are already inside user
				break
			}
			v, perr := strconv.ParseFloat(w, 64)
			if perr != nil {
				return 0, 0, fmt.Errorf("bad /proc/stat field %q", w)
			}
			total += v
			if i == 3 || i == 4 {
				idle += v
			}
		}
		return idle, total, nil
	}
	return 0, 0, fmt.Errorf("no cpu line in /proc/stat\nfix: set HUG_CPU_IDLE=N (the idle percent)")
}

func parseProcStat(first, second string) (float64, error) {
	i1, t1, err := cpuTicks(first)
	if err != nil {
		return 0, err
	}
	i2, t2, err := cpuTicks(second)
	if err != nil {
		return 0, err
	}
	if t2 <= t1 {
		return 0, fmt.Errorf("/proc/stat did not advance between the two readings\nfix: set HUG_CPU_IDLE=N (the idle percent)")
	}
	return 100 * (i2 - i1) / (t2 - t1), nil
}
