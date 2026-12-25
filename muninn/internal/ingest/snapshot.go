package ingest

import "os"

// A Snapshot is the native store as one read parsed it, with the file's
// stat (jpt1cq). A write that finds the file, under its lock, still at that
// stat has had no other writer since the read, so it works on a copy of the
// snapshot instead of parsing the whole file again: on Jørgen's 26.9 MB
// store a parse allocated ~220 MB, and one remember parsed it three times.
// The stat is taken before and after the read; when they differ (another
// writer, or LoadNative repairing the file) the snapshot is never trusted.
type Snapshot struct {
	path    string
	stat    FileStat
	info    os.FileInfo // the file's identity: every save replaces the file (rename)
	mems    []NativeMemory
	trusted bool
}

// snapshotRead runs between LoadSnapshot's read and its second stat; tests
// put another writer there.
var snapshotRead = func() {}

// SnapshotStarts runs as LoadSnapshot begins, before the store is read;
// tests mark it (jpt1cq: a remember starts no child from here on).
var SnapshotStarts = func() {}

// LoadSnapshot reads the store at path as LoadNative does, and its stat.
func LoadSnapshot(path string) (*Snapshot, error) {
	if err := refuseIfFiles(path); err != nil {
		return nil, err
	}
	SnapshotStarts()
	before, errBefore := statNow(path)
	mems, err := loadNative(path)
	if err != nil {
		return nil, err
	}
	snapshotRead()
	after, errAfter := statNow(path)
	s := &Snapshot{path: path, mems: mems}
	if errBefore == nil && errAfter == nil && os.SameFile(before, after) && statOf(before) == statOf(after) {
		s.stat, s.info, s.trusted = statOf(after), after, true
	}
	return s, nil
}

func statOf(fi os.FileInfo) FileStat { return FileStat{fi.ModTime().UnixNano(), fi.Size()} }

// same reports whether fi is the file the snapshot read, unchanged: the same
// file (a save renames a new one over it; finch's review of f67b3e62: a
// same-size save with the mtime set back has an equal stat) and the same
// stat (an edit in place).
func (s *Snapshot) same(fi os.FileInfo) bool {
	return s != nil && s.trusted && os.SameFile(s.info, fi) && statOf(fi) == s.stat
}

// Mems are the memories as read. They are the snapshot's own: callers that
// edit must copy (CloneNative) first.
func (s *Snapshot) Mems() []NativeMemory { return s.mems }

// Current reports whether the file at path is still at the snapshot's stat
// now. Without the store's lock that can change at once: a writer checks
// again under the lock (UpdateNativeChangedFrom).
func (s *Snapshot) Current(path string) bool {
	if s == nil || !s.trusted || s.path != path {
		return false
	}
	fi, err := statNow(path)
	return err == nil && s.same(fi)
}

// at is a copy of the snapshot when the file at path, which the caller
// holds the lock of, is still the file the snapshot read (same), else ok
// false. A copy: the caller's change may edit it, the snapshot stays as read.
func (s *Snapshot) at(path string) ([]NativeMemory, bool) {
	if s == nil || !s.trusted || s.path != path {
		return nil, false
	}
	fi, err := statNow(path)
	if err != nil || !s.same(fi) {
		return nil, false
	}
	return CloneNative(s.mems), true
}

// StillAsWritten reports whether the file at path, under its lock, is the
// very file w's save left (same identity and stat): no other writer since,
// so a readback can trust what the save wrote. False when nothing was saved.
func StillAsWritten(path string, w Written) bool {
	if w.AfterInfo == nil {
		return false
	}
	unlock, err := LockNative(path)
	if err != nil {
		return false
	}
	defer unlock()
	fi, err := statNow(path)
	return err == nil && os.SameFile(fi, w.AfterInfo) && statOf(fi) == w.After
}

// statNow is os.Stat with the file's identity read now. On Windows os.Stat
// leaves it to the first os.SameFile, which reads it by path then: a
// FileInfo from before a save would read the file that replaced it and
// compare equal (CI windows-latest, TestEverySaveIsAnotherFile). Comparing
// it with itself makes it read the identity at once.
func statNow(path string) (os.FileInfo, error) {
	fi, err := os.Stat(path)
	if err == nil {
		os.SameFile(fi, fi)
	}
	return fi, err
}
