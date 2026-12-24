package ingest

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/muninn/internal/shortid"
)

func stripeOf(id string) string { return shortid.Full(id)[:2] }

// idsInStripes returns two ids of one stripe and one id of another.
func idsInStripes(t *testing.T) (a1, a2, b string) {
	t.Helper()
	byStripe := map[string][]string{}
	for i := 0; i < 5000; i++ {
		id := fmt.Sprintf("mem_%016x", i+1)
		byStripe[stripeOf(id)] = append(byStripe[stripeOf(id)], id)
	}
	for s, ids := range byStripe {
		if len(ids) >= 2 {
			a1, a2 = ids[0], ids[1]
			for s2, o := range byStripe {
				if s2 != s {
					return a1, a2, o[0]
				}
			}
		}
	}
	t.Fatal("no ids found")
	return
}

func stripeFree(t *testing.T, root, id string) bool {
	t.Helper()
	release, ok, err := flock.TryAcquire(filepath.Join(root, ".locks", "i-"+stripeOf(id)+".lock"))
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		release()
	}
	return ok
}

func TestLockIDHoldsItsFolderStripeAndNoOther(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	a1, a2, b := idsInStripes(t)
	release, err := s.LockID(a1)
	if err != nil {
		t.Fatal(err)
	}
	if stripeFree(t, s.Root, a1) || stripeFree(t, s.Root, a2) {
		t.Fatal("the stripe of the id is free while LockID holds it")
	}
	if !stripeFree(t, s.Root, b) {
		t.Fatal("an id of another stripe is locked: memories would wait for each other")
	}
	release()
	if !stripeFree(t, s.Root, a1) {
		t.Fatal("the stripe is still locked after release")
	}
	if _, err := s.LockID("../x"); err == nil {
		t.Fatal("LockID took a lock for an id that is not a file name")
	}
}

func TestLockIDsTakesEachStripeOnceAndHoldsAll(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	a1, a2, b := idsInStripes(t)
	release, err := s.LockIDs(a1, a2, b, a1) // two ids of one stripe: no wait on itself
	if err != nil {
		t.Fatal(err)
	}
	if stripeFree(t, s.Root, a2) || stripeFree(t, s.Root, b) {
		t.Fatal("a stripe of the set is free while LockIDs holds the set")
	}
	release()
	if !stripeFree(t, s.Root, a1) || !stripeFree(t, s.Root, b) {
		t.Fatal("a stripe is still locked after release")
	}
	if _, err := s.LockIDs(a1, "a b"); err == nil || !stripeFree(t, s.Root, a1) {
		t.Fatalf("a bad id must refuse before any lock is kept: %v", err)
	}
}

func TestLockIDsOfOverlappingSetsInOppositeOrderDoNotDeadlock(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	a1, _, b := idsInStripes(t)
	var wg sync.WaitGroup
	for _, ids := range [][]string{{a1, b}, {b, a1}} {
		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r, err := s.LockIDs(ids...)
				if err != nil {
					t.Error(err)
					return
				}
				r()
			}()
		}
	}
	wg.Wait() // a crosswise wait would hang here
}
