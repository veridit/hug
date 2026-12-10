package ingest

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func snapshotStore(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "memories.json")
	now := time.Date(2026, 12, 10, 7, 0, 0, 0, time.UTC)
	if err := SaveNative(path, []NativeMemory{
		{ID: "mem_a", Content: "jpt1cq snapshot AAAA", Active: true, Scope: "global", Created: now, Updated: now},
		{ID: "mem_b", Content: "jpt1cq snapshot two", Active: true, Scope: "global", Created: now.Add(time.Second), Updated: now},
	}); err != nil {
		t.Fatal(err)
	}
	return path
}

// jpt1cq (finch's review of f67b3e62): a snapshot is trusted only while the
// store is the very file it read. A save writes a new file and renames it
// over the old one, so even a same-size save whose mtime ends equal is
// another file: back to back, on every system, no save leaves the file the
// one before it.
func TestEverySaveIsAnotherFile(t *testing.T) {
	path := snapshotStore(t)
	prev, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		mems, err := LoadNative(path)
		if err != nil {
			t.Fatal(err)
		}
		if i%2 == 0 {
			mems[0].Content = "jpt1cq snapshot BBBB"
		} else {
			mems[0].Content = "jpt1cq snapshot AAAA"
		}
		if err := SaveNative(path, mems); err != nil {
			t.Fatal(err)
		}
		cur, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if cur.Size() != prev.Size() {
			t.Fatalf("save %d: size %d -> %d, want a same-size save", i, prev.Size(), cur.Size())
		}
		if os.SameFile(prev, cur) {
			t.Fatalf("save %d left the same file as the save before it: a snapshot of the old content would be trusted", i)
		}
		prev = cur
	}
}

// A save that lands while LoadSnapshot reads (between its read and its
// second stat) leaves a snapshot that is never trusted.
func TestSnapshotNotTrustedWhenSavedDuringRead(t *testing.T) {
	path := snapshotStore(t)
	real := snapshotRead
	t.Cleanup(func() { snapshotRead = real })
	snapshotRead = func() {
		mems, err := LoadNative(path)
		if err != nil {
			t.Fatal(err)
		}
		mems[0].Content = "jpt1cq snapshot BBBB"
		if err := SaveNative(path, mems); err != nil {
			t.Fatal(err)
		}
	}
	snap, err := LoadSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Current(path) {
		t.Fatal("a snapshot read while another writer saved is trusted")
	}
}

// A write that reuses the snapshot hands its change a copy: what the change
// edits is never the snapshot, which stays as it was read.
func TestSnapshotStaysAsRead(t *testing.T) {
	path := snapshotStore(t)
	snap, err := LoadSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	loads := Loads.Load()
	if _, err := UpdateNativeChangedFrom(path, snap, func(mems []NativeMemory) ([]NativeMemory, bool, error) {
		mems[0].Content = "edited by the change"
		mems[1].Tags = append(mems[1].Tags, "tagged by the change")
		return mems, false, nil // nothing saved
	}); err != nil {
		t.Fatal(err)
	}
	if n := Loads.Load() - loads; n != 0 {
		t.Fatalf("the write parsed the store %d times with a current snapshot, want 0", n)
	}
	if got := snap.Mems(); got[0].Content != "jpt1cq snapshot AAAA" || len(got[1].Tags) != 0 {
		t.Fatalf("the change edited the snapshot itself: %q %v", got[0].Content, got[1].Tags)
	}
}
