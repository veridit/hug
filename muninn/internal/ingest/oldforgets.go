package ingest

import (
	"os"
	"path/filepath"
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
func replayOldForgets(nativePath string, mk migrationMarker) (int, error) {
	dir := filepath.Dir(nativePath)
	rows, err := store.ForgetsSince(filepath.Join(dir, "muninn.db"), mk.At.UnixNano())
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	s := FileStore{Root: filepath.Join(dir, "memories")}
	var bySID map[string][]string
	var changed []string
	for _, r := range rows {
		cands := append([]string{}, r.Keys...)
		if len(cands) == 0 {
			if bySID == nil { // no index knows it: one pass over the files
				bySID = map[string][]string{}
				all, _, err := s.Scan()
				if err != nil {
					return len(changed), err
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
				return len(changed), err
			}
			m, err := s.Read(id)
			if err != nil {
				unlock()
				if os.IsNotExist(err) {
					continue
				}
				return len(changed), err
			}
			if !m.Active || !m.Updated.Before(at) {
				unlock()
				continue
			}
			m.Active = false
			m.Updated = at
			err = s.Write(m)
			unlock()
			if err != nil {
				return len(changed), err
			}
			changed = append(changed, id)
		}
	}
	if len(changed) > 0 {
		if err := s.AppendJournal(changed...); err != nil {
			return len(changed), err
		}
	}
	return len(changed), nil
}
