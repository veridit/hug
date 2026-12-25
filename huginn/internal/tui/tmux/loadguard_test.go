package tmux

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// recordTB records what the guard does without ending the calling test.
type recordTB struct {
	testing.TB
	logs    []string
	skipped string
}

func (r *recordTB) Helper()                   {}
func (r *recordTB) Logf(f string, a ...any)   { r.logs = append(r.logs, fmt.Sprintf(f, a...)) }
func (r *recordTB) Fatalf(f string, a ...any) { panic("fatal: " + fmt.Sprintf(f, a...)) }
func (r *recordTB) Skipf(f string, a ...any)  { r.skipped = fmt.Sprintf(f, a...); panic(skipNow{}) }

type skipNow struct{}

// guarded runs the guard with an idle share that stays at idle, and returns what it
// did: the sleeps it asked for and the skip text ("" when it returned).
func guarded(t *testing.T, g *loadGate, idle float64) (slept time.Duration, rec *recordTB) {
	t.Helper()
	rec = &recordTB{TB: t}
	func() {
		defer func() {
			if v := recover(); v != nil {
				if _, ok := v.(skipNow); !ok {
					panic(v)
				}
			}
		}()
		g.guard(rec, func() (float64, error) { return idle, nil }, func(d time.Duration) {
			slept += d
			if slept > 10*time.Minute { // the test timeout: an unbounded guard
				panic(skipNow{})
			}
		})
	}()
	return slept, rec
}

// 9zmq16, r1vgmr: under an idle share that never recovers, the guard skips
// within its bound and says the idle share; it never waits for the test timeout.
func TestLoadGuardSkipsAfterItsBound(t *testing.T) {
	g := &loadGate{}
	slept, rec := guarded(t, g, 5)
	if rec.skipped == "" {
		t.Fatalf("idle 5%%: the guard did not skip (slept %s)", slept)
	}
	if slept > 3*time.Minute {
		t.Fatalf("idle 5%%: slept %s, want at most 3m0s", slept)
	}
	if !strings.Contains(rec.skipped, "5.0% idle") {
		t.Fatalf("skip text %q does not name the idle share", rec.skipped)
	}
	t.Logf("idle 5%%: skipped after %s: %s", slept, rec.skipped)

	// Once the bound was spent, later tests skip at once while the CPU stays busy.
	slept, rec = guarded(t, g, 5)
	if rec.skipped == "" || slept != 0 {
		t.Fatalf("second call at idle 5%%: skipped=%q slept %s, want an immediate skip", rec.skipped, slept)
	}
}

// r1vgmr: a CPU 45% idle runs the tests, whatever the load average says.
func TestLoadGuardPassesWithIdleCPU(t *testing.T) {
	for _, idle := range []float64{45, 20} {
		g := &loadGate{}
		slept, rec := guarded(t, g, idle)
		if rec.skipped != "" || slept != 0 {
			t.Fatalf("idle %.0f%%: skipped=%q slept %s, want neither", idle, rec.skipped, slept)
		}
	}
	g := &loadGate{}
	if _, rec := guarded(t, g, 19.9); rec.skipped == "" {
		t.Fatal("idle 19.9%: the guard ran; the bound is idle >= 20")
	}
}

// r1vgmr: the guard reads the idle share through the shared helper, so a
// HUG_CPU_IDLE override and the helper's reading reach the tests and pretest alike.
func TestLoadGuardReadsTheSharedHelper(t *testing.T) {
	t.Setenv("HUG_CPU_IDLE", "45")
	v, err := readIdle()
	if err != nil || v != 45 {
		t.Fatalf("readIdle() = %v, %v; want 45 from HUG_CPU_IDLE via internal/cpuidle", v, err)
	}
}

// hx6xj7 check 1: a gate that gives up remembers which tests it skipped; the
// strict run (the review command) then exits non-zero and names them with the
// command that retries only those, and an idle CPU leaves the exit as it was.
func TestStrictRunFailsWhenScreenTestsWereSkipped(t *testing.T) {
	g := &loadGate{}
	guarded(t, g, 5) // gives up: this test is recorded as skipped
	names := g.skippedTests()
	if len(names) != 1 || names[0] != t.Name() {
		t.Fatalf("skippedTests() = %v, want [%s]", names, t.Name())
	}
	report := skipReport(names)
	for _, want := range []string{"1 screen test skipped: CPU busy", t.Name(), "go test ./huginn/internal/tui/tmux/ -run '^(" + t.Name() + ")$'"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
	if !strings.Contains(report, "fix:") {
		t.Errorf("report has no fix: line:\n%s", report)
	}
	if got := strictExit(0, names, true); got != 1 {
		t.Errorf("strict run with skips exits %d, want 1", got)
	}
	if got := strictExit(0, names, false); got != 0 {
		t.Errorf("ordinary run with skips exits %d, want 0 (a busy machine is not a defect)", got)
	}
	if got := strictExit(0, nil, true); got != 0 {
		t.Errorf("strict run with no skips exits %d, want 0", got)
	}
	if got := strictExit(1, nil, false); got != 1 {
		t.Errorf("a failing run exits %d, want 1", got)
	}
	idle := &loadGate{}
	guarded(t, idle, 45)
	if got := idle.skippedTests(); len(got) != 0 {
		t.Errorf("an idle CPU skipped %v", got)
	}
}
