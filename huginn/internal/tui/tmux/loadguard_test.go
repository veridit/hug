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

// guarded runs guardLoad with a load that stays at load, and returns what it
// did: the sleeps it asked for and the skip text ("" when it returned).
func guarded(t *testing.T, g *loadGate, load float64) (slept time.Duration, rec *recordTB) {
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
		g.guard(rec, func() (float64, error) { return load, nil }, func(d time.Duration) {
			slept += d
			if slept > 10*time.Minute { // the test timeout: an unbounded guard
				panic(skipNow{})
			}
		})
	}()
	return slept, rec
}

// 9zmq16: under a load that never falls, the guard skips within its bound and
// says the load; it never waits for the test timeout.
func TestLoadGuardSkipsAfterItsBound(t *testing.T) {
	g := &loadGate{}
	slept, rec := guarded(t, g, 200)
	if rec.skipped == "" {
		t.Fatalf("load 200: the guard did not skip (slept %s)", slept)
	}
	if slept > 3*time.Minute {
		t.Fatalf("load 200: slept %s, want at most 3m0s", slept)
	}
	if !strings.Contains(rec.skipped, "200.00") {
		t.Fatalf("skip text %q does not name the load", rec.skipped)
	}
	t.Logf("load 200: skipped after %s: %s", slept, rec.skipped)

	// Once the bound was spent, later tests skip at once while the load stays high.
	slept, rec = guarded(t, g, 200)
	if rec.skipped == "" || slept != 0 {
		t.Fatalf("second call at load 200: skipped=%q slept %s, want an immediate skip", rec.skipped, slept)
	}
}

func TestLoadGuardPassesUnderTheLimit(t *testing.T) {
	g := &loadGate{}
	slept, rec := guarded(t, g, 30)
	if rec.skipped != "" || slept != 0 {
		t.Fatalf("load 30: skipped=%q slept %s, want neither", rec.skipped, slept)
	}
}
