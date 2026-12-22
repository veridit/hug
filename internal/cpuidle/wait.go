package cpuidle

import "time"

// Wait holds heavy work back while the CPU is busy (idle under MinIdle, read
// every 30 s), for at most limit; then it returns and the work runs anyway
// (r141ny). It returns at once when read fails: a machine that cannot say how
// idle it is never holds a test. logf says each pause.
func Wait(limit time.Duration, read func() (float64, error), sleep func(time.Duration), logf func(string, ...any)) {
	const step = 30 * time.Second
	for waited := time.Duration(0); ; waited += step {
		idle, err := read()
		if err != nil {
			logf("cpuidle: %v; not waiting", err)
			return
		}
		if idle >= MinIdle {
			return
		}
		if waited >= limit {
			logf("cpuidle: CPU %.1f%% idle after waiting %s; running anyway", idle, waited)
			return
		}
		logf("cpuidle: CPU %.1f%% idle (< %.0f%%), waiting (%s of %s)", idle, MinIdle, waited, limit)
		sleep(step)
	}
}
