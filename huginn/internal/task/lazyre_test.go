package task

import (
	"sync"
	"testing"
)

// Every deferred pattern compiles, and a first use from many goroutines at
// once is safe (5479y5). The patterns compile on first use, so an invalid one
// would otherwise panic in a rare command, not at start.
func TestLazyRegexpsCompileAndFirstUseIsConcurrent(t *testing.T) {
	if len(lazyAll) < 30 {
		t.Fatalf("only %d deferred regexps registered, want the package's 33 or more", len(lazyAll))
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, get := range lazyAll {
				if get() == nil {
					t.Error("a deferred regexp returned nil")
				}
			}
		}()
	}
	wg.Wait()
}
