package ingest

import (
	"errors"
	"time"
)

// MigrateReport is what MigrateToFiles did.
type MigrateReport struct {
	Count        int           // memories now files
	Backup       string        // memories.json.bak-DATE
	LockHeld     time.Duration // how long memories.json.lock was held
	LockedReads  int           // memories re-read from disk under the lock
	LockedWrites int           // memory files written or removed under the lock
	Resumed      bool          // an earlier run was killed and this one finished it
}

// FoldReport is what FoldIn did.
type FoldReport struct {
	Folded, Skipped, Conflicts int
	Moved                      string // where memories.json went
}

var migrateHook = func(stage string, n int) error { return nil }

func MigrateToFiles(nativePath string) (MigrateReport, error) {
	return MigrateReport{}, errors.New("migration not built")
}

func FoldIn(nativePath string) (FoldReport, error) {
	return FoldReport{}, errors.New("fold-in not built")
}
