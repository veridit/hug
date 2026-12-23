package land

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The local checks speak from goroutines of their own while the land waits
// for CI and speaks too (nc3z5e; run 51262151873, ubuntu 3/4, -race): Out is
// called by one of them at a time, so lines never mix and a plain writer is
// enough.
func TestSayCallsOutOneAtATime(t *testing.T) {
	var in, overlaps, lines atomic.Int32
	e := Env{Out: func(string) {
		if in.Add(1) > 1 {
			overlaps.Add(1)
		}
		time.Sleep(time.Millisecond) // the window another caller would hit
		lines.Add(1)
		in.Add(-1)
	}}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(e Env) { // Env is passed by value, as the land does
			defer wg.Done()
			<-start
			for j := 0; j < 5; j++ {
				e.say("line %d", j)
			}
		}(e)
	}
	close(start)
	wg.Wait()
	if overlaps.Load() != 0 || lines.Load() != 40 {
		t.Fatalf("Out ran beside itself %d times, %d of 40 lines", overlaps.Load(), lines.Load())
	}
}
