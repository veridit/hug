package ingest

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
	mems    []NativeMemory
	trusted bool
}

// LoadSnapshot reads the store at path as LoadNative does, and its stat.
func LoadSnapshot(path string) (*Snapshot, error) {
	before, errBefore := StatFile(path)
	mems, err := LoadNative(path)
	if err != nil {
		return nil, err
	}
	after, errAfter := StatFile(path)
	return &Snapshot{path: path, stat: after, mems: mems, trusted: errBefore == nil && errAfter == nil && before == after}, nil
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
	st, err := StatFile(path)
	return err == nil && st == s.stat
}

// at is a copy of the snapshot when the file at path is at stat st (read
// under the lock by the caller), else ok false.
func (s *Snapshot) at(path string, st FileStat) ([]NativeMemory, bool) {
	if s == nil || !s.trusted || s.path != path || st != s.stat {
		return nil, false
	}
	return CloneNative(s.mems), true
}
