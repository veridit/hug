package cpuidle

import (
	"math"
	"strings"
	"testing"
)

const topOut = `Processes: 700 total
Load Avg: 172.1, 150.0, 120.3
CPU usage: 90.0% user, 9.0% sys, 1.0% idle
SharedLibs: 1M resident
Processes: 701 total
Load Avg: 172.1, 150.0, 120.3
CPU usage: 20.76% user, 28.1% sys, 51.22% idle 
`

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }

// top's first sample is the average since boot; the second is the interval just measured.
func TestParseTopTakesTheSecondSample(t *testing.T) {
	v, err := parseTop(topOut)
	if err != nil || !near(v, 51.22) {
		t.Fatalf("parseTop = %v, %v; want 51.22 (the last CPU usage line, not the first's 1.0)", v, err)
	}
}

func TestParseTopRefusesOutputWithoutACPULine(t *testing.T) {
	if _, err := parseTop("Processes: 1 total\n"); err == nil || !strings.Contains(err.Error(), "CPU usage") {
		t.Fatalf("parseTop without a CPU usage line: err = %v, want one naming 'CPU usage'", err)
	}
}

func TestParseProcStatIsTheIdleShareOfTheInterval(t *testing.T) {
	first := "cpu  100 0 100 700 100 0 0 0 0 0\ncpu0 1 1 1 1 1 0 0 0 0 0\n"
	// delta: user 50, system 50, idle 100, iowait 100 => 200 of 300 idle (waiting on I/O is not busy)
	second := "cpu  150 0 150 800 200 0 0 0 0 0\n"
	v, err := parseProcStat(first, second)
	if err != nil || !near(v, 66.67) {
		t.Fatalf("parseProcStat = %v, %v; want 66.67", v, err)
	}
}

func TestParseProcStatRefusesAnIntervalWithNoTicks(t *testing.T) {
	s := "cpu  1 0 1 7 1 0 0 0 0 0\n"
	if _, err := parseProcStat(s, s); err == nil {
		t.Fatal("parseProcStat of two equal samples returned no error")
	}
}

func TestReadHonoursTheEnvironmentOverride(t *testing.T) {
	t.Setenv("HUG_CPU_IDLE", "45")
	v, err := Read()
	if err != nil || !near(v, 45) {
		t.Fatalf("Read with HUG_CPU_IDLE=45 = %v, %v; want 45", v, err)
	}
}

func TestReadRefusesABadOverride(t *testing.T) {
	for _, bad := range []string{"abc", "-1", "101"} {
		t.Setenv("HUG_CPU_IDLE", bad)
		if _, err := Read(); err == nil || !strings.Contains(err.Error(), "HUG_CPU_IDLE") {
			t.Fatalf("HUG_CPU_IDLE=%s: err = %v, want one naming HUG_CPU_IDLE", bad, err)
		}
	}
}
