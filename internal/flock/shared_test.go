package flock

import (
	"path/filepath"
	"testing"
)

// 1qe1xk: shared holders coexist, and keep an exclusive taker out until the
// last one releases (an index generation is deleted only then).
func TestSharedHoldersKeepExclusiveOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index-000001.use")
	r1, err := AcquireShared(path)
	if err != nil {
		t.Fatal(err)
	}
	r2, ok, err := TryAcquireShared(path)
	if err != nil || !ok {
		t.Fatalf("a second shared holder was refused: ok=%v err=%v", ok, err)
	}
	if _, ok, err := TryAcquire(path); err != nil || ok {
		t.Fatalf("exclusive taken while two shared holders hold it: ok=%v err=%v", ok, err)
	}
	r1()
	if _, ok, err := TryAcquire(path); err != nil || ok {
		t.Fatalf("exclusive taken while one shared holder holds it: ok=%v err=%v", ok, err)
	}
	r2()
	x, ok, err := TryAcquire(path)
	if err != nil || !ok {
		t.Fatalf("exclusive refused after every shared holder released: ok=%v err=%v", ok, err)
	}
	if _, ok, err := TryAcquireShared(path); err != nil || ok {
		t.Fatalf("shared taken while exclusive holds it: ok=%v err=%v", ok, err)
	}
	x()
}
