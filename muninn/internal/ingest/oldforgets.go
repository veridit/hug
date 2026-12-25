package ingest

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/muninn/internal/store"
)

// replayOldForgets retires the files of memories an older hug forgot after the
// switch. That hug finds no memories.json (or a small one), prints "forgot X"
// and exits 0, but the only trace it leaves in the store is a forget row in
// memory_fixes of the shared muninn.db. A row later than the marker whose
// file is still active and was last updated before the row is replayed: the
// file is retired (Updated = the row's time) and journalled. A forget made by
// this version already retired its file, and a restore after the forget has a
// newer Updated, so both are left alone. Repeatable: a retired file is skipped.
//
// The row names a short id. The files index says which file it is; without
// one (before its first pass) the files are read once for their sid, which is
// rare and a background job's cost.
const replayLookback = 7 * 24 * time.Hour

func replayOldForgets(nativePath string, mk migrationMarker) (int, error) {
	dir := filepath.Dir(nativePath)
	s := FileStore{Root: filepath.Join(dir, "memories")}
	since := mk.At.UnixNano()
	if at := readReplayMark(s); at > since {
		// rows up to here were replayed and journalled; a row is stamped
		// before it commits, so one stamped earlier may commit later: read
		// from a week before the mark. A row replayed twice changes nothing.
		since = at - int64(replayLookback)
		if since < mk.At.UnixNano() {
			since = mk.At.UnixNano()
		}
	}
	rows, err := store.ForgetsSince(filepath.Join(dir, "muninn.db"), since)
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	var bySID map[string][]string
	n := 0
	for _, r := range rows {
		cands := append([]string{}, r.Keys...)
		if len(cands) == 0 {
			if bySID == nil { // no index knows it: one pass over the files
				bySID = map[string][]string{}
				all, _, err := s.Scan()
				if err != nil {
					return n, err
				}
				for _, m := range all {
					bySID[m.SID] = append(bySID[m.SID], m.ID)
				}
			}
			cands = bySID[r.SID]
		}
		at := time.Unix(0, r.AtNs).UTC()
		for _, id := range cands {
			if !idPattern.MatchString(id) {
				continue
			}
			unlock, err := s.LockID(id)
			if err != nil {
				return n, err
			}
			m, err := s.Read(id)
			if err != nil {
				unlock()
				if os.IsNotExist(err) {
					continue
				}
				return n, err
			}
			switch {
			case m.Active && m.Updated.Before(at):
				m.Active, m.Updated = false, at
			case !m.Active && m.Updated.Equal(at):
				// Retired by this very row in a replay that was killed before
				// its journal line: journal it again, change nothing.
			default:
				unlock()
				continue
			}
			err = s.WriteJournaled(m)
			unlock()
			if err != nil {
				return n, err
			}
			n++
		}
	}
	// Only after every journal line is written.
	return n, writeReplayMark(s, rows[len(rows)-1].AtNs)
}

func (s FileStore) replayMark() string { return filepath.Join(s.Root, ".replayed") }

// readReplayMark is the at_ns of the last forget row replayed (0: none).
func readReplayMark(s FileStore) int64 {
	b, err := os.ReadFile(s.replayMark())
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	return n
}

func writeReplayMark(s FileStore, atNs int64) error {
	tmp := s.replayMark() + ".tmp"
	if err := os.WriteFile(tmp, []byte(strconv.FormatInt(atNs, 10)+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.replayMark())
}
