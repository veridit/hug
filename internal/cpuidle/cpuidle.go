// Package cpuidle reads the share of CPU that is idle, the one measure
// scripts/pretest and the tmux tests' guard wait on (r1vgmr). The macOS load
// average counts threads waiting on I/O and says nothing about free CPU.
package cpuidle

import "errors"

// MinIdle is the idle share, in percent, at or above which heavy tests run.
const MinIdle = 20.0

// Read is the idle share in percent (0 to 100). HUG_CPU_IDLE stands in for it.
func Read() (float64, error) { return 0, errors.New("cpuidle: not implemented") }

func parseTop(out string) (float64, error) { return 0, errors.New("cpuidle: not implemented") }

func parseProcStat(first, second string) (float64, error) {
	return 0, errors.New("cpuidle: not implemented")
}
