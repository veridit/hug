package ingest

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"sync"

	"github.com/veridit/hug/internal/flock"
)

// Several processes write the native store: recall hooks, capture, MCP servers
// for different harnesses (jcode, Claude Code, the Claude app), the CLI and
// tidy. Each write is load, change, save of the whole file, so two at once could
// lose one change (measured 2026-11-10: 29 of 30 memories survived two
// concurrent writers). LockNative serializes those spans across processes with a
// lock file next to the store, and within a process with a mutex (flock is per
// open file on BSD/macOS, so a second open in one process would also block).

var nativeMu sync.Mutex

// LockNative holds the native store's write lock until the returned func runs.
// Do not call a function that locks again while holding it.
func LockNative(path string) (func(), error) {
	if err := refuseIfFiles(path); err != nil {
		return nil, err
	}
	return lockNative(path)
}

// ErrMigrated is what a reader or writer of memories.json gets once the
// store is memory files: reading the old file would answer with nothing and
// writing it would be a store nobody reads (fr2205). Only the migration, the
// fold and the legacy writers that look at the marker themselves pass.
var ErrMigrated = errors.New("hug: this store is memory files now; memories.json is not the store\nfix: hug upgrade (this command has not moved to the memory files in this version; hug version shows which one runs)")

// refuseIfFiles is ErrMigrated for the store file of a migrated store.
func refuseIfFiles(path string) error {
	if filepath.Base(path) == "memories.json" && FilesMode(path) {
		return ErrMigrated
	}
	return nil
}

// lockNative is LockNative for the migration, the fold and the legacy
// writers, which look at the marker themselves.
func lockNative(path string) (func(), error) {
	nativeMu.Lock()
	release, err := flock.Acquire(path + ".lock")
	if err != nil {
		nativeMu.Unlock()
		return nil, err
	}
	return func() {
		release()
		nativeMu.Unlock()
	}, nil
}

// errNowFiles: the migration's marker is there (fr2205).
var errNowFiles = errors.New("hug: the memories are files now")

// legacyBeforeLock runs between a writer's look at the marker and its lock;
// tests switch the store there.
var legacyBeforeLock = func() {}

// lockLegacy is LockNative for a writer of memories.json that looked at the
// marker before it waited: the migration writes the marker holding this same
// lock, so a marker seen after taking it means the file is not the store any
// more (item 8, crab: right after LockNative).
func lockLegacy(path string) (func(), error) {
	legacyBeforeLock()
	unlock, err := lockNative(path)
	if err != nil {
		return nil, err
	}
	if FilesMode(path) {
		unlock()
		return nil, errNowFiles
	}
	return unlock, nil
}

// NativeLock is a holdable LockNative for flows that take and drop the lock at
// several points (apply, then roll back on error) in one goroutine. Hold and
// Release are idempotent, so a rollback can Hold without knowing whether the
// lock is already held, and a deferred Release is always safe.
type NativeLock struct {
	Path   string
	unlock func()
}

func (l *NativeLock) Hold() error {
	if l.unlock != nil {
		return nil
	}
	u, err := LockNative(l.Path)
	if err != nil {
		return err
	}
	l.unlock = u
	return nil
}

func (l *NativeLock) Release() {
	if l.unlock != nil {
		l.unlock()
		l.unlock = nil
	}
}

// UpdateNative loads the store, lets change edit it, and saves the result, all
// under the write lock. change returns save=false to leave the file untouched.
func UpdateNative(path string, change func(mems []NativeMemory) ([]NativeMemory, bool, error)) error {
	_, err := UpdateNativeChanged(path, change)
	return err
}

// Written is what one write did to the store file, for an index that
// updates only that (t0qap9): Before and After are the file's stat just
// before the load and just after the save, both under the lock, so an index
// that recorded Before differs from the file at After by exactly Changed
// (new or edited memories, as saved) and Removed (ids gone from the file).
// A write that saved nothing has After == Before and nothing changed.
type Written struct {
	Before, After FileStat
	// AfterInfo is the file as the save left it (identity and stat), for a
	// readback that trusts an unchanged file (jpt1cq); nil when nothing
	// was saved.
	AfterInfo os.FileInfo
	Changed   []NativeMemory
	Removed   []string
	// Files: the store is memory files; Changed names them, the stats are zero.
	Files bool
}

// UpdateNativeChanged is UpdateNative, reporting what the write changed.
func UpdateNativeChanged(path string, change func(mems []NativeMemory) ([]NativeMemory, bool, error)) (Written, error) {
	return UpdateNativeChangedFrom(path, nil, change)
}

// UpdateNativeChangedFrom is UpdateNativeChanged for a caller that read the
// store already (snap, from LoadSnapshot): a file still, under the lock, at
// the stat it was read at is not parsed again (jpt1cq); change gets a copy.
func UpdateNativeChangedFrom(path string, snap *Snapshot, change func(mems []NativeMemory) ([]NativeMemory, bool, error)) (Written, error) {
	return updateNativeChangedFrom(path, snap, false, change)
}

// updateNativeChangedFrom: with guard, the store may have become files while
// the call waited for the lock; it then writes nothing and returns errNowFiles.
func updateNativeChangedFrom(path string, snap *Snapshot, guard bool, change func(mems []NativeMemory) ([]NativeMemory, bool, error)) (Written, error) {
	var w Written
	lock := LockNative
	if guard {
		lock = lockLegacy
	}
	unlock, err := lock(path)
	if err != nil {
		return w, err
	}
	defer unlock()
	if w.Before, err = StatFile(path); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return w, err
		}
		w.Before = FileStat{-1, -1} // no file yet: no index recorded it
	}
	mems, fresh := snap.at(path)
	if !fresh {
		if mems, err = loadNative(path); err != nil {
			return w, err
		}
	}
	if st, err := StatFile(path); err == nil && st != w.Before {
		// LoadNative repaired duplicates and saved: the file is no longer
		// the one an index may have recorded. Make Before say so.
		w.Before = FileStat{-1, -1}
	}
	before := make(map[string]NativeMemory, len(mems))
	for _, m := range CloneNative(mems) {
		before[m.ID] = m
	}
	out, save, err := change(mems)
	if err != nil || !save {
		w.After = w.Before
		return w, err
	}
	if err := SaveNative(path, out); err != nil {
		return w, err
	}
	kept := make(map[string]bool, len(out))
	for _, m := range out {
		kept[m.ID] = true
		if old, ok := before[m.ID]; !ok || !reflect.DeepEqual(old, m) {
			w.Changed = append(w.Changed, m)
		}
	}
	for id := range before {
		if !kept[id] {
			w.Removed = append(w.Removed, id)
		}
	}
	sort.Strings(w.Removed)
	w.Changed = CloneNative(w.Changed)
	fi, err := statNow(path)
	if err != nil {
		return w, err
	}
	w.After, w.AfterInfo = statOf(fi), fi
	return w, nil
}
