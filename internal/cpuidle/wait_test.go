package cpuidle

import (
	"errors"
	"testing"
	"time"
)

// r141ny: Wait ends at MinIdle, at its bound when the CPU never frees up, and
// at once when idle cannot be read. It never stops the work it holds back.
func TestWaitHasAnEnd(t *testing.T) {
	for _, c := range []struct {
		name  string
		idle  []float64 // the last one repeats
		err   error
		slept time.Duration
	}{
		{"idle now", []float64{45}, nil, 0},
		{"idle at the limit", []float64{MinIdle}, nil, 0},
		{"frees up", []float64{3, 5, 30}, nil, 30 * time.Second},
		{"never idle", []float64{1}, nil, 3 * time.Minute},
		{"cannot read", []float64{1}, errors.New("no reading"), 0},
	} {
		n, slept := 0, time.Duration(0)
		read := func() (float64, error) {
			v := c.idle[min(n, len(c.idle)-1)]
			n++
			return v, c.err
		}
		Wait(3*time.Minute, read, func(d time.Duration) { slept += d }, t.Logf)
		if slept != c.slept {
			t.Errorf("%s: waited %s, want %s", c.name, slept, c.slept)
		}
	}
}
